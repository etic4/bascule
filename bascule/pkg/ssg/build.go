package ssg

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"bascule/pkg/media"
)

// Build executes the full static site generation pipeline. What it ignores, such
// as a page that cannot be read, is reported by the validate package.
func Build(root string) error {
	// 1-3. Load config, content and templates
	var configTime time.Time
	if info, err := os.Stat(filepath.Join(root, "site.toml")); err == nil {
		configTime = info.ModTime()
	}
	site, err := loadSite(root, nil)
	if err != nil {
		return err
	}
	config, sections, tmplSet := site.config, site.sections, site.templates
	outputDirName := config.Build.OutputDir

	// 4. Prepare output directory
	// Everything is rendered in a temporary directory, which replaces the
	// published one only once the build has fully succeeded.
	buildMu.Lock()
	defer buildMu.Unlock()
	output, err := newStagedOutput(root, outputDirName)
	if err != nil {
		return fmt.Errorf("préparation output : %w", err)
	}
	defer output.cleanup()
	outputDir := output.tmp

	// 5-6. Render index
	indexHTML, err := tmplSet.RenderIndex(sections, site.homePage)
	if err != nil {
		return fmt.Errorf("rendu index : %w", err)
	}
	if err := tmplSet.writePage(filepath.Join(outputDir, "index.html"), indexHTML); err != nil {
		return err
	}

	if hasNotFoundPage(root) {
		notFoundHTML, err := tmplSet.RenderNotFound(sections)
		if err != nil {
			return fmt.Errorf("rendu 404 : %w", err)
		}
		if err := tmplSet.writePage(filepath.Join(outputDir, "404.html"), notFoundHTML); err != nil {
			return err
		}
	}

	// 7. Render sections and pages (recursive)
	if err := renderSections(outputDir, sections, sections, tmplSet); err != nil {
		return err
	}

	// 8. Copy static files
	staticDir := filepath.Join(root, "static")
	if info, err := os.Stat(staticDir); err == nil && info.IsDir() {
		staticDest := filepath.Join(outputDir, "static")
		if err := os.MkdirAll(staticDest, 0755); err != nil {
			return fmt.Errorf("création static/ : %w", err)
		}
		if err := copyDir(staticDir, staticDest); err != nil {
			return fmt.Errorf("copie static/ : %w", err)
		}
	}

	// 9. Copy CSS files
	cssDir := filepath.Join(root, "css")
	cssDest := filepath.Join(outputDir, "css")
	if info, err := os.Stat(cssDir); err == nil && info.IsDir() {
		if err := os.MkdirAll(cssDest, 0755); err != nil {
			return fmt.Errorf("création css/ : %w", err)
		}
		if err := copyDir(cssDir, cssDest); err != nil {
			return fmt.Errorf("copie css/ : %w", err)
		}
	}

	for _, dir := range []string{"static", "css"} {
		if err := addSubpathToStylesheets(filepath.Join(outputDir, dir), config.Subpath()); err != nil {
			return fmt.Errorf("adresses dans %s/ : %w", dir, err)
		}
	}

	// 10. Copy medias/ directory
	mediasDir := filepath.Join(root, "medias")
	mediasDest := filepath.Join(outputDir, "medias")
	if info, err := os.Stat(mediasDir); err == nil && info.IsDir() {
		if err := os.MkdirAll(mediasDest, 0755); err != nil {
			return fmt.Errorf("création medias/ output : %w", err)
		}
		// Variants first: an original with the same name as a variant wins.
		published := filepath.Join(output.final, "medias")
		if err := media.BuildVariants(root, mediasDest, published, configTime, config.MediaConfig()); err != nil {
			return fmt.Errorf("variantes d'images : %w", err)
		}
		if err := copyDir(mediasDir, mediasDest); err != nil {
			return fmt.Errorf("copie medias/ : %w", err)
		}
	}

	// Files for the root of the site: robots.txt, .well-known/...
	rootFiles, _, err := RootFiles(root, config)
	if err != nil {
		return err
	}
	for _, name := range rootFiles {
		if err := copyEntry(filepath.Join(root, "racine", name), filepath.Join(outputDir, name)); err != nil {
			return fmt.Errorf("copie racine/%s : %w", name, err)
		}
	}

	// 11. Generate sitemap.xml and Atom feed.
	if err := generateSitemap(outputDir, config.BaseURL, sections); err != nil {
		return fmt.Errorf("sitemap : %w", err)
	}
	if config.Build.GenerateFeed {
		if err := generateFeed(outputDir, config, sections); err != nil {
			return fmt.Errorf("feed : %w", err)
		}
	}

	if err := output.publish(); err != nil {
		return fmt.Errorf("mise en place output : %w", err)
	}

	fmt.Printf("Build terminé : %s, %s → %s/\n",
		count(len(sections), "section"), count(countPages(sections), "page"), outputDirName)

	return nil
}

func count(n int, noun string) string {
	if n > 1 {
		noun += "s"
	}
	return fmt.Sprintf("%d %s", n, noun)
}

// loadedSite holds everything needed to render the pages of a site.
type loadedSite struct {
	config    *SiteConfig
	sections  []Section
	homePage  *Page // nil without content/_index.md
	templates *TemplateSet
}

// loadSite reads the config, the content and the templates of a site. Builds
// and previews both use it, so that a preview shows what would be published.
// See LoadContent for overrides.
func loadSite(root string, overrides map[string]string) (*loadedSite, error) {
	config, err := ReadSiteConfig(root)
	if err != nil {
		return nil, fmt.Errorf("config : %w", err)
	}
	sections, err := LoadContent(root, config, overrides)
	if err != nil {
		return nil, fmt.Errorf("contenu : %w", err)
	}
	templates, err := NewTemplateSet(root, config)
	if err != nil {
		return nil, fmt.Errorf("templates : %w", err)
	}
	templates.SetTags(CollectAllTags(sections))

	homePage := LoadHomePage(root, config, overrides)
	resolveContentSources(sections, homePage)

	return &loadedSite{config, sections, homePage, templates}, nil
}

// writePage writes a page to a file, creating parent directories as needed.
func (ts *TemplateSet) writePage(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("création dossier : %w", err)
	}
	content = addSubpath(collapseBlankLines(content), ts.config.Subpath())
	return os.WriteFile(path, []byte(content), 0644)
}

// collapseBlankLines collapses consecutive blank lines into a single one,
// while preserving blank lines inside <pre> blocks.
func collapseBlankLines(s string) string {
	lines := strings.Split(s, "\n")
	var result []string
	inPre := false
	prevBlank := false

	for _, line := range lines {
		if !inPre && strings.Contains(line, "<pre") {
			inPre = true
		}

		if inPre {
			result = append(result, line)
			if strings.Contains(line, "</pre>") {
				inPre = false
			}
			prevBlank = false
			continue
		}

		blank := strings.TrimSpace(line) == ""
		if blank {
			if !prevBlank {
				result = append(result, "")
			}
			prevBlank = true
		} else {
			result = append(result, line)
			prevBlank = false
		}
	}
	return strings.Join(result, "\n")
}

// copyDir copies all files from src to dst (non-recursive for files, recursive for dirs).
func copyDir(src, dst string) error {
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if err := copyEntry(filepath.Join(src, entry.Name()), filepath.Join(dst, entry.Name())); err != nil {
			return err
		}
	}
	return nil
}

// copyEntry copies a file, or a directory with all it contains.
func copyEntry(src, dst string) error {
	info, err := os.Lstat(src)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return copyFile(src, dst)
	}
	if err := os.MkdirAll(dst, 0755); err != nil {
		return err
	}
	return copyDir(src, dst)
}

// copyFile copies a single file.
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}

	_, err = io.Copy(out, in)
	return errors.Join(err, out.Close())
}

// getPaginateBy extracts the paginate_by value from front matter.
func getPaginateBy(fm map[string]any) int {
	v, ok := fm["paginate_by"]
	if !ok {
		return 0
	}
	switch n := v.(type) {
	case int64:
		return int(n)
	case int:
		return n
	}
	return 0
}

// paginatorPage represents one paginated output page.
type paginatorPage struct {
	OutputPath string
	Paginator  map[string]any
}

// buildPaginatorPages splits pages into chunks and builds paginator metadata.
// Without pages, the result is one empty chunk: the section still has an address.
func buildPaginatorPages(pages []map[string]any, paginateBy int, sectionURL string) []paginatorPage {
	if paginateBy <= 0 {
		return nil
	}

	totalItems := len(pages)
	totalPages := max(1, (totalItems+paginateBy-1)/paginateBy)

	var result []paginatorPage
	for i := 0; i < totalPages; i++ {
		start := i * paginateBy
		end := start + paginateBy
		if end > totalItems {
			end = totalItems
		}
		chunk := pages[start:end]

		// Output path
		outputPath := "index.html"
		if i > 0 {
			outputPath = fmt.Sprintf("page/%d/index.html", i+1)
		}

		// Previous URL
		var previous string
		if i == 1 {
			previous = sectionURL
		} else if i > 1 {
			previous = sectionURL + fmt.Sprintf("page/%d/", i)
		}

		// Next URL
		var next string
		if i < totalPages-1 {
			next = sectionURL + fmt.Sprintf("page/%d/", i+2)
		}

		result = append(result, paginatorPage{
			OutputPath: outputPath,
			Paginator: map[string]any{
				"pages":         chunk,
				"current_index": i + 1,
				"total_pages":   totalPages,
				"previous":      previous,
				"next":          next,
				"total_items":   totalItems,
			},
		})
	}
	return result
}

// renderSections recursively renders sections and their pages.
func renderSections(parentDir string, sections []Section, allSections []Section, tmplSet *TemplateSet) error {
	for _, section := range sections {
		sectionDir := filepath.Join(parentDir, section.Name)
		if err := os.MkdirAll(sectionDir, 0755); err != nil {
			return fmt.Errorf("création dossier section %q : %w", section.Name, err)
		}

		// Check for pagination
		paginateBy := getPaginateBy(section.FrontMatter)

		if paginateBy > 0 {
			// Build page contexts for pagination
			var pageCtxs []map[string]any
			for _, p := range section.Pages {
				ctx := pageToContext(p)
				pageCtxs = append(pageCtxs, ctx)
			}

			paginatorPages := buildPaginatorPages(pageCtxs, paginateBy, section.URL)
			for _, pp := range paginatorPages {
				html, err := tmplSet.RenderSectionPaginated(section, allSections, pp.Paginator)
				if err != nil {
					return fmt.Errorf("rendu section paginée %q : %w", section.Name, err)
				}
				if err := tmplSet.writePage(filepath.Join(sectionDir, pp.OutputPath), html); err != nil {
					return err
				}
			}
		} else {
			sectionHTML, err := tmplSet.RenderSection(section, allSections)
			if err != nil {
				return fmt.Errorf("rendu section %q : %w", section.Name, err)
			}
			if err := tmplSet.writePage(filepath.Join(sectionDir, "index.html"), sectionHTML); err != nil {
				return err
			}
		}

		// Render each page
		for _, page := range section.Pages {
			pageDir := filepath.Join(sectionDir, page.Name)
			if err := os.MkdirAll(pageDir, 0755); err != nil {
				return fmt.Errorf("création dossier page %q : %w", page.Name, err)
			}

			pageHTML, err := tmplSet.RenderPage(page, section, allSections)
			if err != nil {
				return fmt.Errorf("rendu page %q : %w", page.Name, err)
			}
			if err := tmplSet.writePage(filepath.Join(pageDir, "index.html"), pageHTML); err != nil {
				return err
			}
		}

		// Render subsections
		if len(section.Subsections) > 0 {
			if err := renderSections(sectionDir, section.Subsections, allSections, tmplSet); err != nil {
				return err
			}
		}
	}
	return nil
}

func countPages(sections []Section) int {
	count := 0
	for _, s := range sections {
		count += len(s.Pages)
		count += countPages(s.Subsections)
	}
	return count
}

// Sitemap types
type urlSet struct {
	XMLName xml.Name  `xml:"urlset"`
	XMLNS   string    `xml:"xmlns,attr"`
	URLs    []siteURL `xml:"url"`
}

type siteURL struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod,omitempty"`
}

// absoluteURL returns the full address of a page. Folder and file names may
// contain spaces and accents, which are encoded.
func absoluteURL(baseURL, path string) string {
	return strings.TrimRight(baseURL, "/") + (&url.URL{Path: path}).EscapedPath()
}

func generateSitemap(outputDir, baseURL string, sections []Section) error {
	now := time.Now().Format("2006-01-02")

	urls := urlSet{
		XMLNS: "http://www.sitemaps.org/schemas/sitemap/0.9",
	}

	// Home page
	urls.URLs = append(urls.URLs, siteURL{
		Loc:     absoluteURL(baseURL, "/"),
		LastMod: now,
	})

	// Sections and pages (recursive)
	collectSitemapURLs(&urls, baseURL, now, sections)

	data, err := xml.MarshalIndent(urls, "", "  ")
	if err != nil {
		return err
	}

	content := xml.Header + string(data) + "\n"
	return os.WriteFile(filepath.Join(outputDir, "sitemap.xml"), []byte(content), 0644)
}

// collectSitemapURLs recursively adds section, page, and pagination URLs.
func collectSitemapURLs(urls *urlSet, baseURL, now string, sections []Section) {
	for _, section := range sections {
		urls.URLs = append(urls.URLs, siteURL{
			Loc:     absoluteURL(baseURL, section.URL),
			LastMod: now,
		})

		// Add pagination URLs if paginate_by is set
		if paginateBy := getPaginateBy(section.FrontMatter); paginateBy > 0 {
			totalPages := (len(section.Pages) + paginateBy - 1) / paginateBy
			for i := 2; i <= totalPages; i++ {
				urls.URLs = append(urls.URLs, siteURL{
					Loc:     absoluteURL(baseURL, section.URL+fmt.Sprintf("page/%d/", i)),
					LastMod: now,
				})
			}
		}

		for _, page := range section.Pages {
			urls.URLs = append(urls.URLs, siteURL{
				Loc:     absoluteURL(baseURL, page.URL),
				LastMod: now,
			})
		}

		// Recurse into subsections
		if len(section.Subsections) > 0 {
			collectSitemapURLs(urls, baseURL, now, section.Subsections)
		}
	}
}
