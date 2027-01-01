package server

import (
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v4"

	"bascule/pkg/editor"
	"bascule/pkg/schema"
	"bascule/pkg/snapshot"
	"bascule/pkg/ssg"
	"bascule/pkg/validate"
)

// editPage is the data of the "editor" page.
type editPage struct {
	Path    string // file being edited, in content/; empty if there is none
	File    editor.FileContent
	Form    editForm
	Publish publishState
	Styles  []ssg.BlockStyle // of the blocks, in site.toml
	Section string           // directory to delete when the file is the _index.md of a section
	IsLast  bool             // this section is the only one of the site: it cannot be deleted
	Message string           // key of a text, about what the user just did
	Error   string           // why the file could not be read
}

// pageEdit — GET /admin/edit?path=blog/article.md
func (s *Server) pageEdit(c echo.Context) error {
	data, status := editPage{Path: c.QueryParam("path")}, http.StatusOK
	if dir, name := path.Split(path.Clean(data.Path)); dir != "" && name == "_index.md" {
		data.Section = dir
		names, err := ssg.SectionNames(s.ProjectRoot)
		data.IsLast = err == nil && len(names) == 1 && names[0]+"/" == dir
	}
	if key := c.QueryParam("ok"); key == "deleted" || key == "page_restored" {
		data.Message = key
	}
	if data.Path != "" {
		var err error
		data.File, err = editor.ReadFile(s.ProjectRoot, data.Path)
		if errors.Is(err, fs.ErrNotExist) && s.isDirectory(data.Section) {
			// The section is in the menu under the name of its directory. Saving
			// will create its _index.md.
			data.File = editor.FileContent{FrontMatter: map[string]any{"title": path.Base(data.Section)}}
			err = nil
		}
		if err != nil {
			status = http.StatusInternalServerError
			if errors.Is(err, fs.ErrNotExist) {
				status = http.StatusNotFound
			}
			data = editPage{Error: err.Error()}
		}
	}
	data.Form = s.editForm(data.Path, data.File.FrontMatter)
	data.Publish = s.publishState(data.Path)
	if config, err := ssg.ReadSiteConfig(s.ProjectRoot); err == nil { // otherwise reported when publishing
		data.Styles = config.BlockStyles
	}
	return s.renderPage(c, status, "editor", data)
}

// isDirectory tells if a section exists in content/.
func (s *Server) isDirectory(section string) bool {
	if section == "" {
		return false
	}
	dir, err := editor.SafePath(s.ProjectRoot, section)
	if err != nil {
		return false
	}
	info, err := os.Stat(dir)
	return err == nil && info.IsDir()
}

// --- Front matter ---

// editForm describes the fields shown for a file. The others are kept as they are.
type editForm struct {
	TitleLabel string // empty for the usual one
	NeedsTitle bool
	HasDraft   bool
	Fields     []schema.FieldDef // in the settings dialog
}

// Images returns the fields that the page shows above its text, so that they are
// not forgotten in the settings.
func (f editForm) Images() []schema.FieldDef {
	return slices.DeleteFunc(slices.Clone(f.Fields), func(field schema.FieldDef) bool { return field.Type != "image" })
}

func (s *Server) editForm(file string, frontMatter map[string]any) editForm {
	var fields []schema.FieldDef
	if site := s.siteSchema(); site != nil {
		section, _, _ := strings.Cut(file, "/")
		fields = site.Sections[section].PageFields
		if path.Base(file) == "_index.md" {
			fields = site.Sections[section].SectionFields
		}
	}
	if len(fields) == 0 { // home page, or section created since the last publication
		var form editForm
		if frontMatter["sort_by"] != nil {
			form.Fields = []schema.FieldDef{{Name: "sort_by", Type: "text"}}
		}
		return form
	}

	var form editForm
	itself := strings.TrimSuffix(strings.TrimSuffix(file, ".md"), "/_index")
	for _, field := range fields {
		switch {
		case field.Name == "title":
			form.TitleLabel, form.NeedsTitle = field.Label, field.Required
		case field.Name == "draft":
			form.HasDraft = true
		case !field.Hidden:
			if field.Name == "content_source" {
				field.Options = slices.DeleteFunc(slices.Clone(field.Options), func(o schema.SelectOption) bool { return o.Value == itself })
			}
			form.Fields = append(form.Fields, field)
		}
	}
	return form
}

// pageDefaults returns the values that _schema.toml gives to the new pages of a
// section.
func (s *Server) pageDefaults(section string) map[string]any {
	site := s.siteSchema()
	if site == nil {
		return nil
	}
	values := map[string]any{}
	name, _, _ := strings.Cut(section, "/")
	for _, field := range site.Sections[name].PageFields {
		if field.Default != nil && field.Default != any(false) { // a missing boolean is already false
			values[field.Name] = field.Default
		}
	}
	return values
}

// contentSource — GET /admin/edit/source?of=blog/article
// Returns the page whose text is displayed by those that name it in "content_source".
func (s *Server) contentSource(c echo.Context) error {
	name := c.QueryParam("of")
	for _, file := range []string{name + "/_index.md", name + ".md"} {
		content, err := editor.ReadFile(s.ProjectRoot, file)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		title, _ := content.FrontMatter["title"].(string)
		if title == "" {
			title = path.Base(name)
		}
		return c.JSON(http.StatusOK, map[string]string{"title": title, "url": editURL(file), "body": content.Body})
	}
	return c.JSON(http.StatusNotFound, map[string]string{"error": "page introuvable"})
}

// --- State of the publication ---

type publishState struct {
	Page    string    // of the file being edited: "never", "modified" or "published"
	Last    time.Time // last publication, zero if there was none
	Pending int       // pages changed since then
	Saved   time.Time // last save since the page was opened
}

func (s *Server) publishState(file string) publishState {
	last, pending, err := s.pendingPages()
	if err != nil { // reported by the sidebar
		return publishState{Page: "never"}
	}
	state := publishState{Page: "published", Last: last, Pending: len(pending)}
	if last.IsZero() {
		state.Page = "never"
	} else if slices.ContainsFunc(pending, func(p pendingPage) bool { return p.Path == file }) {
		state.Page = "modified"
	}
	return state
}

// partEditState — GET /admin/edit/state?path=X&saved=<milliseconds>
// Returns what changes when a page is saved or the site published.
func (s *Server) partEditState(c echo.Context) error {
	file := c.QueryParam("path")
	state := s.publishState(file)
	if saved, err := strconv.ParseInt(c.QueryParam("saved"), 10, 64); err == nil && saved > 0 {
		state.Saved = time.UnixMilli(saved)
	}
	p := page{Data: state, contentMenu: s.contentMenu(file)}
	return s.UI.RenderPart(c.Response(), c.Request(), http.StatusOK, "editor", "edit-state", p)
}

// partProblems — GET /admin/edit/problems
// Returns the errors in the files of the site, asked after a publication. The
// answer is empty if there are none.
func (s *Server) partProblems(c echo.Context) error {
	problems := slices.DeleteFunc(validate.Site(s.ProjectRoot), func(p validate.Problem) bool { return p.Warning })
	list := make([]siteProblem, len(problems))
	for i, p := range problems {
		list[i].Problem = p
		if page, ok := strings.CutPrefix(p.File, "content/"); ok && strings.HasSuffix(page, ".md") {
			list[i].URL = editURL(page)
		}
	}
	return s.UI.RenderPart(c.Response(), c.Request(), http.StatusOK, "editor", "problems", list)
}

type siteProblem struct {
	validate.Problem
	URL string // editor of the page, if it is one
}

// partLinkTargets — GET /admin/edit/links
func (s *Server) partLinkTargets(c echo.Context) error {
	tree, err := s.contentTree("")
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	return s.UI.RenderPart(c.Response(), c.Request(), http.StatusOK, "editor", "link-targets", tree)
}

// LinkTarget is how the links to this page are written.
func (n treeNode) LinkTarget() string {
	return "@/" + strings.TrimPrefix(strings.TrimSuffix(strings.TrimSuffix("/"+n.Path, ".md"), "/_index"), "/")
}

// --- Versions of a file ---

// partVersions — GET /admin/history/versions?path=content/blog/article.md
func (s *Server) partVersions(c echo.Context) error {
	file := c.QueryParam("path")
	versions, err := s.snapshots.store.FileHistory(file)
	if err != nil {
		return snapshotError(c, err)
	}
	role, _ := c.Get("role").(string)
	return s.UI.RenderPart(c.Response(), c.Request(), http.StatusOK, "history", "versions", struct {
		Versions   []snapshot.Snapshot
		CanRestore bool
	}{versions[:min(len(versions), defaultSnapshotLimit)], mayRestore(role, file)})
}

// partVersion — GET /admin/snapshots/:id/version?path=content/blog/article.md
func (s *Server) partVersion(c echo.Context) error {
	data := struct {
		IsPage bool
		Page   editor.FileContent
	}{IsPage: isPage(c.QueryParam("path"))}
	if data.IsPage {
		var err error
		if data.Page, err = s.snapshotPage(c); err != nil {
			return snapshotError(c, err)
		}
	}
	return s.UI.RenderPart(c.Response(), c.Request(), http.StatusOK, "history", "version", data)
}
