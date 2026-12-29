package schema

import (
	"os"
	"path/filepath"
	"testing"
)

func createTestContent(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	contentDir := filepath.Join(dir, "content")

	// blog section with pages
	blogDir := filepath.Join(contentDir, "blog")
	os.MkdirAll(blogDir, 0755)
	os.WriteFile(filepath.Join(blogDir, "_index.md"), []byte("+++\ntitle = \"Blog\"\nweight = 1\nsort_by = \"weight\"\n+++\n"), 0644)
	os.WriteFile(filepath.Join(blogDir, "article1.md"), []byte("+++\ntitle = \"Article 1\"\nweight = 1\nauthor = \"Alice\"\ndate_pub = \"2026-01-01\"\n+++\n"), 0644)
	os.WriteFile(filepath.Join(blogDir, "article2.md"), []byte("+++\ntitle = \"Article 2\"\nweight = 2\nauthor = \"Bob\"\ndraft = true\n+++\n"), 0644)

	// empty section
	aboutDir := filepath.Join(contentDir, "a-propos")
	os.MkdirAll(aboutDir, 0755)
	os.WriteFile(filepath.Join(aboutDir, "_index.md"), []byte("+++\ntitle = \"À propos\"\nweight = 99\n+++\n"), 0644)

	return contentDir
}

func TestIntrospectContent(t *testing.T) {
	contentDir := createTestContent(t)
	sections, err := IntrospectContent(contentDir)
	if err != nil {
		t.Fatalf("IntrospectContent: %v", err)
	}

	if len(sections) != 2 {
		t.Fatalf("expected 2 sections, got %d", len(sections))
	}

	blog, ok := sections["blog"]
	if !ok {
		t.Fatal("blog section not found")
	}

	// Section fields should include base + detected
	if !hasField(blog.SectionFields, "title") {
		t.Error("section should have title field")
	}
	if !hasField(blog.SectionFields, "weight") {
		t.Error("section should have weight field")
	}
	if !hasField(blog.SectionFields, "sort_by") {
		t.Error("section should have sort_by field (detected)")
	}

	// Page fields should include base + detected union
	if !hasField(blog.PageFields, "title") {
		t.Error("pages should have title field")
	}
	if !hasField(blog.PageFields, "author") {
		t.Error("pages should have author field")
	}
	if !hasField(blog.PageFields, "draft") {
		t.Error("pages should have draft field")
	}
	if !hasField(blog.PageFields, "date_pub") {
		t.Error("pages should have date_pub field")
	}
}

func TestIntrospectContentDateType(t *testing.T) {
	contentDir := createTestContent(t)
	sections, _ := IntrospectContent(contentDir)
	blog := sections["blog"]

	for _, f := range blog.PageFields {
		if f.Name == "date_pub" {
			if f.Type != "date" {
				t.Errorf("date_pub type = %q, want 'date'", f.Type)
			}
			return
		}
	}
	t.Error("date_pub field not found")
}

func TestInferFieldTypeTags(t *testing.T) {
	// []interface{} with all strings → "tags"
	val := []interface{}{"go", "tutoriel"}
	got := inferFieldType("tags", val)
	if got != "tags" {
		t.Errorf("inferFieldType(tags, []string) = %q, want 'tags'", got)
	}

	// Empty slice → not tags
	got = inferFieldType("tags", []interface{}{})
	if got == "tags" {
		t.Error("empty slice should not be detected as tags")
	}

	// Mixed types → not tags
	got = inferFieldType("tags", []interface{}{"a", 42})
	if got == "tags" {
		t.Error("mixed-type slice should not be detected as tags")
	}
}

func TestIntrospectContentTags(t *testing.T) {
	dir := t.TempDir()
	contentDir := filepath.Join(dir, "content")

	blogDir := filepath.Join(contentDir, "blog")
	os.MkdirAll(blogDir, 0755)
	os.WriteFile(filepath.Join(blogDir, "_index.md"), []byte("+++\ntitle = \"Blog\"\nweight = 1\n+++\n"), 0644)
	os.WriteFile(filepath.Join(blogDir, "a.md"), []byte("+++\ntitle = \"A\"\ntags = [\"go\", \"tutoriel\"]\n+++\n"), 0644)
	os.WriteFile(filepath.Join(blogDir, "b.md"), []byte("+++\ntitle = \"B\"\ntags = [\"go\", \"devops\"]\n+++\n"), 0644)

	sections, err := IntrospectContent(contentDir)
	if err != nil {
		t.Fatalf("IntrospectContent: %v", err)
	}

	blog := sections["blog"]
	var tagsField *FieldDef
	for _, f := range blog.PageFields {
		if f.Name == "tags" {
			tagsField = &f
			break
		}
	}
	if tagsField == nil {
		t.Fatal("tags field not found")
	}
	if tagsField.Type != "tags" {
		t.Errorf("tags type = %q, want 'tags'", tagsField.Type)
	}
	// Should have 3 unique options: devops, go, tutoriel (sorted)
	if len(tagsField.Options) != 3 {
		t.Fatalf("expected 3 tag options, got %d", len(tagsField.Options))
	}
	if tagsField.Options[0].Value != "devops" || tagsField.Options[1].Value != "go" || tagsField.Options[2].Value != "tutoriel" {
		t.Errorf("unexpected options: %v", tagsField.Options)
	}
}

func TestIntrospectContentBaseFields(t *testing.T) {
	contentDir := createTestContent(t)
	sections, _ := IntrospectContent(contentDir)

	// a-propos has no pages, but should still have base page fields
	about := sections["a-propos"]
	if !hasField(about.PageFields, "title") {
		t.Error("empty section should have base title field")
	}
	if !hasField(about.PageFields, "weight") {
		t.Error("empty section should have base weight field")
	}
	if !hasField(about.PageFields, "draft") {
		t.Error("empty section should have base draft field")
	}

	// Check base properties are preserved
	for _, f := range about.PageFields {
		if f.Name == "title" {
			if f.Label != "Titre" {
				t.Errorf("title label = %q, want 'Titre'", f.Label)
			}
			if !f.Required {
				t.Error("title should be required")
			}
		}
		if f.Name == "weight" {
			if !f.Hidden {
				t.Error("weight should be hidden")
			}
		}
	}
}
