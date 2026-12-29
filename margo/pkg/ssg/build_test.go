package ssg

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func createFullTestSite(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	// site.toml
	os.WriteFile(filepath.Join(dir, "site.toml"), []byte(`
title = "Site Test"
base_url = "https://test.fr"
description = "Test"
language = "fr"

[build]
output_dir = "public"

[[block_styles]]
name = "highlight"
label = "Mise en avant"
class = "bloc-highlight"
`), 0644)

	// content/
	blogDir := filepath.Join(dir, "content", "blog")
	os.MkdirAll(blogDir, 0755)
	os.WriteFile(filepath.Join(blogDir, "_index.md"), []byte("+++\ntitle = \"Blog\"\nweight = 1\n+++\n\nBienvenue.\n"), 0644)
	os.WriteFile(filepath.Join(blogDir, "article.md"), []byte("+++\ntitle = \"Article\"\nweight = 1\n+++\n\nContenu.\n"), 0644)
	os.WriteFile(filepath.Join(blogDir, "brouillon.md"), []byte("+++\ntitle = \"Brouillon\"\nweight = 2\ndraft = true\n+++\n\nDraft.\n"), 0644)

	aproposDir := filepath.Join(dir, "content", "a-propos")
	os.MkdirAll(aproposDir, 0755)
	os.WriteFile(filepath.Join(aproposDir, "_index.md"), []byte("+++\ntitle = \"À propos\"\nweight = 99\n+++\n\nÀ propos du site.\n"), 0644)

	// templates/
	tmplDir := filepath.Join(dir, "templates")
	os.MkdirAll(tmplDir, 0755)
	os.WriteFile(filepath.Join(tmplDir, "base.html"), []byte(`<!DOCTYPE html>
<html lang="{{ site.language }}">
<head><title>{% block title %}{{ site.title }}{% endblock %}</title>
<link rel="stylesheet" href="{{ "css/style.css" | static_url }}">
</head>
<body>{% block content %}{% endblock %}</body></html>`), 0644)

	os.WriteFile(filepath.Join(tmplDir, "index.html"), []byte(`{% extends "base.html" %}
{% block content %}<h1>{{ site.title }}</h1>
{% for s in nav.sections %}<a href="{{ s.url }}">{{ s.title }}</a> {% endfor %}{% endblock %}`), 0644)

	os.WriteFile(filepath.Join(tmplDir, "section.html"), []byte(`{% extends "base.html" %}
{% block title %}{{ section.title }} — {{ site.title }}{% endblock %}
{% block content %}<h1>{{ section.title }}</h1>{{ section.content | safe }}
{% for page in section.pages %}<a href="{{ page.url }}">{{ page.title }}</a> {% endfor %}{% endblock %}`), 0644)

	os.WriteFile(filepath.Join(tmplDir, "page.html"), []byte(`{% extends "base.html" %}
{% block title %}{{ page.title }} — {{ site.title }}{% endblock %}
{% block content %}<article><h1>{{ page.title }}</h1>{{ page.content | safe }}</article>{% endblock %}`), 0644)

	// css/
	cssDir := filepath.Join(dir, "css")
	os.MkdirAll(cssDir, 0755)
	os.WriteFile(filepath.Join(cssDir, "style.css"), []byte("body { font-family: sans-serif; }\n"), 0644)

	// static/
	staticDir := filepath.Join(dir, "static", "fonts")
	os.MkdirAll(staticDir, 0755)
	os.WriteFile(filepath.Join(staticDir, "test.woff2"), []byte("font data"), 0644)

	return dir
}

func TestBuild(t *testing.T) {
	dir := createFullTestSite(t)
	err := Build(dir)
	if err != nil {
		t.Fatalf("Build error: %v", err)
	}

	publicDir := filepath.Join(dir, "public")

	// Check index.html exists and contains site title
	indexHTML := readFileStr(t, filepath.Join(publicDir, "index.html"))
	if !strings.Contains(indexHTML, "Site Test") {
		t.Error("index.html should contain site title")
	}

	// Check nav links
	if !strings.Contains(indexHTML, "/blog/") {
		t.Error("index.html should contain blog nav link")
	}

	// Check section page
	blogIndex := readFileStr(t, filepath.Join(publicDir, "blog", "index.html"))
	if !strings.Contains(blogIndex, "Blog") {
		t.Error("blog/index.html should contain section title")
	}

	// Check page
	articleIndex := readFileStr(t, filepath.Join(publicDir, "blog", "article", "index.html"))
	if !strings.Contains(articleIndex, "Article") {
		t.Error("blog/article/index.html should contain page title")
	}

	// Draft should NOT exist
	if _, err := os.Stat(filepath.Join(publicDir, "blog", "brouillon", "index.html")); err == nil {
		t.Error("draft page should not be in public/")
	}

	// CSS should be copied
	if _, err := os.Stat(filepath.Join(publicDir, "css", "style.css")); err != nil {
		t.Error("css/style.css should be copied")
	}

	// Static files should be copied
	if _, err := os.Stat(filepath.Join(publicDir, "static", "fonts", "test.woff2")); err != nil {
		t.Error("static files should be copied")
	}

	// Sitemap should exist
	sitemap := readFileStr(t, filepath.Join(publicDir, "sitemap.xml"))
	if !strings.Contains(sitemap, "https://test.fr/blog/") {
		t.Error("sitemap should contain section URL")
	}
	if !strings.Contains(sitemap, "https://test.fr/blog/article/") {
		t.Error("sitemap should contain page URL")
	}
	// Draft should not be in sitemap
	if strings.Contains(sitemap, "brouillon") {
		t.Error("draft should not be in sitemap")
	}
}

func TestBuildRefusesGitConflictWithoutTouchingOutput(t *testing.T) {
	dir := createFullTestSite(t)
	runGit := func(args ...string) {
		t.Helper()
		fullArgs := append([]string{"-C", dir}, args...)
		if out, err := exec.Command("git", fullArgs...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	runGit("init", "-q")
	runGit("config", "user.email", "test@test")
	runGit("config", "user.name", "test")
	runGit("add", "-A")
	runGit("commit", "-qm", "initial")

	articlePath := filepath.Join(dir, "content", "blog", "article.md")
	runGit("checkout", "-qb", "conflict")
	if err := os.WriteFile(articlePath, []byte("+++\ntitle = \"Article\"\nweight = 1\n+++\n\nVersion distante.\n"), 0644); err != nil {
		t.Fatalf("write branch article: %v", err)
	}
	runGit("commit", "-qam", "branch change")
	runGit("checkout", "-q", "-")
	if err := os.WriteFile(articlePath, []byte("+++\ntitle = \"Article\"\nweight = 1\n+++\n\nVersion locale.\n"), 0644); err != nil {
		t.Fatalf("write main article: %v", err)
	}
	runGit("commit", "-qam", "main change")
	if out, err := exec.Command("git", "-C", dir, "merge", "conflict").CombinedOutput(); err == nil {
		t.Fatalf("merge should conflict: %s", out)
	}

	publicIndex := filepath.Join(dir, "public", "index.html")
	if err := os.MkdirAll(filepath.Dir(publicIndex), 0755); err != nil {
		t.Fatalf("mkdir public: %v", err)
	}
	if err := os.WriteFile(publicIndex, []byte("existing publication"), 0644); err != nil {
		t.Fatalf("write existing publication: %v", err)
	}

	err := Build(dir)
	if err == nil || !strings.Contains(err.Error(), "Conflit local") {
		t.Fatalf("Build() during conflict = %v, want conflict error", err)
	}
	if content := readFileStr(t, publicIndex); content != "existing publication" {
		t.Fatalf("existing publication was modified: %q", content)
	}
	if content := readFileStr(t, articlePath); !strings.Contains(content, "<<<<<<<") {
		t.Fatal("conflict markers should remain available for manual resolution")
	}
}

func TestBuildPaginatorPages(t *testing.T) {
	// 5 items, paginate_by=2 → 3 pages
	var pages []map[string]any
	for i := 1; i <= 5; i++ {
		pages = append(pages, map[string]any{"title": fmt.Sprintf("Page %d", i)})
	}

	result := buildPaginatorPages(pages, 2, "/agenda/")

	if len(result) != 3 {
		t.Fatalf("expected 3 paginator pages, got %d", len(result))
	}

	// Page 1
	if result[0].OutputPath != "index.html" {
		t.Errorf("page 1 output: got %q, want %q", result[0].OutputPath, "index.html")
	}
	p1 := result[0].Paginator
	if p1["current_index"] != 1 {
		t.Errorf("page 1 current_index: got %v, want 1", p1["current_index"])
	}
	if p1["previous"] != "" {
		t.Errorf("page 1 previous: got %q, want empty", p1["previous"])
	}
	if p1["next"] != "/agenda/page/2/" {
		t.Errorf("page 1 next: got %q, want %q", p1["next"], "/agenda/page/2/")
	}
	if len(p1["pages"].([]map[string]any)) != 2 {
		t.Errorf("page 1 should have 2 items")
	}

	// Page 2
	if result[1].OutputPath != "page/2/index.html" {
		t.Errorf("page 2 output: got %q", result[1].OutputPath)
	}
	p2 := result[1].Paginator
	if p2["previous"] != "/agenda/" {
		t.Errorf("page 2 previous: got %q, want %q", p2["previous"], "/agenda/")
	}
	if p2["next"] != "/agenda/page/3/" {
		t.Errorf("page 2 next: got %q", p2["next"])
	}

	// Page 3
	p3 := result[2].Paginator
	if p3["previous"] != "/agenda/page/2/" {
		t.Errorf("page 3 previous: got %q", p3["previous"])
	}
	if p3["next"] != "" {
		t.Errorf("page 3 next: got %q, want empty", p3["next"])
	}
	if len(p3["pages"].([]map[string]any)) != 1 {
		t.Errorf("page 3 should have 1 item")
	}
	if p3["total_pages"] != 3 {
		t.Errorf("total_pages: got %v, want 3", p3["total_pages"])
	}
	if p3["total_items"] != 5 {
		t.Errorf("total_items: got %v, want 5", p3["total_items"])
	}
}

func TestBuildPaginatorPagesEmpty(t *testing.T) {
	result := buildPaginatorPages(nil, 2, "/agenda/")
	if result != nil {
		t.Errorf("expected nil for empty pages, got %v", result)
	}

	result = buildPaginatorPages([]map[string]any{{"title": "A"}}, 0, "/agenda/")
	if result != nil {
		t.Errorf("expected nil for paginate_by=0, got %v", result)
	}
}

func TestBuildPagination(t *testing.T) {
	dir := t.TempDir()

	// site.toml
	os.WriteFile(filepath.Join(dir, "site.toml"), []byte(`
title = "Site Test"
base_url = "https://test.fr"
description = "Test"
language = "fr"

[build]
output_dir = "public"
`), 0644)

	// content/ — agenda section with paginate_by=2 and 5 pages
	agendaDir := filepath.Join(dir, "content", "agenda")
	os.MkdirAll(agendaDir, 0755)
	os.WriteFile(filepath.Join(agendaDir, "_index.md"), []byte("+++\ntitle = \"Agenda\"\nweight = 1\npaginate_by = 2\n+++\n\nÉvénements.\n"), 0644)
	for i := 1; i <= 5; i++ {
		os.WriteFile(filepath.Join(agendaDir, fmt.Sprintf("event-%d.md", i)),
			[]byte(fmt.Sprintf("+++\ntitle = \"Event %d\"\nweight = %d\n+++\n\nContenu event %d.\n", i, i, i)), 0644)
	}

	// templates/
	tmplDir := filepath.Join(dir, "templates")
	os.MkdirAll(tmplDir, 0755)
	os.WriteFile(filepath.Join(tmplDir, "base.html"), []byte(`<!DOCTYPE html><html><body>{% block content %}{% endblock %}</body></html>`), 0644)
	os.WriteFile(filepath.Join(tmplDir, "index.html"), []byte(`{% extends "base.html" %}{% block content %}HOME{% endblock %}`), 0644)
	os.WriteFile(filepath.Join(tmplDir, "section.html"), []byte(`{% extends "base.html" %}
{% block content %}
{% if paginator %}
{% for p in paginator.pages %}<div>{{ p.title }}</div>{% endfor %}
<nav>PAGE {{ paginator.current_index }}/{{ paginator.total_pages }}{% if paginator.previous %} PREV={{ paginator.previous }}{% endif %}{% if paginator.next %} NEXT={{ paginator.next }}{% endif %}</nav>
{% else %}
{% for p in section.pages %}<div>{{ p.title }}</div>{% endfor %}
{% endif %}
{% endblock %}`), 0644)
	os.WriteFile(filepath.Join(tmplDir, "page.html"), []byte(`{% extends "base.html" %}{% block content %}{{ page.title }}{% endblock %}`), 0644)

	err := Build(dir)
	if err != nil {
		t.Fatalf("Build error: %v", err)
	}

	publicDir := filepath.Join(dir, "public")

	// Page 1: agenda/index.html
	page1 := readFileStr(t, filepath.Join(publicDir, "agenda", "index.html"))
	if !strings.Contains(page1, "Event 1") || !strings.Contains(page1, "Event 2") {
		t.Error("page 1 should contain Event 1 and Event 2")
	}
	if strings.Contains(page1, "Event 3") {
		t.Error("page 1 should NOT contain Event 3")
	}
	if !strings.Contains(page1, "PAGE 1/3") {
		t.Error("page 1 should show PAGE 1/3")
	}
	if !strings.Contains(page1, "NEXT=/agenda/page/2/") {
		t.Error("page 1 should have next link")
	}
	if strings.Contains(page1, "PREV=") {
		t.Error("page 1 should NOT have prev link")
	}

	// Page 2: agenda/page/2/index.html
	page2 := readFileStr(t, filepath.Join(publicDir, "agenda", "page", "2", "index.html"))
	if !strings.Contains(page2, "Event 3") || !strings.Contains(page2, "Event 4") {
		t.Error("page 2 should contain Event 3 and Event 4")
	}
	if !strings.Contains(page2, "PREV=/agenda/") {
		t.Error("page 2 should have prev=/agenda/")
	}
	if !strings.Contains(page2, "NEXT=/agenda/page/3/") {
		t.Error("page 2 should have next link")
	}

	// Page 3: agenda/page/3/index.html
	page3 := readFileStr(t, filepath.Join(publicDir, "agenda", "page", "3", "index.html"))
	if !strings.Contains(page3, "Event 5") {
		t.Error("page 3 should contain Event 5")
	}
	if strings.Contains(page3, "NEXT=") {
		t.Error("page 3 should NOT have next link")
	}

	// Individual pages still rendered
	if _, err := os.Stat(filepath.Join(publicDir, "agenda", "event-1", "index.html")); err != nil {
		t.Error("individual page event-1 should exist")
	}

	// Sitemap should contain pagination URLs
	sitemap := readFileStr(t, filepath.Join(publicDir, "sitemap.xml"))
	if !strings.Contains(sitemap, "/agenda/page/2/") {
		t.Error("sitemap should contain /agenda/page/2/")
	}
	if !strings.Contains(sitemap, "/agenda/page/3/") {
		t.Error("sitemap should contain /agenda/page/3/")
	}
}

func TestBuildSiteTags(t *testing.T) {
	dir := t.TempDir()

	os.WriteFile(filepath.Join(dir, "site.toml"), []byte(`
title = "Site Tags"
base_url = "https://test.fr"
[build]
output_dir = "public"
`), 0644)

	blogDir := filepath.Join(dir, "content", "blog")
	os.MkdirAll(blogDir, 0755)
	os.WriteFile(filepath.Join(blogDir, "_index.md"), []byte("+++\ntitle = \"Blog\"\nweight = 1\n+++\n"), 0644)
	os.WriteFile(filepath.Join(blogDir, "a.md"), []byte("+++\ntitle = \"A\"\nweight = 1\ntags = [\"go\", \"tutoriel\"]\n+++\nContenu A.\n"), 0644)
	os.WriteFile(filepath.Join(blogDir, "b.md"), []byte("+++\ntitle = \"B\"\nweight = 2\ntags = [\"go\", \"devops\"]\n+++\nContenu B.\n"), 0644)

	tmplDir := filepath.Join(dir, "templates")
	os.MkdirAll(tmplDir, 0755)
	os.WriteFile(filepath.Join(tmplDir, "base.html"), []byte(`<!DOCTYPE html><html><body>{% block content %}{% endblock %}</body></html>`), 0644)
	os.WriteFile(filepath.Join(tmplDir, "index.html"), []byte(`{% extends "base.html" %}{% block content %}TAGS:{% for tag in site.tags %}[{{ tag }}]{% endfor %}{% endblock %}`), 0644)
	os.WriteFile(filepath.Join(tmplDir, "section.html"), []byte(`{% extends "base.html" %}{% block content %}{{ section.title }}{% endblock %}`), 0644)
	os.WriteFile(filepath.Join(tmplDir, "page.html"), []byte(`{% extends "base.html" %}{% block content %}PAGE_TAGS:{% for tag in page.tags %}[{{ tag }}]{% endfor %}{% endblock %}`), 0644)

	err := Build(dir)
	if err != nil {
		t.Fatalf("Build error: %v", err)
	}

	publicDir := filepath.Join(dir, "public")

	// Check site.tags in index
	indexHTML := readFileStr(t, filepath.Join(publicDir, "index.html"))
	if !strings.Contains(indexHTML, "[devops]") || !strings.Contains(indexHTML, "[go]") || !strings.Contains(indexHTML, "[tutoriel]") {
		t.Errorf("index.html should contain all site tags: %s", indexHTML)
	}

	// Check page.tags
	pageA := readFileStr(t, filepath.Join(publicDir, "blog", "a", "index.html"))
	if !strings.Contains(pageA, "[go]") || !strings.Contains(pageA, "[tutoriel]") {
		t.Errorf("page A should have its tags: %s", pageA)
	}
	if strings.Contains(pageA, "[devops]") {
		t.Error("page A should NOT have devops tag")
	}
}

func TestBuildConcurrentDifferentOutputDirs(t *testing.T) {
	// Build two sites concurrently to different output dirs.
	// Both must succeed without interference.
	dir1 := createFullTestSite(t)
	dir2 := createFullTestSite(t)

	var wg sync.WaitGroup
	var err1, err2 error

	wg.Add(2)
	go func() {
		defer wg.Done()
		err1 = BuildWithOptions(dir1, BuildOptions{
			OutputDir: "out1",
		})
	}()
	go func() {
		defer wg.Done()
		err2 = BuildWithOptions(dir2, BuildOptions{
			OutputDir: "out2",
		})
	}()
	wg.Wait()

	if err1 != nil {
		t.Fatalf("build1: %v", err1)
	}
	if err2 != nil {
		t.Fatalf("build2: %v", err2)
	}

	// Both builds should produce valid HTML with root-relative URLs
	index1 := readFileStr(t, filepath.Join(dir1, "out1", "index.html"))
	if !strings.Contains(index1, "/css/style.css") {
		t.Errorf("build1 should have /css/style.css, got:\n%s", index1)
	}

	index2 := readFileStr(t, filepath.Join(dir2, "out2", "index.html"))
	if !strings.Contains(index2, "/css/style.css") {
		t.Errorf("build2 should have /css/style.css, got:\n%s", index2)
	}
}

func TestCollapseBlankLines(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		expect string
	}{
		{
			name:   "single blank line preserved",
			input:  "line1\n\nline2\n",
			expect: "line1\n\nline2\n",
		},
		{
			name:   "multiple blank lines collapsed to one",
			input:  "line1\n\n\n\nline2\n",
			expect: "line1\n\nline2\n",
		},
		{
			name:   "pre block blank lines preserved",
			input:  "<pre><code>line1\n\n\nline3\n</code></pre>\n",
			expect: "<pre><code>line1\n\n\nline3\n</code></pre>\n",
		},
		{
			name:   "mixed pre and non-pre",
			input:  "before\n\n\n\n<pre><code>a\n\n\nb\n</code></pre>\n\n\n\nafter\n",
			expect: "before\n\n<pre><code>a\n\n\nb\n</code></pre>\n\nafter\n",
		},
		{
			name:   "no blank lines",
			input:  "line1\nline2\nline3\n",
			expect: "line1\nline2\nline3\n",
		},
		{
			name:   "only whitespace lines collapsed",
			input:  "line1\n   \n  \n\nline2\n",
			expect: "line1\n\nline2\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := collapseBlankLines(tt.input)
			if got != tt.expect {
				t.Errorf("collapseBlankLines(%q)\n  got:  %q\n  want: %q", tt.input, got, tt.expect)
			}
		})
	}
}

func readFileStr(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}
