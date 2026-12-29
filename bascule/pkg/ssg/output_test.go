package ssg

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func assertNoLeftovers(t *testing.T, dir string) {
	t.Helper()
	for _, name := range []string{".public.tmp", ".public.old"} {
		if _, err := os.Lstat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Errorf("%s devrait avoir été supprimé", name)
		}
	}
}

// readTree returns the content of every file under dir.
func readTree(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		files[path] = readFileStr(t, path)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestBuildFailureKeepsPublishedSite(t *testing.T) {
	dir := createFullTestSite(t)
	if err := Build(dir); err != nil {
		t.Fatal(err)
	}
	before := readTree(t, filepath.Join(dir, "public"))

	// L'accueil est rendu avant les pages : l'échec survient en cours de build.
	if err := os.WriteFile(filepath.Join(dir, "templates", "page.html"), []byte(`{% extends "absent.html" %}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := Build(dir); err == nil {
		t.Fatal("le build devrait échouer")
	}
	if after := readTree(t, filepath.Join(dir, "public")); !reflect.DeepEqual(after, before) {
		t.Error("le site publié a été modifié par un build en échec")
	}
	assertNoLeftovers(t, dir)
}

func TestBuildReplacesPreviousOutput(t *testing.T) {
	dir := createFullTestSite(t)
	if err := Build(dir); err != nil {
		t.Fatal(err)
	}
	stale := filepath.Join(dir, "public", "perime.html")
	if err := os.WriteFile(stale, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := Build(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Error("les fichiers du build précédent devraient disparaître")
	}
	// Caddy tourne sous un autre utilisateur : le dossier doit rester lisible.
	info, err := os.Stat(filepath.Join(dir, "public"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0055 != 0055 {
		t.Errorf("permissions de public/ = %o", info.Mode().Perm())
	}
	assertNoLeftovers(t, dir)
}

func TestStagedOutputRecoversInterruptedPublish(t *testing.T) {
	dir := t.TempDir()
	old := filepath.Join(dir, ".public.old")
	if err := os.Mkdir(old, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(old, "index.html"), []byte("site"), 0644); err != nil {
		t.Fatal(err)
	}
	o, err := newStagedOutput(dir, "public")
	if err != nil {
		t.Fatal(err)
	}
	o.cleanup()
	if got := readFileStr(t, filepath.Join(dir, "public", "index.html")); got != "site" {
		t.Errorf("index.html = %q", got)
	}
	assertNoLeftovers(t, dir)
}

func TestBuildRefusesOutputOverSources(t *testing.T) {
	for _, name := range []string{".", "..", "content", "medias/x", "./templates/"} {
		dir := createFullTestSite(t)
		if err := BuildWithOptions(dir, BuildOptions{OutputDir: name}); err == nil {
			t.Errorf("output_dir %q devrait être refusé", name)
		}
		if _, err := os.Stat(filepath.Join(dir, "content")); err != nil {
			t.Fatalf("output_dir %q : content/ perdu : %v", name, err)
		}
	}
	for _, name := range []string{"public", "build/www", "../ailleurs", "contenu"} {
		dir := t.TempDir()
		if err := checkOutputDir(dir, filepath.Join(dir, name)); err != nil {
			t.Errorf("output_dir %q devrait être accepté : %v", name, err)
		}
	}
}
