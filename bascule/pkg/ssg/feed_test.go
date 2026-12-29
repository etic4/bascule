package ssg

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateFeed(t *testing.T) {
	dir := t.TempDir()
	config := &SiteConfig{
		Title:   "Test Site",
		BaseURL: "https://example.com",
		Build: BuildConfig{
			GenerateFeed: true,
			FeedLimit:    10,
		},
	}

	sections := []Section{
		{
			Name:  "blog",
			Title: "Blog",
			URL:   "/blog/",
			Pages: []Page{
				{Name: "article-1", Title: "Premier", URL: "/blog/article-1/", Content: "<p>Contenu 1</p>"},
				{Name: "article-2", Title: "Deuxième", URL: "/blog/article-2/", Content: "<p>Contenu 2</p>"},
			},
		},
	}

	if err := generateFeed(dir, config, sections); err != nil {
		t.Fatalf("generateFeed: %v", err)
	}

	feedPath := filepath.Join(dir, "feed.xml")
	data, err := os.ReadFile(feedPath)
	if err != nil {
		t.Fatalf("feed.xml not created: %v", err)
	}

	content := string(data)
	if !strings.Contains(content, "<title>Test Site</title>") {
		t.Error("feed should contain site title")
	}
	if !strings.Contains(content, "<title>Premier</title>") {
		t.Error("feed should contain first entry")
	}
	if !strings.Contains(content, "https://example.com/blog/article-1/") {
		t.Error("feed should contain absolute URLs")
	}
	if !strings.Contains(content, "Contenu 1") {
		t.Error("feed should contain entry content")
	}
}

func TestGenerateFeedLimit(t *testing.T) {
	dir := t.TempDir()
	config := &SiteConfig{
		Title:   "Test",
		BaseURL: "https://example.com",
		Build: BuildConfig{
			GenerateFeed: true,
			FeedLimit:    1,
		},
	}

	sections := []Section{
		{
			Name:  "blog",
			Title: "Blog",
			URL:   "/blog/",
			Pages: []Page{
				{Name: "a", Title: "A", URL: "/blog/a/"},
				{Name: "b", Title: "B", URL: "/blog/b/"},
				{Name: "c", Title: "C", URL: "/blog/c/"},
			},
		},
	}

	if err := generateFeed(dir, config, sections); err != nil {
		t.Fatalf("generateFeed: %v", err)
	}

	data, _ := os.ReadFile(filepath.Join(dir, "feed.xml"))
	content := string(data)
	// Should only have 1 entry
	count := strings.Count(content, "<entry>")
	if count != 1 {
		t.Errorf("expected 1 entry, got %d", count)
	}
}

func TestBuildWithFeed(t *testing.T) {
	dir := createTestSite(t)

	// Enable feed in config
	configPath := filepath.Join(dir, "site.toml")
	data, _ := os.ReadFile(configPath)
	newConfig := string(data) + "\n[build]\ngenerate_feed = true\n"
	os.WriteFile(configPath, []byte(newConfig), 0644)

	// Create templates
	tmplDir := filepath.Join(dir, "templates")
	os.MkdirAll(tmplDir, 0755)
	os.WriteFile(filepath.Join(tmplDir, "base.html"), []byte(`<!DOCTYPE html><html><body>{% block content %}{% endblock %}</body></html>`), 0644)
	os.WriteFile(filepath.Join(tmplDir, "index.html"), []byte(`{% extends "base.html" %}{% block content %}index{% endblock %}`), 0644)
	os.WriteFile(filepath.Join(tmplDir, "section.html"), []byte(`{% extends "base.html" %}{% block content %}section{% endblock %}`), 0644)
	os.WriteFile(filepath.Join(tmplDir, "page.html"), []byte(`{% extends "base.html" %}{% block content %}page{% endblock %}`), 0644)

	if err := Build(dir); err != nil {
		t.Fatalf("Build: %v", err)
	}

	feedPath := filepath.Join(dir, "public", "feed.xml")
	if _, err := os.Stat(feedPath); err != nil {
		t.Error("feed.xml should be generated when generate_feed = true")
	}
}
