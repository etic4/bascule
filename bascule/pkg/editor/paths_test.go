package editor

import (
	"os"
	"path/filepath"
	"testing"
)

// siteInSandbox places the site in a subdirectory, to detect files written outside it.
func siteInSandbox(t *testing.T) (root string, assertUnchanged func()) {
	t.Helper()
	sandbox := t.TempDir()
	root = filepath.Join(sandbox, "site")
	if err := os.MkdirAll(filepath.Join(root, "content", "blog"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "content", "blog", "_index.md"), []byte("+++\n+++\n"), 0644); err != nil {
		t.Fatal(err)
	}
	list := func() (paths []string) {
		filepath.WalkDir(sandbox, func(p string, _ os.DirEntry, err error) error {
			if err != nil {
				t.Fatal(err)
			}
			paths = append(paths, p)
			return nil
		})
		return paths
	}
	before := list()
	return root, func() {
		t.Helper()
		after := list()
		if len(before) != len(after) {
			t.Errorf("fichiers modifiés :\navant %v\naprès %v", before, after)
		}
	}
}

var badSlugs = []string{"", ".", "..", "../evade", "../../evade", "a/b", `a\b`, "/abs", ".cache", "_index", "a\x00b"}

func TestCreateRejectsInvalidSlug(t *testing.T) {
	root, assertUnchanged := siteInSandbox(t)
	for _, slug := range badSlugs {
		if err := CreateSection(root, slug, "x", 1, nil); err == nil {
			t.Errorf("CreateSection(%q) devrait échouer", slug)
		}
		if err := CreateSubsection(root, "blog", slug, "x", 1, nil); err == nil {
			t.Errorf("CreateSubsection(%q) devrait échouer", slug)
		}
		if err := CreatePage(root, "blog", slug, "x", 1, nil); err == nil {
			t.Errorf("CreatePage(%q) devrait échouer", slug)
		}
	}
	assertUnchanged()
}

func TestCreateRejectsParentOutsideContent(t *testing.T) {
	root, assertUnchanged := siteInSandbox(t)
	for _, parent := range []string{"..", "../..", "blog/../.."} {
		if err := CreatePage(root, parent, "page", "x", 1, nil); err == nil {
			t.Errorf("CreatePage dans %q devrait échouer", parent)
		}
		if err := CreateSubsection(root, parent, "section", "x", 1, nil); err == nil {
			t.Errorf("CreateSubsection dans %q devrait échouer", parent)
		}
	}
	assertUnchanged()
}

func TestDeleteRefusesContentRoot(t *testing.T) {
	root, assertUnchanged := siteInSandbox(t)
	for _, path := range []string{"", ".", "/", "blog/..", "..", "../.."} {
		if err := DeleteContent(root, path); err == nil {
			t.Errorf("DeleteContent(%q) devrait échouer", path)
		}
	}
	assertUnchanged()
}

func TestCheckSlugExistsStaysInContent(t *testing.T) {
	root, _ := siteInSandbox(t)
	if CheckSlugExists(root, "../..", "site") {
		t.Error("ne doit pas révéler l'existence de fichiers hors de content/")
	}
	if CheckSlugExists(root, "blog", "..") {
		t.Error("un slug invalide ne doit pas être cherché")
	}
}

func TestCreateAcceptsNestedSection(t *testing.T) {
	root, _ := siteInSandbox(t)
	if err := CreateSubsection(root, "blog", "actus", "Actus", 1, nil); err != nil {
		t.Fatal(err)
	}
	if err := CreatePage(root, "blog/actus", "premiere", "Première", 1, nil); err != nil {
		t.Fatal(err)
	}
	if !CheckSlugExists(root, "blog/actus", "premiere") {
		t.Error("la page créée devrait être trouvée")
	}
}
