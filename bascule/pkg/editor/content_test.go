package editor

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"reflect"
	"testing"

	"bascule/pkg/ssg"
)

func setupTestContent(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	contentDir := filepath.Join(dir, "content")

	blogDir := filepath.Join(contentDir, "blog")
	os.MkdirAll(blogDir, 0755)
	os.WriteFile(filepath.Join(blogDir, "_index.md"), []byte("+++\ntitle = \"Blog\"\nweight = 1\n+++\n\nBienvenue.\n"), 0644)
	os.WriteFile(filepath.Join(blogDir, "article.md"), []byte("+++\ntitle = \"Mon Article\"\nweight = 2\n+++\n\nContenu.\n"), 0644)

	aboutDir := filepath.Join(contentDir, "a-propos")
	os.MkdirAll(aboutDir, 0755)
	os.WriteFile(filepath.Join(aboutDir, "_index.md"), []byte("+++\ntitle = \"À propos\"\nweight = 99\n+++\n"), 0644)

	return dir
}

func TestSafePath(t *testing.T) {
	dir := setupTestContent(t)

	// Valid path
	_, err := SafePath(dir, "blog/article.md")
	if err != nil {
		t.Errorf("valid path should work: %v", err)
	}

	// Path traversal
	_, err = SafePath(dir, "../../../etc/passwd")
	if err == nil {
		t.Error("path traversal should be rejected")
	}
}

func TestListContent(t *testing.T) {
	dir := setupTestContent(t)
	nodes, err := ListContent(dir)
	if err != nil {
		t.Fatalf("ListContent: %v", err)
	}

	if len(nodes) != 2 {
		t.Fatalf("expected 2 sections, got %d", len(nodes))
	}

	// Sorted by weight: blog (1) before a-propos (99)
	if nodes[0].Name != "blog" {
		t.Errorf("first section = %q, want 'blog'", nodes[0].Name)
	}
	if nodes[0].Title != "Blog" {
		t.Errorf("blog title = %q", nodes[0].Title)
	}
	if len(nodes[0].Children) != 1 {
		t.Fatalf("blog children = %d, want 1", len(nodes[0].Children))
	}
	if nodes[0].Children[0].Title != "Mon Article" {
		t.Errorf("article title = %q", nodes[0].Children[0].Title)
	}
}

func TestReadFile(t *testing.T) {
	dir := setupTestContent(t)
	fc, err := ReadFile(dir, "blog/article.md")
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if fc.FrontMatter["title"] != "Mon Article" {
		t.Errorf("title = %v", fc.FrontMatter["title"])
	}
	if fc.Body != "Contenu.\n" {
		t.Errorf("body = %q", fc.Body)
	}
}

func TestWriteFile(t *testing.T) {
	dir := setupTestContent(t)
	fm := map[string]any{"title": "Modifié", "weight": int64(5)}
	err := WriteFile(dir, "blog/article.md", fm, "Nouveau contenu.")
	if err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	fc, _ := ReadFile(dir, "blog/article.md")
	if fc.FrontMatter["title"] != "Modifié" {
		t.Errorf("title after write = %v", fc.FrontMatter["title"])
	}
}

func TestCreateSection(t *testing.T) {
	dir := setupTestContent(t)
	err := CreateSection(dir, "events", "Événements", 50, nil)
	if err != nil {
		t.Fatalf("CreateSection: %v", err)
	}

	fc, err := ReadFile(dir, "events/_index.md")
	if err != nil {
		t.Fatalf("read new section: %v", err)
	}
	if fc.FrontMatter["title"] != "Événements" {
		t.Errorf("title = %v", fc.FrontMatter["title"])
	}

	// Duplicate should fail
	err = CreateSection(dir, "events", "Events", 51, nil)
	if err == nil {
		t.Error("duplicate section should fail")
	}
}

func TestCreatePage(t *testing.T) {
	dir := setupTestContent(t)
	err := CreatePage(dir, "blog", "nouveau", "Nouveau Post", 3, nil)
	if err != nil {
		t.Fatalf("CreatePage: %v", err)
	}

	fc, err := ReadFile(dir, "blog/nouveau.md")
	if err != nil {
		t.Fatalf("read new page: %v", err)
	}
	if fc.FrontMatter["title"] != "Nouveau Post" {
		t.Errorf("title = %v", fc.FrontMatter["title"])
	}

	// Missing section
	err = CreatePage(dir, "inexistant", "page", "Page", 1, nil)
	if err == nil {
		t.Error("missing section should fail")
	}
}

func TestCreateSectionReservedSlug(t *testing.T) {
	dir := setupTestContent(t)
	for _, slug := range ssg.ReservedNames {
		err := CreateSection(dir, slug, "Test", 1, nil)
		if err == nil {
			t.Errorf("CreateSection(%q) should fail for reserved slug", slug)
		}
	}
	// Also test case-insensitive
	err := CreateSection(dir, "Admin", "Test", 1, nil)
	if err == nil {
		t.Error("CreateSection(\"Admin\") should fail (case-insensitive)")
	}
}

func TestListContentWithSubsections(t *testing.T) {
	dir := setupTestContent(t)
	// Create a subsection blog/actualites with a page
	subDir := filepath.Join(dir, "content", "blog", "actualites")
	os.MkdirAll(subDir, 0755)
	os.WriteFile(filepath.Join(subDir, "_index.md"), []byte("+++\ntitle = \"Actualités\"\nweight = 5\n+++\n"), 0644)
	os.WriteFile(filepath.Join(subDir, "info.md"), []byte("+++\ntitle = \"Info\"\nweight = 1\n+++\n"), 0644)

	nodes, err := ListContent(dir)
	if err != nil {
		t.Fatalf("ListContent: %v", err)
	}

	blog := nodes[0]
	if blog.Name != "blog" {
		t.Fatalf("first section = %q, want 'blog'", blog.Name)
	}
	// blog should have 1 page (article) + 1 subsection (actualites) = 2 children
	if len(blog.Children) != 2 {
		t.Fatalf("blog children = %d, want 2", len(blog.Children))
	}

	// Find the subsection
	var sub *ContentNode
	for i := range blog.Children {
		if blog.Children[i].IsSection {
			sub = &blog.Children[i]
		}
	}
	if sub == nil {
		t.Fatal("subsection not found in blog children")
	}
	if sub.Name != "actualites" {
		t.Errorf("subsection name = %q, want 'actualites'", sub.Name)
	}
	if sub.Title != "Actualités" {
		t.Errorf("subsection title = %q", sub.Title)
	}
	if sub.Path != "blog/actualites/" {
		t.Errorf("subsection path = %q, want 'blog/actualites/'", sub.Path)
	}
	if len(sub.Children) != 1 {
		t.Fatalf("subsection children = %d, want 1", len(sub.Children))
	}
	if sub.Children[0].Title != "Info" {
		t.Errorf("subsection page title = %q", sub.Children[0].Title)
	}
	if sub.Children[0].Path != "blog/actualites/info.md" {
		t.Errorf("subsection page path = %q", sub.Children[0].Path)
	}
}

func TestCreateSubsection(t *testing.T) {
	dir := setupTestContent(t)
	err := CreateSubsection(dir, "blog", "actualites", "Actualités", 5, nil)
	if err != nil {
		t.Fatalf("CreateSubsection: %v", err)
	}

	fc, err := ReadFile(dir, "blog/actualites/_index.md")
	if err != nil {
		t.Fatalf("read new subsection: %v", err)
	}
	if fc.FrontMatter["title"] != "Actualités" {
		t.Errorf("title = %v", fc.FrontMatter["title"])
	}

	// Duplicate should fail
	err = CreateSubsection(dir, "blog", "actualites", "Actualités 2", 6, nil)
	if err == nil {
		t.Error("duplicate subsection should fail")
	}

	// Missing parent should fail
	err = CreateSubsection(dir, "inexistant", "sub", "Sub", 1, nil)
	if err == nil {
		t.Error("missing parent section should fail")
	}

	// Reserved slug should fail
	err = CreateSubsection(dir, "blog", "admin", "Admin", 1, nil)
	if err == nil {
		t.Error("reserved slug should fail for subsection")
	}
}

func TestCheckSlugExists(t *testing.T) {
	dir := setupTestContent(t)

	// Existing page
	if !CheckSlugExists(dir, "blog", "article") {
		t.Error("article should exist in blog")
	}

	// Non-existing
	if CheckSlugExists(dir, "blog", "nonexistent") {
		t.Error("nonexistent should not exist")
	}

	// Create subsection and check
	CreateSubsection(dir, "blog", "actualites", "Actualités", 5, nil)
	if !CheckSlugExists(dir, "blog", "actualites") {
		t.Error("actualites subsection should exist in blog")
	}
}

func TestDeleteContent(t *testing.T) {
	dir := setupTestContent(t)

	// Delete file
	err := DeleteContent(dir, "blog/article.md")
	if err != nil {
		t.Fatalf("delete file: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "content", "blog", "article.md")); !os.IsNotExist(err) {
		t.Error("file should be deleted")
	}

	// Delete directory
	err = DeleteContent(dir, "a-propos/")
	if err != nil {
		t.Fatalf("delete dir: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "content", "a-propos")); !os.IsNotExist(err) {
		t.Error("directory should be deleted")
	}
}

// --- Hash tests ---

func TestComputeFileHash(t *testing.T) {
	dir := setupTestContent(t)

	hash1, err := ComputeFileHash(dir, "blog/article.md")
	if err != nil {
		t.Fatalf("ComputeFileHash: %v", err)
	}
	if hash1 == "" {
		t.Error("hash should not be empty")
	}

	// Same file → same hash
	hash2, err := ComputeFileHash(dir, "blog/article.md")
	if err != nil {
		t.Fatalf("ComputeFileHash: %v", err)
	}
	if hash1 != hash2 {
		t.Error("same file should produce same hash")
	}

	// Different file → different hash
	hash3, err := ComputeFileHash(dir, "blog/_index.md")
	if err != nil {
		t.Fatalf("ComputeFileHash: %v", err)
	}
	if hash1 == hash3 {
		t.Error("different files should produce different hashes")
	}
}

func TestReadFile_HasHash(t *testing.T) {
	dir := setupTestContent(t)
	fc, err := ReadFile(dir, "blog/article.md")
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if fc.Hash == "" {
		t.Error("ReadFile should return a non-empty hash")
	}

	// Hash should match ComputeFileHash
	expected, _ := ComputeFileHash(dir, "blog/article.md")
	if fc.Hash != expected {
		t.Errorf("ReadFile hash = %q, ComputeFileHash = %q", fc.Hash, expected)
	}
}

func TestWriteFileChecked_OK(t *testing.T) {
	dir := setupTestContent(t)

	hash, _ := ComputeFileHash(dir, "blog/article.md")
	fm := map[string]any{"title": "Modifié", "weight": int64(5)}
	err := WriteFileChecked(dir, "blog/article.md", hash, fm, "Nouveau contenu.")
	if err != nil {
		t.Fatalf("WriteFileChecked: %v", err)
	}

	fc, _ := ReadFile(dir, "blog/article.md")
	if fc.FrontMatter["title"] != "Modifié" {
		t.Errorf("title = %v", fc.FrontMatter["title"])
	}
}

func TestWriteFileChecked_Conflict(t *testing.T) {
	dir := setupTestContent(t)

	// Get hash, then modify the file behind our back
	hash, _ := ComputeFileHash(dir, "blog/article.md")
	WriteFile(dir, "blog/article.md", map[string]any{"title": "Autre"}, "Modifié par quelqu'un d'autre.")

	// Now try to write with the old hash
	fm := map[string]any{"title": "Ma version", "weight": int64(5)}
	err := WriteFileChecked(dir, "blog/article.md", hash, fm, "Mon contenu.")
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("expected ErrConflict, got: %v", err)
	}

	// File should still have the other person's content
	fc, _ := ReadFile(dir, "blog/article.md")
	if fc.FrontMatter["title"] != "Autre" {
		t.Errorf("file should not have been overwritten, title = %v", fc.FrontMatter["title"])
	}
}

// The browser sends JSON: a date comes back as a text, an integer as a float.
func TestWriteFileChecked_KeepsTypes(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "content", "page.md")
	os.MkdirAll(filepath.Dir(path), 0755)
	os.WriteFile(path, []byte("+++\ntitle = \"Page\"\ndate = 2026-03-01T10:00:00Z\nweight = 10\nprice = 2.0\n[extra]\nday = 2026-04-02\ncount = 3\n+++\nTexte\n"), 0644)
	before, err := ReadFile(dir, "page.md")
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(before.FrontMatter)
	var sent map[string]any
	json.Unmarshal(data, &sent)
	sent["title"] = "Autre"
	if err := WriteFileChecked(dir, "page.md", before.Hash, sent, "Texte"); err != nil {
		t.Fatal(err)
	}
	after, err := ReadFile(dir, "page.md")
	if err != nil {
		t.Fatal(err)
	}
	before.FrontMatter["title"] = "Autre"
	if !reflect.DeepEqual(after.FrontMatter, before.FrontMatter) {
		t.Errorf("champs modifiés :\n%#v\nattendu :\n%#v", after.FrontMatter, before.FrontMatter)
	}
}

func TestSectionSortedByDate(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		path := filepath.Join(dir, "content", name)
		os.MkdirAll(filepath.Dir(path), 0755)
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("blog/_index.md", "+++\ntitle = \"Blog\"\nsort_by = \"date\"\n+++\n")
	write("blog/ancien.md", "+++\nweight = 10\ndate = \"2020-01-01\"\n+++\n")
	write("blog/recent.md", "+++\nweight = 20\ndate = \"2021-01-01\"\n+++\n")
	write("blog/annexes/_index.md", "+++\nweight = 15\n+++\n")
	if err := CreatePage(dir, "blog", "nouveau", "Nouveau", 30, nil); err != nil {
		t.Fatal(err)
	}
	content, err := ListContent(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, node := range content[len(content)-1].Children {
		names = append(names, node.Name)
	}
	if got := strings.Join(names, " "); got != "nouveau recent ancien annexes" {
		t.Errorf("ordre : %s", got)
	}
}

func TestLastSectionIsKept(t *testing.T) {
	dir := setupTestContent(t)
	names, err := ssg.SectionNames(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names[1:] {
		if err := DeleteContent(dir, name+"/"); err != nil {
			t.Fatalf("DeleteContent(%q): %v", name, err)
		}
	}
	for _, path := range []string{names[0], names[0] + "/", "./" + names[0], "x/../" + names[0]} {
		if err := DeleteContent(dir, path); !errors.Is(err, ssg.ErrLastSection) {
			t.Errorf("DeleteContent(%q): %v", path, err)
		}
	}
	if err := CreateSubsection(dir, names[0], "sous", "Sous", 10, nil); err != nil {
		t.Fatal(err)
	}
	if err := DeleteContent(dir, names[0]+"/sous/"); err != nil {
		t.Errorf("a subsection can always be deleted: %v", err)
	}
}

func TestCreateSectionMenuLimit(t *testing.T) {
	dir := setupTestContent(t)
	names, _ := ssg.SectionNames(dir)
	site := fmt.Sprintf("title = \"Site\"\n[menu]\nmax_sections = %d\n", len(names)+1)
	if err := os.WriteFile(filepath.Join(dir, "site.toml"), []byte(site), 0644); err != nil {
		t.Fatal(err)
	}
	if err := CreateSection(dir, "derniere", "Dernière", 1, nil); err != nil {
		t.Fatal(err)
	}
	if err := CreateSection(dir, "de-trop", "De trop", 1, nil); !errors.Is(err, ssg.ErrMenuFull) {
		t.Errorf("CreateSection: %v", err)
	}
	if err := CreateSubsection(dir, "derniere", "sous", "Sous", 1, nil); err != nil {
		t.Errorf("a subsection is not in the main menu: %v", err)
	}
}
