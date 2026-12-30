package validate

import (
	"fmt"
	"maps"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/text"

	"bascule/pkg/media"
	"bascule/pkg/ssg"
	"bascule/pkg/ssg/extensions"
)

// checkBody checks the text of a page, as a build reads it: what is written in a
// code block, for instance, is not a mistake.
func (c *checker) checkBody(f *contentFile) {
	source := []byte(f.source[f.body:])
	add := func(offset int, message, fix string) { c.add(f.problem(f.body+offset, message, fix)) }

	ast.Walk(ssg.ParseMarkdown(source, c.config), func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.Link:
			if message, fix := c.checkLink(f, n.Destination.Value(source), false); message != "" {
				add(offsetOf(n, n.Destination), message, fix)
			}
		case *ast.AutoLink:
			address := n.Destination.Value(source)
			if extensions.IsDangerousAddress(address) {
				message, fix := c.checkLink(f, address, false)
				add(offsetOf(n, n.Destination), message, fix)
			}
		case *ast.Image:
			if message, fix := c.checkLink(f, n.Destination.Value(source), true); message != "" {
				add(offsetOf(n, n.Destination), message, fix)
			}
			checkImageAttrs(n, func(message, fix string) { add(offsetOf(n, n.Destination), message, fix) })
		case *ast.HTMLBlock:
			if lines := n.Value.Segments(); n.HTMLBlockKind != ast.HTMLBlockKind2 && len(lines) > 0 { // not a comment
				addHTML(lines[0].Start, lines[0].Str(source), add)
			}
		case *ast.RawHTML:
			index := n.Value.Index()
			html := string(source[index.Start:index.Stop])
			if strings.HasPrefix(html, "</") || strings.HasPrefix(html, "<!--") {
				break
			}
			offset := index.Start
			if block := parentOf[*extensions.TextAlign](n); block != nil && alignedText.MatchString(html) && len(block.Source()) > 0 {
				offset = block.Source()[0].Start // it is the one that goes on until here
			}
			addHTML(offset, html, add)
		case *extensions.FencedDiv:
			c.checkBlock(n, func(message, fix string) { add(n.Pos(), message, fix) })
		case *ast.Paragraph:
			for _, line := range n.Source() {
				if strings.TrimSpace(line.Str(source)) == ":::" {
					add(line.Start, "ce ::: ne ferme aucun bloc : il sera affiché comme du texte",
						"supprimer cette ligne")
				}
			}
		}
		return ast.WalkContinue, nil
	})
}

// parentOf returns the closest parent of a node that has this type, or its zero
// value.
func parentOf[T ast.Node](n ast.Node) T {
	for n = n.Parent(); n != nil; n = n.Parent() {
		if found, ok := n.(T); ok {
			return found
		}
	}
	var none T
	return none
}

// offsetOf returns the offset of the address of a link or an image, which can be
// far from it: [text][reference]. Without an address, it is the one of the node.
func offsetOf(n ast.Node, address text.SingleLineValue) int {
	if address.IsOwned() || address.IsEmpty() {
		return n.Pos()
	}
	return address.Index().Start
}

// --- HTML ---

var (
	htmlTag     = regexp.MustCompile(`^\s*</?([a-zA-Z][a-zA-Z0-9]*)`)
	alignedText = regexp.MustCompile(`^\s*<(p|h[1-6])\s+style="text-align`)
)

// markdownFor is how to write in Markdown what a tag does.
var markdownFor = map[string]string{
	"br": "terminer la ligne par \\", "b": "écrire **texte**", "strong": "écrire **texte**",
	"i": "écrire *texte*", "em": "écrire *texte*", "u": "écrire ++texte++", "mark": "écrire ==texte==",
	"a": "écrire [texte](adresse)", "img": "écrire ![description](/medias/image.jpg)",
	"div": "écrire un bloc : ::: nom, le texte, puis :::", "table": "écrire un tableau Markdown, avec des |",
}

func addHTML(offset int, html string, add func(offset int, message, fix string)) {
	if m := alignedText.FindStringSubmatch(html); m != nil {
		add(offset, "ce texte aligné est mal écrit : il ne sera pas affiché",
			fmt.Sprintf(`écrire <%s style="text-align: center">texte</%[1]s>, avec center, left ou right`, m[1]))
		return
	}
	html = strings.TrimSpace(html)
	if runes := []rune(html); len(runes) > 40 {
		html = string(runes[:40]) + "…"
	}
	fix := "l'écrire en Markdown, ou le mettre dans un template ; pour afficher un <, écrire \\<"
	if m := htmlTag.FindStringSubmatch(html); m != nil {
		if markdown := markdownFor[strings.ToLower(m[1])]; markdown != "" {
			fix = markdown
		}
	}
	add(offset, "HTML retiré du site : "+html, fix)
}

// --- Blocks ---

func (c *checker) checkBlock(n *extensions.FencedDiv, add func(message, fix string)) {
	if parent := parentOf[*extensions.FencedDiv](n); parent != nil {
		add(fmt.Sprintf("le bloc « %s » est dans le bloc « %s » : le premier ::: fermera les deux", n.Name, parent.Name),
			fmt.Sprintf("fermer le bloc « %s » avant, par une ligne :::", parent.Name))
	} else if !n.Closed {
		add(fmt.Sprintf("le bloc « %s » n'est pas fermé : il contient toute la suite", n.Name), "ajouter une ligne ::: à la fin du bloc")
	}
	if n.Name != "callout" {
		names := []string{"callout"}
		for _, style := range c.config.BlockStyles {
			names = append(names, style.Name)
		}
		if !slices.Contains(names, n.Name) {
			fix := "le définir dans site.toml, sous [[block_styles]]"
			if near := closest(n.Name, names); near != "" {
				fix = "écrire ::: " + near
			}
			add(fmt.Sprintf("le bloc « %s » n'est pas défini dans site.toml", n.Name), fix)
		}
		return
	}
	for _, name := range slices.Sorted(maps.Keys(n.Attrs)) {
		valid, known := extensions.CalloutAttrs[name]
		if !known {
			fix := "choisir parmi bg, text, border, gradient, bgimage"
			if near := closest(name, slices.Collect(maps.Keys(extensions.CalloutAttrs))); near != "" {
				fix = "écrire " + near
			}
			add(fmt.Sprintf("encadré : l'attribut « %s » n'existe pas", name), fix)
		} else if value := n.Attrs[name]; value != "" && !valid(value) {
			fix := "écrire une couleur comme #f0f4f8"
			switch name {
			case "gradient":
				fix = "écrire une direction et deux couleurs : gradient=to-right,#ffffff,#000000"
			case "bgimage":
				fix = "écrire le chemin d'une image, sans espace ni accent : bgimage=/medias/photo.jpg"
			}
			add(fmt.Sprintf("encadré : %s=%s est ignoré", name, value), fix)
		} else if name == "bgimage" && value != "" && !c.publishes(value) {
			add(fmt.Sprintf("encadré : l'image %s est introuvable", value), "ajouter l'image dans medias/")
		}
	}
}

// --- Images ---

var number = regexp.MustCompile(`^\d+(\.\d+)?$`)

func checkImageAttrs(n *ast.Image, add func(message, fix string)) {
	for _, attr := range n.Attributes() {
		name, value := attr.Name, attr.Value.Value(nil)
		wrong := func(fix string) { add(fmt.Sprintf(`image : %s="%s" est sans effet`, name, value), fix) }
		switch name {
		case "width":
			if number.MatchString(value) && value != "0" {
				wrong(fmt.Sprintf(`indiquer l'unité : width="%spx"`, value))
			} else if extensions.SanitizeCSSLength(value) == "" {
				wrong(`écrire une longueur : width="300px" ou width="50%"`)
			}
		case "align":
			if !slices.Contains([]string{"left", "center", "right"}, value) {
				wrong("choisir left, center ou right")
			}
		case "filter", "transform":
			if extensions.SanitizeCSSValue(value) == "" {
				wrong(fmt.Sprintf("écrire une valeur CSS simple, sans url() ni point-virgule, pour %s", name))
			}
		default:
			wrong("choisir parmi width, align, filter, transform")
		}
	}
}

// --- Links ---

// checkLink tells why a link of a page, or the address of an image, leads
// nowhere, and how to correct it.
func (c *checker) checkLink(f *contentFile, address string, isImage bool) (message, fix string) {
	if address == "" {
		return "lien sans adresse", "ajouter l'adresse entre les parenthèses"
	}
	if extensions.IsDangerousAddress(address) {
		return "adresse retirée du site, par sécurité : " + address, "écrire une adresse en https://, ou un chemin du site"
	}
	if internal, ok := strings.CutPrefix(address, "@/"); ok {
		target, anchor, hasAnchor := strings.Cut(internal, "#")
		target = strings.Trim(target, "/")
		if decoded, err := url.PathUnescape(target); err == nil {
			target = decoded
		}
		if message, fix := c.checkTarget(address, strings.TrimSuffix(target, ".md")); message != "" {
			return message, fix
		}
		if strings.HasSuffix(target, ".md") {
			return "lien cassé : " + address, "écrire @/" + strings.TrimSuffix(target, ".md")
		}
		if hasAnchor {
			return fmt.Sprintf("lien cassé : %s, un lien @/ ne peut pas mener à un titre", address),
				fmt.Sprintf("écrire %s#%s", strings.Replace("/"+target+"/", "//", "/", 1), anchor)
		}
		return "", ""
	}

	parsed, err := url.Parse(address)
	if err != nil {
		return "adresse mal écrite : " + address, "vérifier l'adresse, en particulier les % et les espaces"
	}
	if parsed.Scheme != "" || parsed.Host != "" || parsed.Path == "" { // another site, or a title of the page
		return "", ""
	}
	from := "/"
	if key := f.key(); key != "" {
		from = "/" + key + "/"
	}
	target := (&url.URL{Path: from}).ResolveReference(parsed).Path
	if c.publishes(target) {
		return "", ""
	}
	name := path.Base(target)
	if isImage || strings.HasPrefix(target, "/medias/") {
		message = "image introuvable : " + address
		if !isImage {
			message = "fichier introuvable : " + address
		}
		if near := c.closestMedia(name); near != "" {
			return message, "écrire /medias/" + near
		}
		return message, "ajouter le fichier dans medias/, et écrire /medias/" + name
	}
	if strings.HasPrefix(target, "/static/") || strings.HasPrefix(target, "/css/") {
		return "fichier introuvable : " + address, "vérifier son nom dans " + strings.SplitN(target, "/", 3)[1] + "/"
	}
	return c.checkTarget(address, strings.TrimSuffix(strings.Trim(target, "/"), ".md"))
}

// checkTarget is checkLink for a content, given its path without extension.
func (c *checker) checkTarget(address, target string) (message, fix string) {
	draft, found := c.content[target]
	switch {
	case draft:
		return fmt.Sprintf("lien cassé : %s est un brouillon, absent du site", address),
			fmt.Sprintf("retirer draft = true de content/%s.md, ou retirer le lien", target)
	case found:
		if !strings.HasPrefix(address, "@/") {
			return "lien cassé : " + address, "écrire @/" + target
		}
		return "", ""
	}
	if near := c.closestPath(target); near != "" {
		return "lien cassé : " + address, "écrire @/" + near
	}
	return "lien cassé : " + address, "indiquer un contenu qui existe, ou retirer le lien"
}

// publishes tells if an address of the site, such as "/blog/" or
// "/medias/photo.jpg", exists once the site is built.
func (c *checker) publishes(address string) bool {
	directory, name, _ := strings.Cut(strings.TrimPrefix(path.Clean(address), "/"), "/")
	switch directory {
	case "medias", "static", "css":
		info, err := os.Stat(filepath.Join(c.root, directory, filepath.FromSlash(name)))
		if err == nil {
			return !info.IsDir()
		}
		if directory == "medias" {
			original, _ := media.VariantOriginal(c.root, name, c.config.MediaConfig())
			return original != ""
		}
		return false
	case "sitemap.xml", "index.html":
		return true
	case "feed.xml":
		return c.config.Build.GenerateFeed
	}
	if names, _, _ := ssg.RootFiles(c.root, c.config); slices.Contains(names, directory) {
		info, err := os.Stat(filepath.Join(c.root, "racine", directory, filepath.FromSlash(name)))
		return err == nil && !info.IsDir()
	}
	target := strings.TrimSuffix(strings.Trim(path.Clean(address), "/"), "/index.html")
	if draft, found := c.content[target]; found {
		return !draft
	}
	return c.isListPage(target)
}

// isListPage tells if a path is the rest of a paginated section: "blog/page/2".
func (c *checker) isListPage(target string) bool {
	list, number := path.Split(target)
	section, ok := strings.CutSuffix(list, "/page/")
	n, err := strconv.Atoi(number)
	if !ok || err != nil || n < 2 {
		return false
	}
	pages, perPage := 0, 0
	for _, f := range c.files {
		if path.Dir(f.path) != section {
			continue
		}
		if f.isIndex() {
			count, _ := f.fields["paginate_by"].(int64)
			perPage = int(count)
		} else if !f.isDraft() {
			pages++
		}
	}
	return perPage > 0 && (n-1)*perPage < pages
}

// closestMedia returns the file of medias/ whose name looks most like another.
func (c *checker) closestMedia(name string) string {
	entries, _ := os.ReadDir(filepath.Join(c.root, "medias"))
	var names []string
	for _, entry := range entries {
		if !entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	return closest(name, names)
}
