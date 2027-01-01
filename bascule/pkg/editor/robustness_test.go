package editor

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestOnlyPagesAreEdited(t *testing.T) {
	root := setupTestContent(t)
	schema := filepath.Join(root, "content", "blog", "_schema.toml")
	os.WriteFile(schema, []byte("[fields.date]\n"), 0644)
	if _, err := ReadFile(root, "blog/_schema.toml"); err == nil {
		t.Error("_schema.toml n'est pas une page")
	}
	if err := WriteFile(root, "blog/_schema.toml", map[string]any{"title": "x"}, ""); err == nil {
		t.Error("_schema.toml a été écrit comme une page")
	}
	if data, _ := os.ReadFile(schema); string(data) != "[fields.date]\n" {
		t.Errorf("_schema.toml = %s", data)
	}
}

func TestHiddenContentIsNotListed(t *testing.T) {
	root := setupTestContent(t)
	before, _ := ListContent(root)
	os.MkdirAll(filepath.Join(root, "content", ".obsidian"), 0755)
	os.MkdirAll(filepath.Join(root, "content", "blog", ".cache"), 0755)
	os.WriteFile(filepath.Join(root, "content", "blog", "._a.md"), nil, 0644)
	after, err := ListContent(root)
	if err != nil || len(after) != len(before) {
		t.Fatalf("%d entrées, %d attendues, %v", len(after), len(before), err)
	}
	for i := range after {
		if len(after[i].Children) != len(before[i].Children) {
			t.Errorf("%s a %d enfants", after[i].Name, len(after[i].Children))
		}
	}
}

func TestReorder(t *testing.T) {
	root := setupTestContent(t)
	dir := filepath.Join(root, "content", "blog")
	os.WriteFile(filepath.Join(dir, "sans.md"), []byte("Juste du texte"), 0644)
	os.WriteFile(filepath.Join(dir, "avec.md"), []byte("+++\ntitle = \"A\"\nweight = 99\n+++\n\nTexte\n"), 0644)
	if err := Reorder(root, []string{"blog/sans.md", "absente/_index.md", "blog/avec.md"}); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]int64{"blog/sans.md": 10, "blog/avec.md": 30} {
		if file, err := ReadFile(root, path); err != nil || file.FrontMatter["weight"] != want {
			t.Errorf("%s : %v, %v", path, file.FrontMatter, err)
		}
	}
	if file, _ := ReadFile(root, "blog/avec.md"); file.Body != "Texte\n" {
		t.Errorf("texte = %q", file.Body)
	}

	// Rien n'est écrit si une page est illisible.
	os.WriteFile(filepath.Join(dir, "cassee.md"), []byte("+++\ntitle = \n+++\n"), 0644)
	if err := Reorder(root, []string{"blog/avec.md", "blog/cassee.md"}); err == nil {
		t.Error("la page illisible n'est pas signalée")
	}
	if file, _ := ReadFile(root, "blog/avec.md"); file.FrontMatter["weight"] != int64(30) {
		t.Error("l'ordre a changé")
	}
}

func TestCreateRefusesTakenAddresses(t *testing.T) {
	root := setupTestContent(t)
	if err := CreateSubsection(root, "blog", "guide", "Guide", 10, nil); err != nil {
		t.Fatal(err)
	}
	if err := CreatePage(root, "blog", "guide", "Guide", 10, nil); err == nil {
		t.Error("une page et une sous-section auraient la même adresse")
	}
	if err := CreatePage(root, "blog", "note", "Note", 10, nil); err != nil {
		t.Fatal(err)
	}
	if err := CreateSubsection(root, "blog", "note", "Note", 10, nil); err == nil {
		t.Error("une sous-section et une page auraient la même adresse")
	}
	if err := CreatePage(root, "", "perdue", "Perdue", 10, nil); err == nil {
		t.Error("une page hors d'une section n'est pas publiée")
	}
}

func TestWriteMissingPage(t *testing.T) {
	root := setupTestContent(t)
	if err := WriteFileChecked(root, "blog/absente.md", "abc", nil, ""); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("erreur = %v", err)
	}
	if err := WriteNewFile(root, "blog/neuve.md", map[string]any{"title": "N"}, "x"); err != nil {
		t.Error(err)
	}
	if err := WriteNewFile(root, "blog/neuve.md", map[string]any{"title": "Autre"}, ""); !errors.Is(err, ErrConflict) {
		t.Errorf("erreur = %v", err)
	}
}
