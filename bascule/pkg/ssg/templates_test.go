package ssg

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/flosch/pongo2/v6"
)

func createTestSiteWithTemplates(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	// site.toml
	os.WriteFile(filepath.Join(dir, "site.toml"), []byte(`
title = "Test Site"
base_url = "https://test.fr"
description = "Un site de test"
language = "fr"
`), 0644)

	// templates/
	tmplDir := filepath.Join(dir, "templates")
	os.MkdirAll(filepath.Join(tmplDir, "partials"), 0755)

	os.WriteFile(filepath.Join(tmplDir, "base.html"), []byte(`<!DOCTYPE html>
<html lang="{{ site.language }}">
<head><title>{% block title %}{{ site.title }}{% endblock %}</title></head>
<body>{% block content %}{% endblock %}</body>
</html>`), 0644)

	os.WriteFile(filepath.Join(tmplDir, "index.html"), []byte(`{% extends "base.html" %}
{% block content %}<h1>{{ site.title }}</h1>
{% for s in nav.sections %}<a href="{{ s.url }}">{{ s.title }}</a>{% endfor %}
{% endblock %}`), 0644)

	os.WriteFile(filepath.Join(tmplDir, "section.html"), []byte(`{% extends "base.html" %}
{% block title %}{{ section.title }} — {{ site.title }}{% endblock %}
{% block content %}<h1>{{ section.title }}</h1>{{ section.content | safe }}
{% for page in section.pages %}<a href="{{ page.url }}">{{ page.title }}</a>{% endfor %}
{% endblock %}`), 0644)

	os.WriteFile(filepath.Join(tmplDir, "page.html"), []byte(`{% extends "base.html" %}
{% block title %}{{ page.title }} — {{ site.title }}{% endblock %}
{% block content %}<article><h1>{{ page.title }}</h1>{{ page.content | safe }}</article>{% endblock %}`), 0644)

	// Section-specific template
	os.WriteFile(filepath.Join(tmplDir, "blog.html"), []byte(`{% extends "base.html" %}
{% block content %}<div class="blog"><h1>{{ section.title }}</h1>
{% for page in section.pages %}<div class="post"><a href="{{ page.url }}">{{ page.title }}</a></div>{% endfor %}
</div>{% endblock %}`), 0644)

	return dir
}

func TestNewTemplateSet(t *testing.T) {
	dir := createTestSiteWithTemplates(t)
	config, _ := ReadSiteConfig(dir)
	ts, err := NewTemplateSet(dir, config)
	if err != nil {
		t.Fatalf("NewTemplateSet: %v", err)
	}
	if ts == nil {
		t.Fatal("TemplateSet should not be nil")
	}
}

func TestNewTemplateSetMultiple(t *testing.T) {
	dir := createTestSiteWithTemplates(t)
	config, _ := ReadSiteConfig(dir)

	// Creating multiple TemplateSets should not panic
	for i := 0; i < 3; i++ {
		ts, err := NewTemplateSet(dir, config)
		if err != nil {
			t.Fatalf("NewTemplateSet #%d: %v", i, err)
		}
		if ts == nil {
			t.Fatalf("TemplateSet #%d should not be nil", i)
		}
	}
}

func TestRenderIndex(t *testing.T) {
	dir := createTestSiteWithTemplates(t)
	config, _ := ReadSiteConfig(dir)
	ts, _ := NewTemplateSet(dir, config)

	sections := []Section{
		{Name: "blog", Title: "Blog", URL: "/blog/", Weight: 1},
		{Name: "a-propos", Title: "À propos", URL: "/a-propos/", Weight: 99},
	}

	html, err := ts.RenderIndex(sections, nil)
	if err != nil {
		t.Fatalf("RenderIndex: %v", err)
	}
	if !strings.Contains(html, "Test Site") {
		t.Error("index should contain site title")
	}
	if !strings.Contains(html, "/blog/") {
		t.Error("index should contain blog link")
	}
}

func TestRenderIndexWithHomePage(t *testing.T) {
	dir := createTestSiteWithTemplates(t)
	config, _ := ReadSiteConfig(dir)

	// Update index.html to use page.content
	os.WriteFile(filepath.Join(dir, "templates", "index.html"), []byte(`{% extends "base.html" %}
{% block content %}<h1>{{ site.title }}</h1>{% if page %}<div class="home-content">{{ page.content }}</div>{% endif %}{% endblock %}`), 0644)

	ts, _ := NewTemplateSet(dir, config)

	sections := []Section{
		{Name: "blog", Title: "Blog", URL: "/blog/", Weight: 1},
	}
	homePage := &Page{
		Name:    "_index",
		Title:   "Accueil",
		Content: "<p>Bienvenue</p>",
		URL:     "/",
		FrontMatter: map[string]any{"title": "Accueil"},
	}

	html, err := ts.RenderIndex(sections, homePage)
	if err != nil {
		t.Fatalf("RenderIndex with home: %v", err)
	}
	if !strings.Contains(html, "home-content") {
		t.Error("index should contain home-content div")
	}
	if !strings.Contains(html, "Bienvenue") {
		t.Error("index should contain home page content")
	}
}

func TestRenderSection(t *testing.T) {
	dir := createTestSiteWithTemplates(t)
	config, _ := ReadSiteConfig(dir)
	ts, _ := NewTemplateSet(dir, config)

	sections := []Section{
		{
			Name: "blog", Title: "Blog", URL: "/blog/", Weight: 1,
			Pages: []Page{
				{Name: "article", Title: "Mon Article", URL: "/blog/article/", Weight: 1},
			},
		},
	}

	// Blog has a specific template blog.html
	html, err := ts.RenderSection(sections[0], sections)
	if err != nil {
		t.Fatalf("RenderSection: %v", err)
	}
	if !strings.Contains(html, `class="blog"`) {
		t.Error("should use blog-specific template")
	}
	if !strings.Contains(html, "Mon Article") {
		t.Error("should list pages")
	}
}

func TestRenderSectionFallback(t *testing.T) {
	dir := createTestSiteWithTemplates(t)
	config, _ := ReadSiteConfig(dir)
	ts, _ := NewTemplateSet(dir, config)

	section := Section{
		Name: "a-propos", Title: "À propos", URL: "/a-propos/", Weight: 99,
		Content: "<p>Page à propos.</p>",
	}

	// a-propos.html doesn't exist, should fall back to section.html
	html, err := ts.RenderSection(section, []Section{section})
	if err != nil {
		t.Fatalf("RenderSection fallback: %v", err)
	}
	if !strings.Contains(html, "À propos") {
		t.Error("should contain section title")
	}
}

func TestRenderPage(t *testing.T) {
	dir := createTestSiteWithTemplates(t)
	config, _ := ReadSiteConfig(dir)
	ts, _ := NewTemplateSet(dir, config)

	section := Section{Name: "blog", Title: "Blog", URL: "/blog/"}
	page := Page{
		Name: "article", Title: "Mon Article", URL: "/blog/article/",
		Content: "<p>Contenu de l'article.</p>",
		Section: &section,
	}

	html, err := ts.RenderPage(page, section, []Section{section})
	if err != nil {
		t.Fatalf("RenderPage: %v", err)
	}
	if !strings.Contains(html, "Mon Article") {
		t.Error("should contain page title")
	}
	if !strings.Contains(html, "Contenu de l'article.") {
		t.Error("should contain page content")
	}
}

func TestFilterExcerpt(t *testing.T) {
	result, err := filterExcerpt(
		pongo2.AsValue("<p>Ceci est un <strong>texte</strong> avec des tags HTML.</p>"),
		pongo2.AsValue(20),
	)
	if err != nil {
		t.Fatalf("filterExcerpt error: %v", err)
	}
	s := result.String()
	if strings.Contains(s, "<") {
		t.Error("excerpt should not contain HTML tags")
	}
	if len([]rune(s)) > 25 { // 20 + ellipsis + some slack
		t.Errorf("excerpt too long: %q", s)
	}
}

func TestFilterReadingTime(t *testing.T) {
	// ~400 words → 2 min
	words := strings.Repeat("mot ", 400)
	result, err := filterReadingTime(pongo2.AsValue(words), pongo2.AsValue(0))
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if result.String() != "2 min" {
		t.Errorf("reading_time = %q, want '2 min'", result.String())
	}
}

func TestStripHTML(t *testing.T) {
	input := "<p>Hello <strong>world</strong>!</p>"
	result := stripHTML(input)
	if result != "Hello world!" {
		t.Errorf("stripHTML = %q, want 'Hello world!'", result)
	}
}

func TestThumbURLMatchesGeneratedFile(t *testing.T) {
	for name, want := range map[string]string{
		"photo.jpg": "/medias/photo-thumb.jpg",
		"photo.JPG": "/medias/photo-thumb.jpg",
	} {
		got, err := filterThumbURL(pongo2.AsValue(name), nil)
		if err != nil {
			t.Fatal(err)
		}
		if got.String() != want {
			t.Errorf("thumb_url(%q) = %q, attendu %q", name, got, want)
		}
	}
}

func TestExcerptIgnoresCalloutStyle(t *testing.T) {
	html := RenderMarkdownString(":::callout bg=#000000 text=#ffffff\nBonjour\n:::\n", &SiteConfig{})
	if !strings.Contains(html, "<style>") {
		t.Fatal("le test suppose un style dans l'encadré")
	}
	if got := strings.TrimSpace(stripHTML(html)); got != "Bonjour" {
		t.Errorf("texte = %q", got)
	}
}
