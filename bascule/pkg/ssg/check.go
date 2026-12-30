package ssg

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/flosch/pongo2/v6"
)

// TemplateError is a template that cannot be read, or fails when a page is
// rendered.
type TemplateError struct {
	File string // in templates/
	Line int    // 0 if unknown
	Err  error
	Page string // address of the page being rendered, if any
}

func newTemplateError(root, file, page string, err error) TemplateError {
	e := TemplateError{File: file, Page: page, Err: err}
	var located *pongo2.Error
	if errors.As(err, &located) {
		e.Line = located.Line
		if located.OrigError != nil {
			e.Err = located.OrigError
		}
		if located.Filename != "" {
			e.File = located.Filename
		}
		// An error in an included template is wrapped by the one that includes it.
		if inner := (*pongo2.Error)(nil); errors.As(e.Err, &inner) {
			return newTemplateError(root, e.File, page, e.Err)
		}
	}
	templates, err := filepath.Abs(filepath.Join(root, "templates"))
	if err == nil && filepath.IsAbs(e.File) {
		if rel, err := filepath.Rel(templates, e.File); err == nil {
			e.File = rel
		}
	}
	e.File = filepath.ToSlash(e.File)
	return e
}

// CheckTemplates reads all the templates of a site. A build would use
// section.html or page.html in place of those that cannot be read.
func CheckTemplates(root string, config *SiteConfig) []TemplateError {
	templates, err := NewTemplateSet(root, config)
	if err != nil {
		return []TemplateError{newTemplateError(root, "", "", err)}
	}
	var list []TemplateError
	seen := map[string]bool{}
	dir := filepath.Join(root, "templates")
	filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".html") {
			return nil
		}
		name, _ := filepath.Rel(dir, path)
		if _, err := templates.set.FromFile(name); err != nil {
			e := newTemplateError(root, name, "", err)
			// The error of a shared template comes back in each one that uses it.
			if key := fmt.Sprint(e.File, e.Line); !seen[key] {
				seen[key] = true
				list = append(list, e)
			}
		}
		return nil
	})
	return list
}

// CheckRender renders all the pages of a site, without writing them.
func CheckRender(root string) ([]TemplateError, error) {
	site, err := loadSite(root, nil)
	if err != nil {
		return nil, err
	}
	var list []TemplateError
	seen := map[string]bool{}
	check := func(url string, err error) {
		if err == nil {
			return
		}
		e := newTemplateError(root, "", url, err)
		if key := fmt.Sprint(e.File, e.Line); !seen[key] {
			seen[key] = true
			list = append(list, e)
		}
	}

	_, err = site.templates.RenderIndex(site.sections, site.homePage)
	check("/", err)
	if hasNotFoundPage(root) {
		_, err := site.templates.RenderNotFound(site.sections)
		check("/404.html", err)
	}
	var walk func(sections []Section)
	walk = func(sections []Section) {
		for _, section := range sections {
			_, err := renderFirstSectionPage(section, site)
			check(section.URL, err)
			for _, page := range section.Pages {
				_, err := site.templates.RenderPage(page, section, site.sections)
				check(page.URL, err)
			}
			walk(section.Subsections)
		}
	}
	walk(site.sections)
	return list, nil
}

// CheckOutputDir returns why a build would refuse the output_dir of a site.
func CheckOutputDir(root string, config *SiteConfig) error {
	final, err := filepath.Abs(filepath.Join(root, config.Build.OutputDir))
	if err != nil {
		return err
	}
	return checkOutputDir(root, final)
}
