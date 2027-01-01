package ssg

import (
	"fmt"
	"html"
	"math"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/flosch/pongo2/v6"
)

// TemplateSet manages pongo2 templates for a site.
type TemplateSet struct {
	set    *pongo2.TemplateSet
	loader *pongo2.LocalFilesystemLoader
	config *SiteConfig
	tags   []string
}

// NewTemplateSet creates a new template set from the templates/ directory.
func NewTemplateSet(root string, config *SiteConfig) (*TemplateSet, error) {
	tmplDir := filepath.Join(root, "templates")
	loader, err := pongo2.NewLocalFileSystemLoader(tmplDir)
	if err != nil {
		return nil, fmt.Errorf("erreur chargement templates : %w", err)
	}
	set := pongo2.NewSet("bascule", loader)

	ts := &TemplateSet{
		set:    set,
		loader: loader,
		config: config,
	}

	RegisterCustomFilters()

	return ts, nil
}

// SetTags sets the global tags list available via site.tags in templates.
func (ts *TemplateSet) SetTags(tags []string) {
	ts.tags = tags
}

var registerOnce sync.Once

// RegisterCustomFilters registers Bascule's custom pongo2 filters.
// Safe to call multiple times; filters are only registered once.
func RegisterCustomFilters() {
	registerOnce.Do(func() {
		pongo2.RegisterFilter("static_url", filterStaticURL)
		pongo2.RegisterFilter("excerpt", filterExcerpt)
		pongo2.RegisterFilter("reading_time", filterReadingTime)
		pongo2.RegisterFilter("media_url", filterMediaURL)
		pongo2.RegisterFilter("thumb_url", filterThumbURL)
	})
}

// filterStaticURL prefixes a path with / to make it root-relative.
func filterStaticURL(in *pongo2.Value, param *pongo2.Value) (*pongo2.Value, *pongo2.Error) {
	path := in.String()
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return pongo2.AsValue(path), nil
}

// filterExcerpt extracts the first N characters from HTML content (strips tags).
func filterExcerpt(in *pongo2.Value, param *pongo2.Value) (*pongo2.Value, *pongo2.Error) {
	content := in.String()
	// Strip HTML tags
	text := stripHTML(content)
	// Get max length
	maxLen := 200
	if param.Integer() > 0 {
		maxLen = param.Integer()
	}
	// Truncate
	if utf8.RuneCountInString(text) > maxLen {
		runes := []rune(text)
		text = string(runes[:maxLen]) + "…"
	}
	return pongo2.AsValue(text), nil
}

// filterReadingTime estimates reading time from HTML content.
func filterReadingTime(in *pongo2.Value, param *pongo2.Value) (*pongo2.Value, *pongo2.Error) {
	content := in.String()
	text := stripHTML(content)
	words := len(strings.Fields(text))
	minutes := int(math.Ceil(float64(words) / 200.0))
	if minutes < 1 {
		minutes = 1
	}
	return pongo2.AsValue(fmt.Sprintf("%d min", minutes)), nil
}

// filterMediaURL returns the URL for a media file.
func filterMediaURL(in *pongo2.Value, param *pongo2.Value) (*pongo2.Value, *pongo2.Error) {
	name := in.String()
	if !strings.HasPrefix(name, "/") {
		name = "/medias/" + name
	}
	return pongo2.AsValue(name), nil
}

// filterThumbURL returns the thumbnail URL for a media file.
func filterThumbURL(in *pongo2.Value, param *pongo2.Value) (*pongo2.Value, *pongo2.Error) {
	name := strings.TrimPrefix(in.String(), "/medias/")
	if strings.HasPrefix(name, "/") {
		return pongo2.AsValue(name), nil // not a media: it has no thumbnail
	}
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	// Generated files always have a lowercase extension.
	path := "/medias/" + base + "-thumb" + strings.ToLower(ext)
	return pongo2.AsValue(path), nil
}

// styleElement matches the style that a callout with a text color contains.
var styleElement = regexp.MustCompile(`(?s)<style>.*?</style>`)

// stripHTML removes HTML tags and styles from a string.
func stripHTML(s string) string {
	s = styleElement.ReplaceAllString(s, "")
	var result strings.Builder
	inTag := false
	for _, r := range s {
		if r == '<' {
			inTag = true
			continue
		}
		if r == '>' {
			inTag = false
			continue
		}
		if !inTag {
			result.WriteRune(r)
		}
	}
	return html.UnescapeString(result.String())
}

// siteContext builds the "site" template variable.
func (ts *TemplateSet) siteContext() pongo2.Context {
	ctx := pongo2.Context{
		"title":       ts.config.Title,
		"base_url":    ts.config.BaseURL,
		"description": ts.config.Description,
		"language":    ts.config.Language,
	}
	if len(ts.tags) > 0 {
		ctx["tags"] = ts.tags
	}
	return ctx
}

// navContext builds the "nav" template variable from sections.
func navContext(sections []Section) pongo2.Context {
	var navSections []pongo2.Context
	for _, s := range sections {
		sec := sectionToContext(s)
		navSections = append(navSections, sec)
	}
	return pongo2.Context{
		"sections": navSections,
	}
}

// sectionToContext converts a Section to a pongo2 context map.
func sectionToContext(s Section) pongo2.Context {
	ctx := pongo2.Context{
		"name":    s.Name,
		"title":   s.Title,
		"content": s.Content,
		"url":     s.URL,
		"weight":  s.Weight,
	}
	// Add extra fields
	for k, v := range s.FrontMatter {
		if _, exists := ctx[k]; !exists {
			ctx[k] = v
		}
	}
	// Add pages
	var pages []pongo2.Context
	for _, p := range s.Pages {
		pages = append(pages, pageToContext(p))
	}
	ctx["pages"] = pages

	// Add subsections
	if len(s.Subsections) > 0 {
		var subs []pongo2.Context
		for _, sub := range s.Subsections {
			subs = append(subs, sectionToContext(sub))
		}
		ctx["subsections"] = subs
	}

	return ctx
}

// pageToContext converts a Page to a pongo2 context map.
func pageToContext(p Page) pongo2.Context {
	ctx := pongo2.Context{
		"name":    p.Name,
		"title":   p.Title,
		"content": p.Content,
		"url":     p.URL,
		"weight":  p.Weight,
		"draft":   p.Draft,
	}
	// Add extra fields
	for k, v := range p.FrontMatter {
		if _, exists := ctx[k]; !exists {
			ctx[k] = v
		}
	}
	// Add section reference
	if p.Section != nil {
		ctx["section"] = pongo2.Context{
			"name":  p.Section.Name,
			"title": p.Section.Title,
			"url":   p.Section.URL,
		}
	}
	return ctx
}

// IsSharedTemplate tells if a template has its own use, so that it is not the one
// of a section with the same name.
func IsSharedTemplate(name string) bool {
	return slices.Contains([]string{"index.html", "section.html", "page.html", "404.html"}, name)
}

// resolveTemplate finds the right template with fallback.
func (ts *TemplateSet) resolveTemplate(primary, fallback string) (*pongo2.Template, error) {
	if IsSharedTemplate(primary) { // the section has the name of a template with another use
		return ts.set.FromFile(fallback)
	}
	tpl, err := ts.set.FromFile(primary)
	if err == nil {
		return tpl, nil
	}
	return ts.set.FromFile(fallback)
}

// RenderIndex renders the index.html template (home page).
// If homePage is provided, its content and metadata are available via {{ page }}.
func (ts *TemplateSet) RenderIndex(sections []Section, homePage *Page) (string, error) {
	tpl, err := ts.set.FromFile("index.html")
	if err != nil {
		return "", fmt.Errorf("template index.html introuvable : %w", err)
	}
	ctx := pongo2.Context{
		"site": ts.siteContext(),
		"nav":  navContext(sections),
	}

	if homePage != nil {
		ctx["page"] = pageToContext(*homePage)
	}

	return tpl.Execute(ctx)
}

// RenderNotFound renders 404.html, the page of a wrong address.
func (ts *TemplateSet) RenderNotFound(sections []Section) (string, error) {
	tpl, err := ts.set.FromFile("404.html")
	if err != nil {
		return "", fmt.Errorf("template 404.html : %w", err)
	}
	return tpl.Execute(pongo2.Context{
		"site": ts.siteContext(),
		"nav":  navContext(sections),
	})
}

// RenderSection renders a section page (list of pages).
func (ts *TemplateSet) RenderSection(section Section, allSections []Section) (string, error) {
	// Try section-specific template, fallback to section.html
	tpl, err := ts.resolveTemplate(section.Name+".html", "section.html")
	if err != nil {
		return "", fmt.Errorf("template pour section %q introuvable : %w", section.Name, err)
	}
	ctx := pongo2.Context{
		"site":    ts.siteContext(),
		"section": sectionToContext(section),
		"nav":     navContext(allSections),
	}
	return tpl.Execute(ctx)
}

// RenderSectionPaginated renders a section page with paginator context.
func (ts *TemplateSet) RenderSectionPaginated(section Section, allSections []Section, paginator map[string]any) (string, error) {
	tpl, err := ts.resolveTemplate(section.Name+".html", "section.html")
	if err != nil {
		return "", fmt.Errorf("template pour section %q introuvable : %w", section.Name, err)
	}
	ctx := pongo2.Context{
		"site":      ts.siteContext(),
		"section":   sectionToContext(section),
		"nav":       navContext(allSections),
		"paginator": paginator,
	}
	return tpl.Execute(ctx)
}

// RenderPage renders an individual page.
func (ts *TemplateSet) RenderPage(page Page, section Section, allSections []Section) (string, error) {
	// Try section-specific page template, fallback to page.html
	tpl, err := ts.resolveTemplate(section.Name+"-page.html", "page.html")
	if err != nil {
		return "", fmt.Errorf("template pour page %q introuvable : %w", page.Name, err)
	}
	ctx := pongo2.Context{
		"site":    ts.siteContext(),
		"page":    pageToContext(page),
		"section": sectionToContext(section),
		"nav":     navContext(allSections),
	}
	return tpl.Execute(ctx)
}
