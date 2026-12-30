package ssg

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"

	"bascule/pkg/ssg/extensions"
)

// newMarkdownExtensions returns the extensions that define the syntax of the
// pages. Those that only change the links are added by newMarkdown.
func newMarkdownExtensions(config *SiteConfig) []goldmark.Extender {
	styleMap := make(map[string]string)
	for _, bs := range config.BlockStyles {
		styleMap[bs.Name] = bs.Class
	}
	return []goldmark.Extender{
		extension.NewTable(),
		extensions.NewImageAttrsExtension(),
		extensions.NewFencedDivExtension(styleMap),
		extensions.NewHighlightExtension(),
		extensions.NewUnderlineExtension(),
		extensions.NewTextAlignExtension(),
	}
}

// ParseMarkdown returns the tree of a text, as a build reads it, but with its
// links as they are written.
func ParseMarkdown(source []byte, config *SiteConfig) ast.Node {
	md := goldmark.New(goldmark.WithExtensions(newMarkdownExtensions(config)...))
	return md.Parser().Parse(text.NewReader(source))
}

// newMarkdown creates a goldmark instance with the site's extensions configured.
// knownPaths enables internal link validation (pass nil to skip).
func newMarkdown(config *SiteConfig, knownPaths map[string]bool) (goldmark.Markdown, *extensions.InternalLinkTransformer) {
	linkTransformer, internalLinkExt := extensions.NewInternalLinkExtension(knownPaths)
	mdExtensions := append(newMarkdownExtensions(config), internalLinkExt)
	if config.Build.ExternalLinksTargetBlank == nil || *config.Build.ExternalLinksTargetBlank {
		mdExtensions = append(mdExtensions, extensions.NewExternalLinkExtension())
	}
	return goldmark.New(
		goldmark.WithExtensions(mdExtensions...),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
	), linkTransformer
}

// LoadContent reads the content/ directory and returns sections with their pages.
// Markdown is converted to HTML using goldmark with custom extensions.
// Drafts are excluded. Pages and sections are sorted by weight,
// or by date for the pages of a section that asks for it.
// overrides replaces the raw content (front matter and body) of some files; its
// keys are paths relative to content/, such as "blog/article.md". A page listed
// there is kept even if it is a draft.
func LoadContent(root string, config *SiteConfig, overrides map[string]string) ([]Section, error) {
	sections, warnings, err := loadContent(root, config, overrides)
	(&loadedSite{warnings: warnings}).printWarnings()
	return sections, err
}

// loadContent is LoadContent, but returns the warnings instead of printing them.
func loadContent(root string, config *SiteConfig, overrides map[string]string) ([]Section, []string, error) {
	contentDir := filepath.Join(root, "content")

	knownPaths := collectKnownPaths(contentDir)

	md, linkTransformer := newMarkdown(config, knownPaths)

	sections, err := loadSections(contentDir, "", md, linkTransformer, contentDir, overrides)
	return sections, linkTransformer.Warnings, err
}

// loadSections reads sections from a directory, recursively loading subsections.
// urlPrefix is the URL path prefix (e.g. "" for top-level, "/parent/" for nested).
func loadSections(dir string, urlPrefix string, md goldmark.Markdown, linkTransformer *extensions.InternalLinkTransformer, contentDir string, overrides map[string]string) ([]Section, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("erreur lecture %s : %w", dir, err)
	}

	var sections []Section
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dirName := entry.Name()
		dirPath := filepath.Join(dir, dirName)

		section := Section{
			Name:  dirName,
			Title: dirName,
			URL:   urlPrefix + "/" + dirName + "/",
			FrontMatter: make(map[string]any),
		}

		// Parse _index.md for section metadata
		indexPath := filepath.Join(dirPath, "_index.md")
		var data []byte
		relPath, _ := filepath.Rel(contentDir, indexPath)
		if raw, ok := overrides[relPath]; ok {
			data = []byte(raw)
		} else {
			data, _ = os.ReadFile(indexPath)
		}
		if len(data) > 0 {
			fm, body, err := ParseFrontMatter(string(data))
			if err == nil {
				if title, ok := fm["title"].(string); ok && title != "" {
					section.Title = title
				}
				if w, ok := fm["weight"].(int64); ok {
					section.Weight = w
				}
				// Render section body markdown
				linkTransformer.CurrentSource = strings.TrimPrefix(urlPrefix+"/"+dirName+"/_index.md", "/")
				section.Content = renderMarkdown(md, body)
				section.FrontMatter = fm
			}
		}

		// Read pages and detect subdirectories
		files, _ := os.ReadDir(dirPath)
		var hasSubDirs bool
		for _, f := range files {
			if f.IsDir() {
				hasSubDirs = true
				continue
			}
			fname := f.Name()
			if fname == "_index.md" || !strings.HasSuffix(fname, ".md") {
				continue
			}
			pageName := strings.TrimSuffix(fname, ".md")
			filePath := filepath.Join(dirPath, fname)

			pageRelPath, _ := filepath.Rel(contentDir, filePath)
			var pageData []byte
			raw, overridden := overrides[pageRelPath]
			if overridden {
				pageData = []byte(raw)
			} else {
				pageData, err = os.ReadFile(filePath)
				if err != nil {
					continue
				}
			}
			fm, body, err := ParseFrontMatter(string(pageData))
			if err != nil {
				continue
			}

			// Check draft
			isDraft := false
			if d, ok := fm["draft"].(bool); ok {
				isDraft = d
			}
			if isDraft && !overridden {
				continue
			}

			page := Page{
				Name:  pageName,
				Title: pageName,
				URL:   section.URL + pageName + "/",
				Draft: isDraft,
				FrontMatter: fm,
			}
			if title, ok := fm["title"].(string); ok && title != "" {
				page.Title = title
			}
			if w, ok := fm["weight"].(int64); ok {
				page.Weight = w
			}
			linkTransformer.CurrentSource = strings.TrimPrefix(urlPrefix+"/"+dirName+"/"+fname, "/")
			page.Content = renderMarkdown(md, body)

			section.Pages = append(section.Pages, page)
		}

		byDate := SortsByDate(section.FrontMatter)
		slices.SortStableFunc(section.Pages, func(a, b Page) int {
			return ComparePages(byDate, PageDate(a.FrontMatter), PageDate(b.FrontMatter), a.Weight, b.Weight)
		})

		// Set section back-reference on pages
		for i := range section.Pages {
			section.Pages[i].Section = &section
		}

		// Recursively load subsections
		if hasSubDirs {
			subs, err := loadSections(dirPath, section.URL[:len(section.URL)-1], md, linkTransformer, contentDir, overrides)
			if err != nil {
				return nil, err
			}
			section.Subsections = subs
		}

		sections = append(sections, section)
	}

	// Sort sections by weight
	sort.Slice(sections, func(i, j int) bool {
		return sections[i].Weight < sections[j].Weight
	})

	return sections, nil
}

// LoadHomePage reads the root content/_index.md and returns a Page with rendered HTML.
// Returns nil if the file doesn't exist.
func LoadHomePage(root string, config *SiteConfig, overrides map[string]string) *Page {
	var data []byte
	if raw, ok := overrides["_index.md"]; ok {
		data = []byte(raw)
	} else {
		var err error
		indexPath := filepath.Join(root, "content", "_index.md")
		data, err = os.ReadFile(indexPath)
		if err != nil {
			return nil
		}
	}
	fm, body, err := ParseFrontMatter(string(data))
	if err != nil {
		return nil
	}

	page := &Page{
		Name:  "_index",
		Title: "",
		URL:   "/",
		FrontMatter: fm,
	}
	if title, ok := fm["title"].(string); ok {
		page.Title = title
	}

	// Render markdown
	page.Content = RenderMarkdownString(body, config)

	return page
}

// collectKnownPaths scans content/ and builds a set of valid paths for link validation.
func collectKnownPaths(contentDir string) map[string]bool {
	paths := make(map[string]bool)
	collectPathsRecursive(contentDir, "", paths)
	return paths
}

func collectPathsRecursive(dir string, prefix string, paths map[string]bool) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if entry.IsDir() {
			dirName := entry.Name()
			path := dirName
			if prefix != "" {
				path = prefix + "/" + dirName
			}
			paths[path] = true
			collectPathsRecursive(filepath.Join(dir, dirName), path, paths)
		} else {
			fname := entry.Name()
			if fname == "_index.md" || !strings.HasSuffix(fname, ".md") {
				continue
			}
			pageName := strings.TrimSuffix(fname, ".md")
			path := pageName
			if prefix != "" {
				path = prefix + "/" + pageName
			}
			paths[path] = true
		}
	}
}

// CollectAllTags scans all sections and pages recursively,
// collecting unique tag values from front matter, sorted alphabetically.
func CollectAllTags(sections []Section) []string {
	tagSet := make(map[string]bool)
	collectTagsFromSections(sections, tagSet)
	tags := make([]string, 0, len(tagSet))
	for tag := range tagSet {
		tags = append(tags, tag)
	}
	sort.Strings(tags)
	return tags
}

func collectTagsFromSections(sections []Section, tagSet map[string]bool) {
	for _, section := range sections {
		for _, page := range section.Pages {
			if arr, ok := page.FrontMatter["tags"]; ok {
				if tags, ok := arr.([]interface{}); ok {
					for _, t := range tags {
						if s, ok := t.(string); ok {
							tagSet[s] = true
						}
					}
				}
			}
		}
		if len(section.Subsections) > 0 {
			collectTagsFromSections(section.Subsections, tagSet)
		}
	}
}

// contentEntry holds a pointer to a page/section's Content and its FrontMatter,
// used for resolving content_source references.
type contentEntry struct {
	content     *string
	frontMatter map[string]any
}

// resolveContentSources replaces Content of pages/sections that have a
// content_source front matter field with the Content of the referenced source.
// Paths use section/page format: "a-propos", "blog/article", "_index" (home).
// It returns warnings about the sources that cannot be followed.
func resolveContentSources(sections []Section, homePage *Page) []string {
	var warnings []string
	index := make(map[string]contentEntry)
	if homePage != nil {
		index["_index"] = contentEntry{&homePage.Content, homePage.FrontMatter}
	}
	buildContentIndex(sections, "", index)

	if homePage != nil {
		if src, ok := homePage.FrontMatter["content_source"].(string); ok {
			resolveOne(&homePage.Content, src, index, "_index", &warnings)
		}
	}
	resolveInSections(sections, "", index, &warnings)
	return warnings
}

func buildContentIndex(sections []Section, prefix string, index map[string]contentEntry) {
	for i := range sections {
		s := &sections[i]
		key := prefix + s.Name
		index[key] = contentEntry{&s.Content, s.FrontMatter}
		for j := range s.Pages {
			p := &s.Pages[j]
			index[key+"/"+p.Name] = contentEntry{&p.Content, p.FrontMatter}
		}
		buildContentIndex(s.Subsections, key+"/", index)
	}
}

// resolveOne follows the content_source chain with cycle detection.
func resolveOne(target *string, src string, index map[string]contentEntry, debugPath string, warnings *[]string) {
	visited := map[string]bool{debugPath: true}
	current := src
	for {
		if visited[current] {
			*warnings = append(*warnings, fmt.Sprintf("content_source cycle at %s", debugPath))
			return
		}
		visited[current] = true
		entry, found := index[current]
		if !found {
			*warnings = append(*warnings, fmt.Sprintf("content_source %q not found (from %s)", current, debugPath))
			return
		}
		// If the source itself has content_source, follow the chain
		if nextSrc, ok := entry.frontMatter["content_source"].(string); ok {
			current = nextSrc
			continue
		}
		*target = *entry.content
		return
	}
}

func resolveInSections(sections []Section, prefix string, index map[string]contentEntry, warnings *[]string) {
	for i := range sections {
		s := &sections[i]
		path := prefix + s.Name
		if src, ok := s.FrontMatter["content_source"].(string); ok {
			resolveOne(&s.Content, src, index, path, warnings)
		}
		for j := range s.Pages {
			p := &s.Pages[j]
			if src, ok := p.FrontMatter["content_source"].(string); ok {
				resolveOne(&p.Content, src, index, path+"/"+p.Name, warnings)
			}
		}
		resolveInSections(s.Subsections, path+"/", index, warnings)
	}
}

// renderMarkdown converts markdown text to HTML using the configured goldmark instance.
// A fresh FrenchIDs context is created per call so duplicate counters reset per page.
func renderMarkdown(md goldmark.Markdown, source string) string {
	ctx := parser.NewContext(parser.WithIDs(extensions.NewFrenchIDs()))
	var buf bytes.Buffer
	if err := md.Convert([]byte(source), &buf, parser.WithContext(ctx)); err != nil {
		return source // fallback to raw text
	}
	return buf.String()
}

// RenderMarkdownString converts markdown to HTML with the site's extensions configured.
func RenderMarkdownString(source string, config *SiteConfig) string {
	md, _ := newMarkdown(config, nil)

	ctx := parser.NewContext(parser.WithIDs(extensions.NewFrenchIDs()))
	var buf bytes.Buffer
	if err := md.Convert([]byte(source), &buf, parser.WithContext(ctx)); err != nil {
		return source
	}
	return buf.String()
}
