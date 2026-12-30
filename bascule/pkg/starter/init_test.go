package starter

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"bascule/pkg/ssg"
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
	if _, err := os.Stat(filepath.Join(dir, "content", "articles", "bienvenue.md")); err != nil {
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
		"content/guide/organisation.md",
		"content/reference/templates/_index.md",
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

// Every template must build, and its links and images must lead somewhere.
func TestTemplatesBuild(t *testing.T) {
	address := regexp.MustCompile(`(?:href|src)="(/[^"#]*)`)
	for _, name := range AvailableTemplates() {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "newsite")
			if err := InitProject(name, dir); err != nil {
				t.Fatal(err)
			}
			if err := ssg.Build(dir); err != nil {
				t.Fatal(err)
			}
			public := filepath.Join(dir, "public")
			err := filepath.WalkDir(public, func(file string, d os.DirEntry, err error) error {
				if err != nil || filepath.Ext(file) != ".html" {
					return err
				}
				html, err := os.ReadFile(file)
				for _, match := range address.FindAllStringSubmatch(string(html), -1) {
					target := match[1]
					if strings.HasSuffix(target, "/") {
						target += "index.html"
					}
					if _, err := os.Stat(filepath.Join(public, target)); err != nil {
						t.Errorf("%s: broken link %s", file, match[1])
					}
				}
				return err
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
