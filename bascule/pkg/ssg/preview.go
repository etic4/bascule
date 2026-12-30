package ssg

import (
	"errors"
	"path"
	"strings"
)

// ErrNotAPage is returned when previewing a file that no page is built from.
var ErrNotAPage = errors.New("ce fichier ne correspond à aucune page du site")

// RenderPreview renders one page as a build would, with raw (front matter and
// body) in place of the content of relPath, a path relative to content/.
// Nothing is written. The page is rendered even if it is a draft; the other
// drafts stay out of the menus and lists.
func RenderPreview(root, relPath, raw string) (string, error) {
	relPath = path.Clean(relPath)
	if !strings.HasSuffix(relPath, ".md") {
		return "", ErrNotAPage
	}
	// LoadContent ignores the pages it cannot read, which would be reported as
	// missing below.
	if _, _, err := ParseFrontMatter(raw); err != nil {
		return "", err
	}

	site, err := loadSite(root, map[string]string{relPath: raw})
	if err != nil {
		return "", err
	}
	site.printWarnings()
	if relPath == "_index.md" {
		return site.templates.RenderIndex(site.sections, site.homePage)
	}

	section := findSection(site.sections, strings.Split(path.Dir(relPath), "/"))
	if section == nil {
		return "", ErrNotAPage
	}
	name := strings.TrimSuffix(path.Base(relPath), ".md")
	if name == "_index" {
		return renderFirstSectionPage(*section, site)
	}
	for _, page := range section.Pages {
		if page.Name == name {
			return site.templates.RenderPage(page, *section, site.sections)
		}
	}
	return "", ErrNotAPage
}

// renderFirstSectionPage renders a section, limited to the first page of its
// list if it is paginated.
func renderFirstSectionPage(section Section, site *loadedSite) (string, error) {
	var pages []map[string]any
	for _, p := range section.Pages {
		pages = append(pages, pageToContext(p))
	}
	paginated := buildPaginatorPages(pages, getPaginateBy(section.FrontMatter), section.URL)
	if len(paginated) == 0 {
		return site.templates.RenderSection(section, site.sections)
	}
	return site.templates.RenderSectionPaginated(section, site.sections, paginated[0].Paginator)
}

// findSection returns the section at the given path, or nil.
func findSection(sections []Section, names []string) *Section {
	for i := range sections {
		if sections[i].Name != names[0] {
			continue
		}
		if len(names) == 1 {
			return &sections[i]
		}
		return findSection(sections[i].Subsections, names[1:])
	}
	return nil
}
