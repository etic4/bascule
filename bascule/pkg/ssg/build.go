package ssg

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"bascule/pkg/git"
	"bascule/pkg/media"
)

// Build executes the full static site generation pipeline.
func Build(root string) error {
	return BuildWithOptions(root, BuildOptions{})
}

// BuildOptions allows overriding build parameters.
type BuildOptions struct {
	OutputDir        string            // override output_dir (empty = use config default)
	ContentOverrides map[string]string // clé = chemin relatif à content/ (ex: "blog/article.md"), valeur = contenu brut (frontmatter + body)
	IncludeDrafts    bool              // inclure les pages draft dans le build
}

// BuildWithOptions executes the SSG pipeline with optional overrides.
func BuildWithOptions(root string, opts BuildOptions) error {
	if err := git.CheckNoConflict(root); err != nil {
		return err
	}

	// 1. Read config
	var configTime time.Time
	if info, err := os.Stat(filepath.Join(root, "site.toml")); err == nil {
		configTime = info.ModTime()
	}
	config, err := ReadSiteConfig(root)
	if err != nil {
		return fmt.Errorf("config : %w", err)
	}

	// Apply overrides
	outputDirName := config.Build.OutputDir
	if opts.OutputDir != "" {
		outputDirName = opts.OutputDir
	}
	baseURL := config.BaseURL

	// 2. Load content
	sections, err := LoadContent(root, config, opts)
	if err != nil {
		return fmt.Errorf("contenu : %w", err)
	}

	// 2b. Collect all tags from content
	tags := CollectAllTags(sections)

	// 3. Init templates
	tmplSet, err := NewTemplateSet(root, config)
	if err != nil {
		return fmt.Errorf("templates : %w", err)
	}
	tmplSet.SetTags(tags)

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

	// 5. Load home page (_index.md)
	homePage := LoadHomePage(root, config, opts)

	// 5b. Resolve content_source references
	resolveContentSources(sections, homePage)

	// 6. Render index
	indexHTML, err := tmplSet.RenderIndex(sections, homePage)
	if err != nil {
		return fmt.Errorf("rendu index : %w", err)
	}
	if err := writeFile(filepath.Join(outputDir, "index.html"), indexHTML); err != nil {
		return err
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

	// 10. Copy medias/ directory
	mediasDir := filepath.Join(root, "medias")
	mediasDest := filepath.Join(outputDir, "medias")
	if info, err := os.Stat(mediasDir); err == nil && info.IsDir() {
		if err := os.MkdirAll(mediasDest, 0755); err != nil {
			return fmt.Errorf("création medias/ output : %w", err)
		}
		// Variants first: an original with the same name as a variant wins.
		// Skipped for previews, which are rebuilt while typing.
		if outputDirName == config.Build.OutputDir {
			published := filepath.Join(output.final, "medias")
			if err := media.BuildVariants(root, mediasDest, published, configTime, config.MediaConfig()); err != nil {
				return fmt.Errorf("variantes d'images : %w", err)
			}
		}
		if err := copyDir(mediasDir, mediasDest); err != nil {
			return fmt.Errorf("copie medias/ : %w", err)
		}
	}

	// 11. Generate sitemap.xml and Atom feed (only for default output, not preview builds).
	if outputDirName == config.Build.OutputDir {
		if err := generateSitemap(outputDir, baseURL, sections); err != nil {
			return fmt.Errorf("sitemap : %w", err)
		}
		if config.Build.GenerateFeed {
			if err := generateFeed(outputDir, config, sections); err != nil {
				return fmt.Errorf("feed : %w", err)
			}
		}
	}

	if err := output.publish(); err != nil {
		return fmt.Errorf("mise en place output : %w", err)
	}

	fmt.Printf("Build terminé : %d sections, %d pages → %s/\n",
		len(sections), countPages(sections), outputDirName)

	return nil
}

// writeFile writes content to a file, creating parent directories as needed.
func writeFile(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("création dossier : %w", err)
	}
	content = collapseBlankLines(content)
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
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		if entry.IsDir() {
			if err := os.MkdirAll(dstPath, 0755); err != nil {
				return err
			}
			if err := copyDir(srcPath, dstPath); err != nil {
				return err
			}
		} else {
			if err := copyFile(srcPath, dstPath); err != nil {
				return err
			}
		}
	}
	return nil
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
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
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
func buildPaginatorPages(pages []map[string]any, paginateBy int, sectionURL string) []paginatorPage {
	if paginateBy <= 0 || len(pages) == 0 {
		return nil
	}

	totalItems := len(pages)
	totalPages := (totalItems + paginateBy - 1) / paginateBy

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
				if err := writeFile(filepath.Join(sectionDir, pp.OutputPath), html); err != nil {
					return err
				}
			}
		} else {
			sectionHTML, err := tmplSet.RenderSection(section, allSections)
			if err != nil {
				return fmt.Errorf("rendu section %q : %w", section.Name, err)
			}
			if err := writeFile(filepath.Join(sectionDir, "index.html"), sectionHTML); err != nil {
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
			if err := writeFile(filepath.Join(pageDir, "index.html"), pageHTML); err != nil {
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

func generateSitemap(outputDir, baseURL string, sections []Section) error {
	// Ensure base_url doesn't end with /
	baseURL = strings.TrimRight(baseURL, "/")

	now := time.Now().Format("2006-01-02")

	urls := urlSet{
		XMLNS: "http://www.sitemaps.org/schemas/sitemap/0.9",
	}

	// Home page
	urls.URLs = append(urls.URLs, siteURL{
		Loc:     baseURL + "/",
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
			Loc:     baseURL + section.URL,
			LastMod: now,
		})

		// Add pagination URLs if paginate_by is set
		if paginateBy := getPaginateBy(section.FrontMatter); paginateBy > 0 {
			totalPages := (len(section.Pages) + paginateBy - 1) / paginateBy
			for i := 2; i <= totalPages; i++ {
				urls.URLs = append(urls.URLs, siteURL{
					Loc:     baseURL + section.URL + fmt.Sprintf("page/%d/", i),
					LastMod: now,
				})
			}
		}

		for _, page := range section.Pages {
			urls.URLs = append(urls.URLs, siteURL{
				Loc:     baseURL + page.URL,
				LastMod: now,
			})
		}

		// Recurse into subsections
		if len(section.Subsections) > 0 {
			collectSitemapURLs(urls, baseURL, now, section.Subsections)
		}
	}
}
