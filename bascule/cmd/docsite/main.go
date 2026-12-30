// Command docsite builds the website of the documentation. The pages of doc/ can
// be read as they are on a forge: their links are relative, their order is in
// _meta.toml. This program makes a Bascule site of them, with the templates of
// site/.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"

	"bascule/pkg/ssg"
	"bascule/pkg/ssg/extensions"
	"bascule/pkg/validate"
)

func main() {
	doc := flag.String("doc", "../doc", "dossier de la documentation")
	source := flag.String("site", "../site", "réglages, templates et styles du site")
	out := flag.String("out", "../build/site", "site à écrire ; remplacé s'il existe")
	flag.Parse()
	if err := run(*doc, *source, *out); err != nil {
		fmt.Fprintf(os.Stderr, "Erreur : %v\n", err)
		os.Exit(1)
	}
}

func run(doc, source, out string) error {
	if err := writeSite(doc, source, out); err != nil {
		return err
	}
	problems := validate.Site(out)
	for _, p := range problems {
		fmt.Fprintf(os.Stderr, "%s:%d : %s\n", p.File, p.Line, p.Message)
	}
	if len(problems) > 0 {
		return errors.New("la documentation contient des erreurs")
	}
	return ssg.Build(out)
}

// meta is a _meta.toml file: at the root of doc/ it lists the sections, and in a
// section its pages.
type meta struct {
	Title       string
	Description string
	Sections    []string
	Pages       []string
}

// writeSite writes the sources of the site.
func writeSite(doc, source, out string) error {
	if err := removeSite(out); err != nil {
		return err
	}
	if err := os.CopyFS(out, os.DirFS(source)); err != nil {
		return err
	}
	c := converter{doc: doc, content: filepath.Join(out, "content")}
	root, err := c.readMeta(".")
	if err != nil {
		return err
	}
	if err := c.convert("README.md", "_index.md", map[string]any{}); err != nil {
		return err
	}
	for i, section := range root.Sections {
		m, err := c.readMeta(section)
		if err != nil {
			return err
		}
		fields := map[string]any{"title": m.Title, "resume": m.Description, "weight": int64(i+1) * 10}
		if err := c.convert(section+"/README.md", section+"/_index.md", fields); err != nil {
			return err
		}
		if err := c.checkPages(section, m.Pages); err != nil {
			return err
		}
		for j, page := range m.Pages {
			name := section + "/" + page + ".md"
			if err := c.convert(name, name, map[string]any{"weight": int64(j+1) * 10}); err != nil {
				return err
			}
		}
	}
	return nil
}

// removeSite removes out if it is a site. It refuses any other directory, unless
// it is empty.
func removeSite(out string) error {
	entries, err := os.ReadDir(out)
	if errors.Is(err, fs.ErrNotExist) || err == nil && len(entries) == 0 {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(out, "site.toml")); err != nil {
		return fmt.Errorf("%s n'est pas un site : il n'est pas remplacé", out)
	}
	return os.RemoveAll(out)
}

type converter struct{ doc, content string }

func (c converter) readMeta(dir string) (m meta, err error) {
	_, err = toml.DecodeFile(filepath.Join(c.doc, dir, "_meta.toml"), &m)
	return m, err
}

// checkPages finds the pages that _meta.toml forgets.
func (c converter) checkPages(section string, pages []string) error {
	files, err := filepath.Glob(filepath.Join(c.doc, section, "*.md"))
	if err != nil {
		return err
	}
	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), ".md")
		if name != "README" && !slices.Contains(pages, name) {
			return fmt.Errorf("%s/%s.md n'est pas dans %s/_meta.toml", section, name, section)
		}
	}
	return nil
}

// convert writes a page of doc/ in content/. Its title becomes a field, unless
// there is already one.
func (c converter) convert(from, to string, fields map[string]any) error {
	text, err := os.ReadFile(filepath.Join(c.doc, from))
	if err != nil {
		return err
	}
	heading, body, _ := strings.Cut(string(text), "\n")
	title, ok := strings.CutPrefix(heading, "# ")
	if !ok {
		return fmt.Errorf("%s ne commence pas par un titre", from)
	}
	if fields["title"] == nil {
		fields["title"] = strings.ReplaceAll(title, "`", "")
	}
	if body, err = c.convertLinks(strings.TrimSpace(body), path.Dir(from)); err != nil {
		return fmt.Errorf("%s : %w", from, err)
	}
	page, err := ssg.SerializeFrontMatter(fields, body)
	if err != nil {
		return err
	}
	file := filepath.Join(c.content, to)
	if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
		return err
	}
	return os.WriteFile(file, []byte(page), 0644)
}

var (
	fence = regexp.MustCompile("^\\s*(`{3,})")
	// Code comes first, so that the links it contains are left alone.
	codeOrLink = regexp.MustCompile("`[^`]*`|\\]\\(([^)\\s]+)\\)")
	external   = regexp.MustCompile(`^([a-z]+:|#|/|@)`)
)

// convertLinks replaces the relative links of a page in dir by links of Bascule:
// "../contenu/pages.md" becomes "@/contenu/pages".
func (c converter) convertLinks(body, dir string) (string, error) {
	var failed error
	lines, code := strings.Split(body, "\n"), ""
	for i, line := range lines {
		if m := fence.FindStringSubmatch(line); m != nil && code == "" {
			code = m[1]
			continue
		}
		if code != "" {
			if strings.TrimSpace(line) == code {
				code = ""
			}
			continue
		}
		lines[i] = codeOrLink.ReplaceAllStringFunc(line, func(text string) string {
			target := codeOrLink.FindStringSubmatch(text)[1]
			if target == "" || external.MatchString(target) {
				return text
			}
			link, err := c.link(dir, target)
			if err != nil {
				failed = err
			}
			return "](" + link + ")"
		})
	}
	return strings.Join(lines, "\n"), failed
}

func (c converter) link(dir, target string) (string, error) {
	file, anchor, hasAnchor := strings.Cut(target, "#")
	file = path.Join(dir, file)
	if _, err := os.Stat(filepath.Join(c.doc, file)); err != nil || strings.HasPrefix(file, "..") || path.Ext(file) != ".md" {
		return "", fmt.Errorf("lien vers %s, qui n'est pas une page de la documentation", target)
	}
	page := strings.TrimSuffix(strings.TrimSuffix(strings.TrimSuffix(file, ".md"), "README"), "/")
	if !hasAnchor {
		return "@/" + page, nil
	}
	// The forges keep the accents in the anchors.
	return strings.TrimSuffix("/"+page, "/") + "/#" + extensions.Slugify(anchor), nil
}
