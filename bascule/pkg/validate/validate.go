// Package validate looks for the mistakes in the files of a site: what a build
// would refuse, and above all what it would ignore without a word. It does not
// depend on the admin, and writes nothing.
package validate

import (
	"cmp"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"

	"bascule/pkg/schema"
	"bascule/pkg/ssg"
)

// Problem is a mistake in a file of the site.
type Problem struct {
	File    string // from the root of the site, with slashes
	Line    int    // 0 if it concerns the whole file
	Warning bool   // the site is published as written, but probably not as wanted
	Message string
	Fix     string // what to do about it
}

// checker gathers the problems of a site.
type checker struct {
	root     string
	config   *ssg.SiteConfig
	problems []Problem

	// Published content by path ("", "blog", "blog/article"): true for the drafts.
	content map[string]bool
	files   []*contentFile
	schemas map[string]*schema.SchemaOverride // by section of the root
}

func (c *checker) add(p Problem) { c.problems = append(c.problems, p) }

// Site returns the problems of a site, by file and by line.
func Site(root string) []Problem {
	c := &checker{root: root, content: map[string]bool{"": false}, schemas: map[string]*schema.SchemaOverride{}}
	if _, err := os.Stat(filepath.Join(root, "site.toml")); err != nil {
		return []Problem{{
			File: "site.toml", Message: "fichier introuvable : ce dossier n'est pas un site Bascule",
			Fix: "indiquer la racine du site avec --root, ou en créer un avec « bascule init »",
		}}
	}
	configRead := c.checkConfig()
	c.scanContent()
	for _, file := range c.files {
		c.checkFrontMatter(file)
		c.checkBody(file)
	}
	c.checkContentSources()
	c.checkRootFiles()
	templatesRead := c.checkTemplates()
	if configRead && templatesRead {
		c.checkRender()
	}

	slices.SortStableFunc(c.problems, func(a, b Problem) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line))
	})
	return c.problems
}

// tomlProblem describes a TOML text that cannot be read. firstLine is the line of
// the file where the text starts.
func tomlProblem(file string, firstLine int, err error) Problem {
	p := Problem{File: file, Message: err.Error(), Fix: "corriger la syntaxe TOML ; un texte s'écrit entre guillemets : clé = \"valeur\""}
	var syntax toml.ParseError
	if errors.As(err, &syntax) {
		p.Line = firstLine + syntax.Position.Line - 1
		// The line is already given, counted from the start of the file.
		_, detail, _ := strings.Cut(syntax.Error(), ": ")
		if _, rest, found := strings.Cut(detail, ": "); found {
			detail = rest
		}
		p.Message = "TOML illisible : " + detail
	}
	return p
}

// --- site.toml ---

// checkConfig returns false if a build would refuse site.toml.
func (c *checker) checkConfig() bool {
	const file = "site.toml"
	config, err := ssg.ReadSiteConfig(c.root)
	if err != nil {
		c.config = &ssg.SiteConfig{}
		c.add(tomlProblem(file, 1, err))
		return false
	}
	c.config = config
	data, _ := os.ReadFile(filepath.Join(c.root, file))
	source := string(data)
	add := func(key string, warning bool, message, fix string) {
		c.add(Problem{File: file, Line: tomlLine(source, key, 0), Warning: warning, Message: message, Fix: fix})
	}

	meta, _ := toml.Decode(source, &ssg.SiteConfig{})
	var unknown []string
	for _, key := range meta.Undecoded() {
		if parent, _ := splitKey(key.String()); !slices.Contains(unknown, parent) {
			add(key.String(), true, fmt.Sprintf("réglage inconnu : %s", key), suggestKey(key.String(), configKeys))
		}
		unknown = append(unknown, key.String())
	}

	if config.Title == "" {
		add("title", true, "le site n'a pas de titre", `ajouter title = "Mon site" en haut du fichier`)
	}
	if u, err := url.Parse(config.BaseURL); err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Host == "" {
		add("base_url", true, "base_url n'est pas une adresse complète : le sitemap et le flux seront inutilisables",
			`écrire l'adresse publique du site : base_url = "https://example.com"`)
	}
	ok := true
	if err := ssg.CheckOutputDir(c.root, config); err != nil {
		add("build.output_dir", false, err.Error(), `choisir un dossier réservé au site généré : output_dir = "public"`)
		ok = false
	}
	for _, number := range []struct {
		key      string
		value    int
		min, max int
	}{
		{"build.feed_limit", config.Build.FeedLimit, 0, 0},
		{"menu.max_sections", config.Menu.MaxSections, 0, 0},
		{"medias.max_original_width", config.Medias.MaxOriginalWidth, 0, 0},
		{"medias.thumbnail_width", config.Medias.ThumbnailWidth, 0, 0},
		{"medias.jpeg_quality", config.Medias.JPEGQuality, 0, 100},
	} {
		if number.value < number.min || number.max > 0 && number.value > number.max {
			fix := "écrire un nombre positif"
			if number.max > 0 {
				fix = fmt.Sprintf("écrire un nombre entre 1 et %d", number.max)
			}
			add(number.key, false, fmt.Sprintf("%s : valeur %d impossible", number.key, number.value), fix)
		}
	}
	for _, width := range config.Medias.Widths {
		if width <= 0 {
			add("medias.widths", false, fmt.Sprintf("medias.widths : largeur %d impossible", width), "écrire des largeurs en pixels : widths = [320, 640, 1024]")
		}
	}

	seen := map[string]bool{}
	for i, style := range config.BlockStyles {
		p := Problem{File: file, Line: tomlLine(source, "block_styles", i)}
		switch {
		case style.Name == "" || strings.ContainsAny(style.Name, " \t"):
			p.Message, p.Fix = fmt.Sprintf("nom de bloc impossible : %q", style.Name), `donner un nom sans espace : name = "note"`
		case style.Name == "callout":
			p.Message, p.Fix = "le nom « callout » est réservé aux encadrés de couleur", "choisir un autre nom, ici et dans les pages"
		case seen[style.Name]:
			p.Message, p.Fix = fmt.Sprintf("le bloc « %s » est défini deux fois", style.Name), "supprimer ou renommer l'un des deux"
		case style.Class == "":
			p.Message, p.Fix = fmt.Sprintf("le bloc « %s » n'a pas de classe CSS", style.Name), fmt.Sprintf("ajouter class = \"bloc-%s\"", style.Name)
		}
		seen[style.Name] = true
		if p.Message != "" {
			c.add(p)
		}
	}
	return ok
}

// --- Structure of content/ ---

func (c *checker) scanContent() {
	names, err := ssg.SectionNames(c.root)
	if err != nil {
		c.add(Problem{File: "content", Message: "dossier introuvable ou illisible", Fix: "créer content/, avec un dossier par section"})
		return
	}
	if len(names) == 0 {
		c.add(Problem{File: "content", Message: ssg.ErrLastSection.Error(),
			Fix: "créer une section, par exemple content/articles/_index.md"})
	}
	if limit := c.config.Menu.MaxSections; limit > 0 && len(names) > limit {
		c.add(Problem{File: "content", Message: fmt.Sprintf("%s : %d sections, pour %d au plus", ssg.ErrMenuFull, len(names), limit),
			Fix: "déplacer une section dans une autre, ou augmenter max_sections dans site.toml si le menu a la place"})
	}
	if _, err := os.Stat(filepath.Join(c.root, "content", "_index.md")); err != nil {
		c.add(Problem{File: "content/_index.md", Warning: true, Message: "la page d'accueil n'a pas de contenu",
			Fix: `créer ce fichier, avec un titre : +++, title = "Accueil", +++`})
	}
	c.scanDir("")
}

// scanDir reads a directory of content/, whose path is empty for content/ itself.
func (c *checker) scanDir(dir string) {
	entries, err := os.ReadDir(filepath.Join(c.root, "content", filepath.FromSlash(dir)))
	if err != nil {
		c.add(Problem{File: path.Join("content", dir), Message: "dossier illisible : " + err.Error(), Fix: "vérifier ses droits d'accès"})
		return
	}
	hasIndex := false
	for _, entry := range entries {
		name := entry.Name()
		rel := path.Join(dir, name)
		file := path.Join("content", rel)
		if ssg.IsHidden(name) {
			continue // files of the system or of an editor
		}
		if entry.IsDir() {
			check := ssg.CheckName
			if dir == "" {
				check = ssg.CheckSectionName
			}
			if err := check(name); err != nil {
				c.add(Problem{File: file, Message: err.Error(), Fix: "renommer le dossier : son nom est l'adresse de la section"})
			}
			c.content[rel] = false
			c.scanDir(rel)
			continue
		}
		switch {
		case name == "_index.md":
			hasIndex = true
			c.readContent(rel)
		case name == "_schema.toml":
			c.readSchema(dir)
		case strings.HasSuffix(name, ".md") && dir == "":
			c.add(Problem{File: file, Message: "page ignorée : elle n'est dans aucune section",
				Fix: "la déplacer dans le dossier d'une section, ou en faire une section : " + path.Join("content", strings.TrimSuffix(name, ".md"), "_index.md")})
		case strings.HasSuffix(name, ".md"):
			page := strings.TrimSuffix(rel, ".md")
			if info, err := os.Stat(filepath.Join(c.root, "content", filepath.FromSlash(page))); err == nil && info.IsDir() {
				c.add(Problem{File: file, Message: fmt.Sprintf("la page et la sous-section « %s » ont la même adresse", path.Base(page)),
					Fix: "renommer l'une des deux"})
			}
			if err := ssg.CheckName(path.Base(page)); err != nil {
				c.add(Problem{File: file, Message: err.Error(), Fix: "renommer le fichier : son nom est l'adresse de la page"})
			}
			c.readContent(rel)
		case strings.EqualFold(path.Ext(name), ".md") || strings.EqualFold(path.Ext(name), ".markdown"):
			c.add(Problem{File: file, Message: "page ignorée : son extension n'est pas .md", Fix: "renommer le fichier en " + strings.TrimSuffix(name, path.Ext(name)) + ".md"})
		default:
			c.add(Problem{File: file, Warning: true, Message: "fichier ignoré : seules les pages de content/ sont publiées",
				Fix: "le déplacer dans medias/ ou static/"})
		}
	}
	if !hasIndex && dir != "" {
		c.add(Problem{File: path.Join("content", dir), Warning: true, Message: "section sans _index.md : son titre est le nom du dossier",
			Fix: fmt.Sprintf("créer %s, avec un titre", path.Join("content", dir, "_index.md"))})
	}
}

// checkRootFiles checks racine/, copied to the root of the published site.
func (c *checker) checkRootFiles() {
	_, conflicts, err := ssg.RootFiles(c.root, c.config)
	if err != nil {
		return // content/ cannot be read, which is already reported
	}
	for _, name := range conflicts {
		c.add(Problem{File: "racine/" + name, Message: "le build produit déjà « " + name + " » à la racine du site : cet élément n'est pas publié",
			Fix: "le renommer ou le retirer"})
	}
}

// --- Templates ---

// checkTemplates returns false if a page cannot be rendered.
func (c *checker) checkTemplates() bool {
	ok := true
	for _, e := range ssg.CheckTemplates(c.root, c.config) {
		ok = false
		c.add(Problem{File: path.Join("templates", e.File), Line: e.Line, Message: "template illisible : " + e.Err.Error(),
			Fix: "corriger le template ; en attendant, il est ignoré ou empêche la publication"})
	}

	exists := func(name string) bool {
		_, err := os.Stat(filepath.Join(c.root, "templates", name))
		return err == nil
	}
	ownTemplate := func(name string) bool { return !ssg.IsSharedTemplate(name) && exists(name) }
	need := map[string]string{"index.html": "la page d'accueil"}
	for _, file := range c.files {
		dir, section := path.Dir(file.path), path.Base(path.Dir(file.path))
		if dir == "." {
			continue
		}
		if !ownTemplate(section + ".html") {
			need["section.html"] = "la section " + dir
		}
		if !file.isIndex() && !ownTemplate(section+"-page.html") {
			need["page.html"] = "les pages de la section " + dir
		}
	}
	for name, user := range need {
		if !exists(name) {
			ok = false
			c.add(Problem{File: "templates/" + name, Message: "template introuvable, nécessaire pour " + user,
				Fix: "créer ce fichier ; « bascule init » en donne des exemples"})
		}
	}
	return ok
}

func (c *checker) checkRender() {
	list, err := ssg.CheckRender(c.root)
	if err != nil {
		c.add(Problem{File: "content", Message: err.Error(), Fix: "corriger cette erreur, qui empêche la publication"})
	}
	for _, e := range list {
		c.add(Problem{File: path.Join("templates", e.File), Line: e.Line, Message: fmt.Sprintf("échec du rendu de %s : %v", e.Page, e.Err),
			Fix: "corriger le template, ou le champ de la page qu'il utilise"})
	}
}
