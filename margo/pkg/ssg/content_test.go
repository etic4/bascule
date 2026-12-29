package ssg

import (
	"os"
	"path/filepath"
	"testing"
)

func createTestSite(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	// site.toml
	os.WriteFile(filepath.Join(dir, "site.toml"), []byte(`
title = "Test Site"
base_url = "https://test.fr"

[[block_styles]]
name = "highlight"
label = "Mise en avant"
class = "bloc-highlight"
`), 0644)

	// content/blog/
	blogDir := filepath.Join(dir, "content", "blog")
	os.MkdirAll(blogDir, 0755)

	os.WriteFile(filepath.Join(blogDir, "_index.md"), []byte(`+++
title = "Blog"
weight = 1
+++

Bienvenue sur le blog.
`), 0644)

	os.WriteFile(filepath.Join(blogDir, "article-un.md"), []byte(`+++
title = "Premier Article"
weight = 2
+++

Contenu du premier article.
`), 0644)

	os.WriteFile(filepath.Join(blogDir, "article-deux.md"), []byte(`+++
title = "Deuxième Article"
weight = 1
+++

Contenu du deuxième article.
`), 0644)

	os.WriteFile(filepath.Join(blogDir, "brouillon.md"), []byte(`+++
title = "Brouillon"
weight = 3
draft = true
+++

Ce brouillon ne doit pas apparaître.
`), 0644)

	// content/a-propos/
	aproposDir := filepath.Join(dir, "content", "a-propos")
	os.MkdirAll(aproposDir, 0755)

	os.WriteFile(filepath.Join(aproposDir, "_index.md"), []byte(`+++
title = "À propos"
weight = 99
+++

Page à propos.
`), 0644)

	return dir
}

func TestLoadContent(t *testing.T) {
	dir := createTestSite(t)
	config, err := ReadSiteConfig(dir)
	if err != nil {
		t.Fatalf("ReadSiteConfig: %v", err)
	}

	sections, err := LoadContent(dir, config, BuildOptions{})
	if err != nil {
		t.Fatalf("LoadContent: %v", err)
	}

	if len(sections) != 2 {
		t.Fatalf("expected 2 sections, got %d", len(sections))
	}

	// Sections should be sorted by weight
	if sections[0].Name != "blog" {
		t.Errorf("first section = %q, want 'blog'", sections[0].Name)
	}
	if sections[1].Name != "a-propos" {
		t.Errorf("second section = %q, want 'a-propos'", sections[1].Name)
	}
}

func TestLoadContentSectionDetails(t *testing.T) {
	dir := createTestSite(t)
	config, _ := ReadSiteConfig(dir)
	sections, _ := LoadContent(dir, config, BuildOptions{})

	blog := sections[0]
	if blog.Title != "Blog" {
		t.Errorf("blog title = %q", blog.Title)
	}
	if blog.URL != "/blog/" {
		t.Errorf("blog URL = %q", blog.URL)
	}
	if blog.Weight != 1 {
		t.Errorf("blog weight = %d", blog.Weight)
	}
}

func TestLoadContentPages(t *testing.T) {
	dir := createTestSite(t)
	config, _ := ReadSiteConfig(dir)
	sections, _ := LoadContent(dir, config, BuildOptions{})

	blog := sections[0]
	// Draft should be excluded
	if len(blog.Pages) != 2 {
		t.Fatalf("expected 2 pages (draft excluded), got %d", len(blog.Pages))
	}

	// Pages should be sorted by weight
	if blog.Pages[0].Title != "Deuxième Article" {
		t.Errorf("first page = %q, want 'Deuxième Article'", blog.Pages[0].Title)
	}
	if blog.Pages[1].Title != "Premier Article" {
		t.Errorf("second page = %q, want 'Premier Article'", blog.Pages[1].Title)
	}
}

func TestLoadContentPageURLs(t *testing.T) {
	dir := createTestSite(t)
	config, _ := ReadSiteConfig(dir)
	sections, _ := LoadContent(dir, config, BuildOptions{})

	blog := sections[0]
	found := false
	for _, p := range blog.Pages {
		if p.Name == "article-un" {
			found = true
			if p.URL != "/blog/article-un/" {
				t.Errorf("URL = %q, want '/blog/article-un/'", p.URL)
			}
		}
	}
	if !found {
		t.Error("article-un not found in pages")
	}
}

func TestLoadContentMarkdownRendered(t *testing.T) {
	dir := createTestSite(t)
	config, _ := ReadSiteConfig(dir)
	sections, _ := LoadContent(dir, config, BuildOptions{})

	blog := sections[0]
	// Section body should be rendered to HTML
	if blog.Content == "" {
		t.Error("section content should not be empty")
	}

	// Page content should be rendered
	for _, p := range blog.Pages {
		if p.Content == "" {
			t.Errorf("page %q content should not be empty", p.Name)
		}
	}
}

func TestLoadContentFencedDiv(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "site.toml"), []byte(`
title = "Test"
[[block_styles]]
name = "highlight"
label = "Test"
class = "bloc-highlight"
`), 0644)

	secDir := filepath.Join(dir, "content", "test")
	os.MkdirAll(secDir, 0755)
	os.WriteFile(filepath.Join(secDir, "_index.md"), []byte("+++\ntitle = \"Test\"\nweight = 1\n+++\n"), 0644)
	os.WriteFile(filepath.Join(secDir, "page.md"), []byte(`+++
title = "Page"
weight = 1
+++

::: highlight
Contenu stylé.
:::
`), 0644)

	config, _ := ReadSiteConfig(dir)
	sections, _ := LoadContent(dir, config, BuildOptions{})

	if len(sections) == 0 || len(sections[0].Pages) == 0 {
		t.Fatal("expected content")
	}
	page := sections[0].Pages[0]
	if !contains(page.Content, `class="bloc-highlight"`) {
		t.Errorf("expected bloc-highlight class in content: %s", page.Content)
	}
}

func TestLoadHomePage(t *testing.T) {
	dir := createTestSite(t)

	// Create root _index.md
	os.WriteFile(filepath.Join(dir, "content", "_index.md"), []byte(`+++
title = "Accueil"
weight = 0
+++

Bienvenue sur le site.
`), 0644)

	config, _ := ReadSiteConfig(dir)
	home := LoadHomePage(dir, config, BuildOptions{})
	if home == nil {
		t.Fatal("expected home page, got nil")
	}
	if home.Title != "Accueil" {
		t.Errorf("home title = %q, want 'Accueil'", home.Title)
	}
	if home.URL != "/" {
		t.Errorf("home URL = %q, want '/'", home.URL)
	}
	if home.Content == "" {
		t.Error("home content should not be empty")
	}
	if !containsStr(home.Content, "Bienvenue sur le site") {
		t.Errorf("home content should contain 'Bienvenue sur le site': %s", home.Content)
	}
}

func TestLoadContentSubsections(t *testing.T) {
	dir := createTestSite(t)
	config, _ := ReadSiteConfig(dir)

	// Create a subsection blog/tutoriels/
	subDir := filepath.Join(dir, "content", "blog", "tutoriels")
	os.MkdirAll(subDir, 0755)
	os.WriteFile(filepath.Join(subDir, "_index.md"), []byte(`+++
title = "Tutoriels"
weight = 1
+++

Liste des tutoriels.
`), 0644)
	os.WriteFile(filepath.Join(subDir, "tuto-1.md"), []byte(`+++
title = "Premier Tuto"
weight = 1
+++

Contenu du tuto.
`), 0644)

	sections, err := LoadContent(dir, config, BuildOptions{})
	if err != nil {
		t.Fatalf("LoadContent: %v", err)
	}

	blog := sections[0]
	if len(blog.Subsections) != 1 {
		t.Fatalf("expected 1 subsection, got %d", len(blog.Subsections))
	}

	sub := blog.Subsections[0]
	if sub.Name != "tutoriels" {
		t.Errorf("subsection name = %q, want 'tutoriels'", sub.Name)
	}
	if sub.Title != "Tutoriels" {
		t.Errorf("subsection title = %q, want 'Tutoriels'", sub.Title)
	}
	if sub.URL != "/blog/tutoriels/" {
		t.Errorf("subsection URL = %q, want '/blog/tutoriels/'", sub.URL)
	}
	if len(sub.Pages) != 1 {
		t.Fatalf("expected 1 page in subsection, got %d", len(sub.Pages))
	}
	if sub.Pages[0].Title != "Premier Tuto" {
		t.Errorf("subsection page title = %q", sub.Pages[0].Title)
	}
	if sub.Pages[0].URL != "/blog/tutoriels/tuto-1/" {
		t.Errorf("subsection page URL = %q", sub.Pages[0].URL)
	}
}

func TestRenderMarkdownStringInternalLinks(t *testing.T) {
	config := &SiteConfig{
		Title: "Test",
	}

	source := `Voir la [page référence](@/blog/article-un).`
	result := RenderMarkdownString(source, config)

	if containsStr(result, "@/") {
		t.Errorf("internal link @/ was not resolved: %s", result)
	}
	if !containsStr(result, `/blog/article-un/`) {
		t.Errorf("expected resolved link /blog/article-un/ in: %s", result)
	}
}

func TestCollectAllTags(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "site.toml"), []byte(`title = "Test"`), 0644)

	blogDir := filepath.Join(dir, "content", "blog")
	os.MkdirAll(blogDir, 0755)
	os.WriteFile(filepath.Join(blogDir, "_index.md"), []byte("+++\ntitle = \"Blog\"\nweight = 1\n+++\n"), 0644)
	os.WriteFile(filepath.Join(blogDir, "a.md"), []byte("+++\ntitle = \"A\"\nweight = 1\ntags = [\"go\", \"tutoriel\"]\n+++\nContenu.\n"), 0644)
	os.WriteFile(filepath.Join(blogDir, "b.md"), []byte("+++\ntitle = \"B\"\nweight = 2\ntags = [\"go\", \"devops\"]\n+++\nContenu.\n"), 0644)

	config, _ := ReadSiteConfig(dir)
	sections, err := LoadContent(dir, config, BuildOptions{})
	if err != nil {
		t.Fatalf("LoadContent: %v", err)
	}

	tags := CollectAllTags(sections)
	if len(tags) != 3 {
		t.Fatalf("expected 3 tags, got %d: %v", len(tags), tags)
	}
	// Should be sorted
	if tags[0] != "devops" || tags[1] != "go" || tags[2] != "tutoriel" {
		t.Errorf("unexpected tags: %v", tags)
	}
}

func TestCollectAllTagsEmpty(t *testing.T) {
	tags := CollectAllTags(nil)
	if len(tags) != 0 {
		t.Errorf("expected 0 tags for nil sections, got %d", len(tags))
	}
}

func TestLoadHomePageMissing(t *testing.T) {
	dir := createTestSite(t)
	// No _index.md at root
	config, _ := ReadSiteConfig(dir)
	home := LoadHomePage(dir, config, BuildOptions{})
	if home != nil {
		t.Errorf("expected nil for missing home page, got %+v", home)
	}
}

func TestLoadContentOverride(t *testing.T) {
	dir := createTestSite(t)
	config, _ := ReadSiteConfig(dir)

	opts := BuildOptions{
		ContentOverrides: map[string]string{
			"blog/article-un.md": "+++\ntitle = \"Override\"\nweight = 2\n+++\n\nContenu overridé.\n",
		},
	}
	sections, err := LoadContent(dir, config, opts)
	if err != nil {
		t.Fatalf("LoadContent: %v", err)
	}

	blog := sections[0]
	var found bool
	for _, p := range blog.Pages {
		if p.Name == "article-un" {
			found = true
			if p.Title != "Override" {
				t.Errorf("page title = %q, want 'Override'", p.Title)
			}
			if !containsStr(p.Content, "Contenu overridé") {
				t.Errorf("page content should contain override: %s", p.Content)
			}
		}
	}
	if !found {
		t.Error("article-un not found in pages")
	}
}

func TestLoadContentIncludeDrafts(t *testing.T) {
	dir := createTestSite(t)
	config, _ := ReadSiteConfig(dir)

	// Without IncludeDrafts — draft excluded
	sections, _ := LoadContent(dir, config, BuildOptions{})
	blog := sections[0]
	for _, p := range blog.Pages {
		if p.Name == "brouillon" {
			t.Error("draft should be excluded by default")
		}
	}

	// With IncludeDrafts — draft included
	sections2, _ := LoadContent(dir, config, BuildOptions{IncludeDrafts: true})
	blog2 := sections2[0]
	var found bool
	for _, p := range blog2.Pages {
		if p.Name == "brouillon" {
			found = true
			if !p.Draft {
				t.Error("page.Draft should be true")
			}
		}
	}
	if !found {
		t.Error("draft page should be included with IncludeDrafts: true")
	}
}

func TestLoadHomePageOverride(t *testing.T) {
	dir := createTestSite(t)
	os.WriteFile(filepath.Join(dir, "content", "_index.md"), []byte("+++\ntitle = \"Original\"\n+++\n\nOriginal.\n"), 0644)
	config, _ := ReadSiteConfig(dir)

	home := LoadHomePage(dir, config, BuildOptions{
		ContentOverrides: map[string]string{
			"_index.md": "+++\ntitle = \"Home Override\"\n+++\n\nOverridé.\n",
		},
	})
	if home == nil {
		t.Fatal("expected home page")
	}
	if home.Title != "Home Override" {
		t.Errorf("home title = %q, want 'Home Override'", home.Title)
	}
}

func TestLoadContentSectionOverride(t *testing.T) {
	dir := createTestSite(t)
	config, _ := ReadSiteConfig(dir)

	opts := BuildOptions{
		ContentOverrides: map[string]string{
			"blog/_index.md": "+++\ntitle = \"Blog Modifié\"\nweight = 1\n+++\n\nNouveau contenu section.\n",
		},
	}
	sections, err := LoadContent(dir, config, opts)
	if err != nil {
		t.Fatalf("LoadContent: %v", err)
	}

	blog := sections[0]
	if blog.Title != "Blog Modifié" {
		t.Errorf("section title = %q, want 'Blog Modifié'", blog.Title)
	}
	if !containsStr(blog.Content, "Nouveau contenu section") {
		t.Errorf("section content should contain override: %s", blog.Content)
	}
}

func TestResolveContentSourceValid(t *testing.T) {
	sections := []Section{
		{
			Name:        "a-propos",
			Content:     "<p>Contenu à propos.</p>",
			FrontMatter: map[string]any{"title": "À propos"},
		},
		{
			Name:        "accueil",
			Content:     "",
			FrontMatter: map[string]any{"title": "Accueil", "content_source": "a-propos"},
		},
	}
	resolveContentSources(sections, nil)

	if sections[1].Content != "<p>Contenu à propos.</p>" {
		t.Errorf("expected content copied, got %q", sections[1].Content)
	}
}

func TestResolveContentSourcePage(t *testing.T) {
	sections := []Section{
		{
			Name:        "blog",
			Content:     "",
			FrontMatter: map[string]any{"title": "Blog"},
			Pages: []Page{
				{Name: "article", Content: "<p>Article.</p>", FrontMatter: map[string]any{"title": "Article"}},
			},
		},
		{
			Name:        "accueil",
			Content:     "",
			FrontMatter: map[string]any{"title": "Accueil", "content_source": "blog/article"},
		},
	}
	resolveContentSources(sections, nil)

	if sections[1].Content != "<p>Article.</p>" {
		t.Errorf("expected page content copied, got %q", sections[1].Content)
	}
}

func TestResolveContentSourceNotFound(t *testing.T) {
	sections := []Section{
		{
			Name:        "accueil",
			Content:     "",
			FrontMatter: map[string]any{"content_source": "inexistant"},
		},
	}
	resolveContentSources(sections, nil)

	if sections[0].Content != "" {
		t.Errorf("expected empty content for missing source, got %q", sections[0].Content)
	}
}

func TestResolveContentSourceCycle(t *testing.T) {
	sections := []Section{
		{
			Name:        "a",
			Content:     "original-a",
			FrontMatter: map[string]any{"content_source": "b"},
		},
		{
			Name:        "b",
			Content:     "original-b",
			FrontMatter: map[string]any{"content_source": "a"},
		},
	}
	resolveContentSources(sections, nil)

	// Both should remain unchanged (cycle detected)
	if sections[0].Content != "original-a" {
		t.Errorf("expected content unchanged on cycle, got %q", sections[0].Content)
	}
}

func TestResolveContentSourceChain(t *testing.T) {
	sections := []Section{
		{
			Name:        "a",
			Content:     "",
			FrontMatter: map[string]any{"content_source": "b"},
		},
		{
			Name:        "b",
			Content:     "",
			FrontMatter: map[string]any{"content_source": "c"},
		},
		{
			Name:        "c",
			Content:     "<p>Final.</p>",
			FrontMatter: map[string]any{"title": "C"},
		},
	}
	resolveContentSources(sections, nil)

	if sections[0].Content != "<p>Final.</p>" {
		t.Errorf("expected chain resolved to C content, got %q", sections[0].Content)
	}
}

func TestResolveContentSourceHomePage(t *testing.T) {
	sections := []Section{
		{
			Name:        "a-propos",
			Content:     "<p>À propos.</p>",
			FrontMatter: map[string]any{"title": "À propos"},
		},
	}
	homePage := &Page{
		Name:        "_index",
		Content:     "",
		FrontMatter: map[string]any{"content_source": "a-propos"},
	}
	resolveContentSources(sections, homePage)

	if homePage.Content != "<p>À propos.</p>" {
		t.Errorf("expected home content resolved, got %q", homePage.Content)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsStr(s, substr))
}

func containsStr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
