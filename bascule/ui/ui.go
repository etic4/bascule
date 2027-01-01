// Package ui holds the pages of the admin: HTML templates, style, scripts,
// icons and texts. Everything is embedded in the binary and nothing is compiled.
package ui

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
	"time"
)

// The icons are from Lucide 0.486 (https://lucide.dev), under the names it gives
// them. Its license is in the licenses package.
//
//go:embed templates static i18n icons.json
var embedded embed.FS

// sourceURL is where the users of the admin find its source code, as the AGPL
// requires. A modified version must give the address of its own code.
const sourceURL = "https://github.com/etic4/bascule"

// UI renders the pages of the admin.
type UI struct {
	fsys fs.FS
	live bool // read the files again for each page
	*files
}

type files struct {
	pages     map[string]*template.Template // by file name, without extension
	languages map[string]texts
	icons     map[string]template.HTML
}

// New returns the admin embedded in the binary.
func New() (*UI, error) {
	return load(embedded, false)
}

// FromDir returns the admin read from a directory, again for each page, to see
// the changes without recompiling.
func FromDir(dir string) (*UI, error) {
	return load(os.DirFS(dir), true)
}

func load(fsys fs.FS, live bool) (*UI, error) {
	files, err := loadFiles(fsys)
	if err != nil {
		return nil, fmt.Errorf("interface d'administration : %w", err)
	}
	return &UI{fsys: fsys, live: live, files: files}, nil
}

func loadFiles(fsys fs.FS) (*files, error) {
	f := &files{pages: map[string]*template.Template{}, languages: map[string]texts{}}
	for _, language := range Languages {
		list, err := loadTexts(fsys, language.Code)
		if err != nil {
			return nil, err
		}
		f.languages[language.Code] = list
	}
	data, err := fs.ReadFile(fsys, "icons.json")
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &f.icons); err != nil {
		return nil, fmt.Errorf("icons.json : %w", err)
	}

	// Templates in templates/ are shared, each file of templates/pages/ is a page.
	shared, err := template.New("").Funcs(f.funcs(nil)).ParseFS(fsys, "templates/*.html")
	if err != nil {
		return nil, err
	}
	pages, err := fs.Glob(fsys, "templates/pages/*.html")
	if err != nil {
		return nil, err
	}
	for _, file := range pages {
		page, err := template.Must(shared.Clone()).ParseFS(fsys, file)
		if err != nil {
			return nil, err
		}
		f.pages[strings.TrimSuffix(path.Base(file), ".html")] = page
	}
	return f, nil
}

// funcs returns the functions of the templates, for a request. They only need
// their names to parse the templates, without a request.
func (f *files) funcs(r *http.Request) template.FuncMap {
	language, theme, accent, zone := Languages[0].Code, Themes[0], Themes[0].DefaultAccent, time.Local
	if r != nil {
		if code := cookieValue(r, languageCookie); f.languages[code] != nil {
			language = code
		}
		theme, accent = themeOf(r)
		if name := cookieValue(r, "bascule_tz"); name != "" {
			if z, err := time.LoadLocation(name); err == nil {
				zone = z
			}
		}
	}
	now, texts := time.Now(), f.languages[language]
	return template.FuncMap{
		"lang":       func() string { return language },
		"themeClass": func() string { return "theme-" + theme.ID },
		"themeStyle": func() template.CSS { return theme.style(accent) },
		"t":          texts.t,
		"fieldName":  texts.fieldName,
		"value":      texts.value,
		"words":      strings.Fields,
		"icon":       f.icon,
		"sourceURL":  func() string { return sourceURL },
		"dateTime": func(d time.Time) string {
			d = d.In(zone)
			return texts.t("time_date", "date", d.Format("02/01/06"), "time", d.Format("15:04"))
		},
		"ago":      func(d time.Time) string { return texts.ago(d, now) },
		"shortAgo": func(d time.Time) string { return texts.shortAgo(d.In(zone), now) },
	}
}

func (f *files) icon(name string, size int) (template.HTML, error) {
	paths, ok := f.icons[name]
	if !ok {
		return "", fmt.Errorf("icône inconnue : %s", name)
	}
	return template.HTML(fmt.Sprintf(
		`<svg width="%d" height="%d" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">%s</svg>`, size, size, paths)), nil
}

// Render writes a page, in the language and the theme of the browser.
func (u *UI) Render(w http.ResponseWriter, r *http.Request, status int, page string, data any) error {
	return u.RenderPart(w, r, status, page, "layout", data)
}

// RenderPart writes one template of a page, to update it without reloading.
func (u *UI) RenderPart(w http.ResponseWriter, r *http.Request, status int, page, name string, data any) error {
	files := u.files
	if u.live {
		var err error
		if files, err = loadFiles(u.fsys); err != nil {
			return err
		}
	}
	source, ok := files.pages[page]
	if !ok {
		return fmt.Errorf("page inconnue : %s", page)
	}
	// The functions depend on the request: each one has its own copy.
	copied, err := source.Clone()
	if err != nil {
		return err
	}
	var html bytes.Buffer // nothing is sent if the template fails
	if err := copied.Funcs(files.funcs(r)).ExecuteTemplate(&html, name, data); err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, err = html.WriteTo(w)
	return err
}

func cookieValue(r *http.Request, name string) string {
	cookie, err := r.Cookie(name)
	if err != nil {
		return ""
	}
	value, err := url.PathUnescape(cookie.Value) // written by encodeURIComponent
	if err != nil {
		return ""
	}
	return value
}
