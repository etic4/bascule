package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/labstack/echo/v4"

	"bascule/pkg/editor"
	"bascule/pkg/schema"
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

// newField is a field of a page or of a section to create.
type newField struct {
	schema.FieldDef
	Shown bool // at once: the others are added by the user
	Fixed bool // the user cannot remove it
}

// newContentForm describes the fields proposed when a page or a section is created.
type newContentForm struct {
	Fields []newField
	Values map[string]any // of the fields shown at once
	hidden map[string]any // default values of the fields that are not proposed
}

// HasChoices tells if the user can add fields.
func (f newContentForm) HasChoices() bool {
	return slices.ContainsFunc(f.Fields, func(field newField) bool { return !field.Fixed })
}

func (s *Server) newContentForm(isSection bool, parent string) newContentForm {
	site := s.siteSchema()
	form := newContentForm{Values: map[string]any{}, hidden: map[string]any{}}
	fields, sortedByDate := site.NewSectionFields(), false
	if !isSection {
		fields = site.NewPageFields(parent)
		if index, err := editor.ReadFile(s.ProjectRoot, path.Join(parent, "_index.md")); err == nil {
			sortedByDate = ssg.SortsByDate(index.FrontMatter)
		}
		if site != nil {
			name, _, _ := strings.Cut(parent, "/")
			for _, field := range site.Sections[name].PageFields {
				if field.Hidden && hasDefault(field) {
					form.hidden[field.Name] = field.Default
				}
			}
		}
	}
	for _, field := range fields {
		if field.Name == "draft" {
			field.Label = "" // the same as in the editor
		}
		// In a section sorted by date, every page has one: see editor.CreatePage.
		isSortKey := sortedByDate && field.Name == "date"
		item := newField{FieldDef: field, Fixed: field.Required && field.Type != "boolean" || isSortKey}
		item.Required = item.Fixed
		item.Shown = item.Fixed || hasDefault(field)
		if date, ok := field.Default.(time.Time); ok {
			form.Values[field.Name] = date.Format(time.DateOnly)
		} else if hasDefault(field) {
			form.Values[field.Name] = field.Default
		} else if item.Shown && field.Name == "date" {
			form.Values[field.Name] = time.Now().Format(time.DateOnly)
		}
		form.Fields = append(form.Fields, item)
	}
	slices.SortStableFunc(form.Fields, func(a, b newField) int { return rank(a) - rank(b) })
	return form
}

// hasDefault ignores false: a missing boolean is already false.
func hasDefault(field schema.FieldDef) bool {
	return field.Default != nil && field.Default != any(false)
}

func rank(field newField) int {
	switch {
	case field.Fixed:
		return 0
	case field.Shown:
		return 1
	}
	return 2
}

// values returns the front matter of the new content. chosen is the JSON of the
// fields filled by the user, empty to use the default values.
func (f newContentForm) values(chosen string) (map[string]any, error) {
	values := f.Values
	if chosen != "" {
		values = nil
		if err := json.Unmarshal([]byte(chosen), &values); err != nil {
			return nil, err
		}
		for name := range values {
			if !slices.ContainsFunc(f.Fields, func(field newField) bool { return field.Name == name }) {
				return nil, fmt.Errorf("champ inattendu : %s", name)
			}
		}
	}
	all := maps.Clone(f.hidden)
	maps.Copy(all, values)
	return all, nil
}

// partNewFields — GET /admin/content/fields?type=page&parent=blog
func (s *Server) partNewFields(c echo.Context) error {
	form := s.newContentForm(c.QueryParam("type") == "subsection", c.QueryParam("parent"))
	return s.UI.RenderPart(c.Response(), c.Request(), http.StatusOK, "dashboard", "new-fields", form)
}

// createContent — POST /admin/content
//
// Creates a page or a section at the end of the section "parent". Without a
// parent, it is a section of the site. "fields" is described in values.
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

	fields, err := s.newContentForm(isSection, parent).values(c.FormValue("fields"))
	if err != nil {
		return c.String(http.StatusBadRequest, err.Error())
	}

	message, file := "Création page ", slug+".md"
	create := func(weight int64) error {
		return editor.CreatePage(s.ProjectRoot, parent, slug, title, weight, fields)
	}
	if isSection {
		message, file = "Création sous-section ", path.Join(slug, "_index.md")
		create = func(weight int64) error {
			return editor.CreateSubsection(s.ProjectRoot, parent, slug, title, weight, fields)
		}
		if parent == "" {
			message = "Création section "
			create = func(weight int64) error { return editor.CreateSection(s.ProjectRoot, slug, title, weight, fields) }
		}
	}

	err = s.mutate(username, func() error {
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
