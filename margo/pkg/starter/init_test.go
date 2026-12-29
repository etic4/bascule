package starter

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAvailableTemplates(t *testing.T) {
	templates := AvailableTemplates()
	if len(templates) != 3 {
		t.Errorf("expected 3 templates, got %d", len(templates))
	}
}

func TestInitProjectMinimal(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "newsite")
	err := InitProject("minimal", dir)
	if err != nil {
		t.Fatalf("InitProject minimal: %v", err)
	}

	// Check key files exist
	checks := []string{
		"site.toml",
		"content/_index.md",
		"templates/base.html",
		"templates/index.html",
		"templates/section.html",
		"templates/page.html",
		"css/style.css",
		".gitignore",
	}
	for _, f := range checks {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Errorf("missing file: %s", f)
		}
	}
}

func TestInitProjectBlog(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "newsite")
	err := InitProject("blog", dir)
	if err != nil {
		t.Fatalf("InitProject blog: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, "content", "articles", "_schema.toml")); err != nil {
		t.Error("blog should have articles/_schema.toml")
	}
	if _, err := os.Stat(filepath.Join(dir, "content", "articles", "premier-article.md")); err != nil {
		t.Error("blog should have sample article")
	}
}

func TestInitProjectDoc(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "newsite")
	err := InitProject("doc", dir)
	if err != nil {
		t.Fatalf("InitProject doc: %v", err)
	}

	checks := []string{
		"content/guide/_index.md",
		"content/guide/installation.md",
		"content/reference/_index.md",
	}
	for _, f := range checks {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Errorf("missing file: %s", f)
		}
	}
}

func TestInitProjectInvalidTemplate(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "newsite")
	err := InitProject("nonexistent", dir)
	if err == nil {
		t.Error("invalid template should fail")
	}
}

func TestInitProjectNonEmptyDir(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "existing.txt"), []byte("x"), 0644)

	err := InitProject("minimal", dir)
	if err == nil {
		t.Error("non-empty directory should fail")
	}
}
