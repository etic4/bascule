package ssg

import (
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeJPEG(t *testing.T, path string, width, height int, c color.Color) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			img.Set(x, y, c)
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := jpeg.Encode(f, img, nil); err != nil {
		t.Fatal(err)
	}
}

func imageWidth(t *testing.T, path string) int {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dims, _, err := image.DecodeConfig(f)
	if err != nil {
		t.Fatal(err)
	}
	return dims.Width
}

func mustBuild(t *testing.T, dir string) {
	t.Helper()
	if err := Build(dir); err != nil {
		t.Fatal(err)
	}
}

func TestBuildGeneratesVariants(t *testing.T) {
	dir := createFullTestSite(t)
	writeJPEG(t, filepath.Join(dir, "medias", "photo.JPG"), 700, 350, color.White)
	if err := os.WriteFile(filepath.Join(dir, "medias", "notice.pdf"), []byte("pdf"), 0644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "public", "medias")

	// Le second build reprend les variantes du premier.
	for range 2 {
		mustBuild(t, dir)
		for name, want := range map[string]int{"photo.JPG": 700, "photo-320w.jpg": 320, "photo-640w.jpg": 640, "photo-thumb.jpg": 150} {
			if got := imageWidth(t, filepath.Join(out, name)); got != want {
				t.Errorf("%s : largeur %d, attendu %d", name, got, want)
			}
		}
		if _, err := os.Stat(filepath.Join(out, "photo-1024w.jpg")); !os.IsNotExist(err) {
			t.Error("une image ne doit pas être agrandie")
		}
		if got := readFileStr(t, filepath.Join(out, "notice.pdf")); got != "pdf" {
			t.Errorf("notice.pdf = %q", got)
		}
	}
}

func TestBuildReusesVariantsUntilSomethingChanges(t *testing.T) {
	dir := createFullTestSite(t)
	photo := filepath.Join(dir, "medias", "photo.jpg")
	variant := filepath.Join(dir, "public", "medias", "photo-320w.jpg")
	past := time.Now().Add(-time.Hour)
	siteToml := filepath.Join(dir, "site.toml")
	if err := os.Chtimes(siteToml, past, past); err != nil {
		t.Fatal(err)
	}
	mark := func() {
		t.Helper()
		if err := os.WriteFile(variant, []byte("marque"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	reused := func() bool { return readFileStr(t, variant) == "marque" }

	writeJPEG(t, photo, 400, 200, color.White)
	mustBuild(t, dir)
	mark()
	mustBuild(t, dir)
	if !reused() {
		t.Error("rien n'a changé : la variante devrait être réutilisée")
	}

	// Une date ancienne ne doit pas masquer un changement de contenu.
	writeJPEG(t, photo, 400, 200, color.Black)
	if err := os.Chtimes(photo, past, past); err != nil {
		t.Fatal(err)
	}
	mustBuild(t, dir)
	if reused() {
		t.Error("image modifiée : la variante devrait être régénérée")
	}

	mark()
	future := time.Now().Add(time.Hour)
	if err := os.Chtimes(siteToml, future, future); err != nil {
		t.Fatal(err)
	}
	mustBuild(t, dir)
	if reused() {
		t.Error("site.toml modifié : la variante devrait être régénérée")
	}
}

func TestBuildKeepsOriginalNamedLikeVariant(t *testing.T) {
	dir := createFullTestSite(t)
	writeJPEG(t, filepath.Join(dir, "medias", "photo.jpg"), 400, 200, color.White)
	writeJPEG(t, filepath.Join(dir, "medias", "photo-320w.jpg"), 50, 50, color.White)
	for range 2 {
		mustBuild(t, dir)
		if got := imageWidth(t, filepath.Join(dir, "public", "medias", "photo-320w.jpg")); got != 50 {
			t.Errorf("l'original a été remplacé par une variante (largeur %d)", got)
		}
	}
}
