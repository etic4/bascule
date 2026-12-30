package server

import (
	"errors"
	"fmt"
	"net/http"
	"path"
	"strings"

	"github.com/labstack/echo/v4"

	"bascule/pkg/editor"
	"bascule/pkg/ssg"
	"bascule/pkg/ssg/extensions"
)

// The changes made from the sidebar are sent by a script, so that the page
// stays open. The answer is the updated tree, or the text of the error. "current"
// is the file being edited, if there is one.

func (s *Server) partContentTree(c echo.Context) error {
	return s.UI.RenderPart(c.Response(), c.Request(), http.StatusOK, "dashboard", "content-tree", s.contentMenu(c.FormValue("current")))
}

var errSlugTaken = errors.New("ce slug existe déjà")

// createContent — POST /admin/content
//
// Creates a page or a section at the end of the section "parent". Without a
// parent, it is a section of the site.
func (s *Server) createContent(c echo.Context) error {
	username, _ := c.Get("username").(string)
	kind, parent := c.FormValue("type"), c.FormValue("parent")
	title, slug := strings.TrimSpace(c.FormValue("title")), strings.TrimSpace(c.FormValue("slug"))
	if slug == "" {
		slug = extensions.Slugify(title)
	}
	isSection := kind == "subsection"
	if title == "" || slug == "" || !isSection && (kind != "page" || parent == "") {
		return c.String(http.StatusBadRequest, "requête invalide")
	}

	message, file := "Création page ", slug+".md"
	create := func(weight int64) error {
		return editor.CreatePage(s.ProjectRoot, parent, slug, title, weight, s.pageDefaults(parent))
	}
	if isSection {
		message, file = "Création sous-section ", path.Join(slug, "_index.md")
		create = func(weight int64) error { return editor.CreateSubsection(s.ProjectRoot, parent, slug, title, weight) }
		if parent == "" {
			message = "Création section "
			create = func(weight int64) error { return editor.CreateSection(s.ProjectRoot, slug, title, weight) }
		}
	}

	err := s.mutate(username, func() error {
		siblings, err := editor.ListContent(s.ProjectRoot)
		if err != nil {
			return err
		}
		if parent != "" {
			section := findSection(siblings, parent+"/")
			if section == nil {
				return fmt.Errorf("section '%s' introuvable", parent)
			}
			siblings = section.Children
		}
		if editor.CheckSlugExists(s.ProjectRoot, parent, slug) {
			return errSlugTaken
		}
		var last int64
		for _, node := range siblings {
			if node.IsSection == isSection {
				last = max(last, node.Weight)
			}
		}
		return create(last + 10)
	}, message+path.Join(parent, slug), []string{path.Join("content", parent, file)})
	if errors.Is(err, errSlugTaken) || errors.Is(err, ssg.ErrMenuFull) {
		return c.String(http.StatusConflict, err.Error())
	}
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	return s.partContentTree(c)
}

func findSection(nodes []editor.ContentNode, dir string) *editor.ContentNode {
	for i, node := range nodes {
		if node.IsSection && node.Path == dir {
			return &nodes[i]
		}
		if node.IsSection && strings.HasPrefix(dir, node.Path) {
			return findSection(node.Children, dir)
		}
	}
	return nil
}

// reorderContent — POST /admin/content/reorder
//
// "path" is repeated: the files of a section, or the _index.md of the sections,
// in their new order.
func (s *Server) reorderContent(c echo.Context) error {
	username, _ := c.Get("username").(string)
	form, err := c.FormParams()
	if err != nil || len(form["path"]) == 0 {
		return c.String(http.StatusBadRequest, "requête invalide")
	}
	paths := form["path"]
	files := make([]string, len(paths))
	for i, p := range paths {
		files[i] = path.Join("content", p)
	}
	message := "Nouvel ordre des sections"
	if dir, name := path.Split(paths[0]); name != "_index.md" {
		message = "Nouvel ordre dans " + strings.TrimSuffix(dir, "/")
	}
	err = s.mutate(username, func() error { return editor.Reorder(s.ProjectRoot, paths) }, message, files)
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	return s.partContentTree(c)
}
