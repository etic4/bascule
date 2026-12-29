package schema

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateDefaultsFile(t *testing.T) {
	dir := t.TempDir()
	schemas := map[string]SectionSchema{
		"blog": {
			SectionFields: []FieldDef{
				{Name: "title", Type: "text"},
				{Name: "weight", Type: "number"},
			},
			PageFields: []FieldDef{
				{Name: "author", Type: "text"},
				{Name: "date_pub", Type: "date"},
				{Name: "title", Type: "text"},
			},
		},
	}

	err := GenerateDefaultsFile(dir, schemas)
	if err != nil {
		t.Fatalf("GenerateDefaultsFile: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dir, "bascule.defaults.toml"))
	if err != nil {
		t.Fatalf("read defaults file: %v", err)
	}
	content := string(data)

	if !strings.Contains(content, "[sections.blog]") {
		t.Error("should contain [sections.blog]")
	}
	if !strings.Contains(content, `name = "author"`) {
		t.Error("should contain author field")
	}
	if !strings.Contains(content, `type = "date"`) {
		t.Error("should contain date type")
	}
}

func TestBuildSiteSchema(t *testing.T) {
	dir := t.TempDir()

	// site.toml
	os.WriteFile(filepath.Join(dir, "site.toml"), []byte(`title = "Test Site"`), 0644)

	// content
	blogDir := filepath.Join(dir, "content", "blog")
	os.MkdirAll(blogDir, 0755)
	os.WriteFile(filepath.Join(blogDir, "_index.md"), []byte("+++\ntitle = \"Blog\"\nweight = 1\n+++\n"), 0644)
	os.WriteFile(filepath.Join(blogDir, "post.md"), []byte("+++\ntitle = \"Post\"\nweight = 1\nauthor = \"Alice\"\n+++\n"), 0644)

	// _schema.toml override
	os.WriteFile(filepath.Join(blogDir, "_schema.toml"), []byte(`
[fields.author]
label = "Auteur"

[fields.image]
type = "image"
label = "Photo"
`), 0644)

	schema, err := BuildSiteSchema(dir)
	if err != nil {
		t.Fatalf("BuildSiteSchema: %v", err)
	}

	if schema.Title != "Test Site" {
		t.Errorf("title = %q", schema.Title)
	}

	blog, ok := schema.Sections["blog"]
	if !ok {
		t.Fatal("blog section not found")
	}

	// Check author has label from override
	for _, f := range blog.PageFields {
		if f.Name == "author" {
			if f.Label != "Auteur" {
				t.Errorf("author label = %q, want 'Auteur'", f.Label)
			}
		}
		if f.Name == "image" {
			if f.Type != "image" {
				t.Errorf("image type = %q, want 'image'", f.Type)
			}
			if f.Label != "Photo" {
				t.Errorf("image label = %q, want 'Photo'", f.Label)
			}
		}
	}

	// Check defaults file was generated
	if _, err := os.Stat(filepath.Join(dir, "bascule.defaults.toml")); err != nil {
		t.Error("bascule.defaults.toml should be generated")
	}
}
