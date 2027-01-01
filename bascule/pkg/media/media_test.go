package media

import (
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func createTestImage(t *testing.T, path string, width, height int, format string) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	// Fill with a solid color
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{R: 200, G: 100, B: 50, A: 255})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	switch format {
	case "png":
		png.Encode(f, img)
	default:
		jpeg.Encode(f, img, &jpeg.Options{Quality: 85})
	}
}

func setupTestProject(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "medias"), 0755)
	os.MkdirAll(filepath.Join(dir, "public", "medias"), 0755)
	return dir
}

func TestSaveUpload(t *testing.T) {
	dir := setupTestProject(t)

	// Create a test image to "upload"
	tmpImg := filepath.Join(t.TempDir(), "test.jpg")
	createTestImage(t, tmpImg, 1200, 800, "jpeg")

	f, err := os.Open(tmpImg)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	config := DefaultConfig()
	info, err := SaveUpload(dir, filepath.Join(dir, "public", "medias"), "test.jpg", f, config)
	if err != nil {
		t.Fatalf("SaveUpload: %v", err)
	}

	if info.Name != "test.jpg" {
		t.Errorf("name = %q, want test.jpg", info.Name)
	}
	if info.URL != "/medias/test.jpg" {
		t.Errorf("url = %q", info.URL)
	}

	// Check original was saved
	if _, err := os.Stat(filepath.Join(dir, "medias", "test.jpg")); err != nil {
		t.Error("original not saved")
	}

	// Check variants were generated
	if len(info.Variants) == 0 {
		t.Error("no variants generated")
	}

	// Check thumbnail
	if info.Thumbnail == "" {
		t.Error("no thumbnail")
	}
	thumbPath := filepath.Join(dir, "public", "medias", "test-thumb.jpg")
	if _, err := os.Stat(thumbPath); err != nil {
		t.Errorf("thumbnail file not found: %s", thumbPath)
	}
}

func TestProcessImage(t *testing.T) {
	dir := setupTestProject(t)
	imgPath := filepath.Join(dir, "medias", "photo.jpg")
	createTestImage(t, imgPath, 2000, 1500, "jpeg")

	config := DefaultConfig()
	info, err := ProcessImage(dir, filepath.Join(dir, "public", "medias"), "photo.jpg", config)
	if err != nil {
		t.Fatalf("ProcessImage: %v", err)
	}

	if info.Width != 2000 || info.Height != 1500 {
		t.Errorf("dimensions = %dx%d, want 2000x1500", info.Width, info.Height)
	}

	// Should have variants for 320, 640, 1024 (all < 2000)
	expectedWidths := []string{"320", "640", "1024"}
	for _, w := range expectedWidths {
		if _, ok := info.Variants[w]; !ok {
			t.Errorf("missing variant %sw", w)
		}
	}
}

func TestProcessImagePNG(t *testing.T) {
	dir := setupTestProject(t)
	imgPath := filepath.Join(dir, "medias", "logo.png")
	createTestImage(t, imgPath, 800, 600, "png")

	config := DefaultConfig()
	info, err := ProcessImage(dir, filepath.Join(dir, "public", "medias"), "logo.png", config)
	if err != nil {
		t.Fatalf("ProcessImage PNG: %v", err)
	}

	// 800px wide, only 320 and 640 variants (not 1024, would be upscale)
	if _, ok := info.Variants["1024"]; ok {
		t.Error("should not upscale to 1024")
	}
	if _, ok := info.Variants["320"]; !ok {
		t.Error("missing 320w variant")
	}
	if _, ok := info.Variants["640"]; !ok {
		t.Error("missing 640w variant")
	}
}

func TestReduceOriginal(t *testing.T) {
	dir := setupTestProject(t)
	imgPath := filepath.Join(dir, "medias", "big.jpg")
	createTestImage(t, imgPath, 4000, 3000, "jpeg")

	f, err := os.Open(imgPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	config := DefaultConfig()
	config.MaxOriginalWidth = 2000

	info, err := SaveUpload(dir, filepath.Join(dir, "public", "medias"), "big.jpg", f, config)
	if err != nil {
		t.Fatalf("SaveUpload: %v", err)
	}

	// Original should have been reduced
	if info.Width > 2000 {
		t.Errorf("width should be <= 2000, got %d", info.Width)
	}
}

func TestListMedias(t *testing.T) {
	dir := setupTestProject(t)

	// Create some test files
	os.WriteFile(filepath.Join(dir, "medias", "a.jpg"), []byte("fake"), 0644)
	os.WriteFile(filepath.Join(dir, "medias", "b.png"), []byte("fake"), 0644)

	medias, err := ListMedias(dir)
	if err != nil {
		t.Fatalf("ListMedias: %v", err)
	}

	if len(medias) != 2 {
		t.Fatalf("expected 2 medias, got %d", len(medias))
	}

	// Sorted alphabetically
	if medias[0].Name != "a.jpg" {
		t.Errorf("first = %q, want a.jpg", medias[0].Name)
	}
	if medias[1].Name != "b.png" {
		t.Errorf("second = %q, want b.png", medias[1].Name)
	}
}

func TestListMediasEmpty(t *testing.T) {
	dir := t.TempDir()
	medias, err := ListMedias(dir)
	if err != nil {
		t.Fatalf("ListMedias: %v", err)
	}
	if len(medias) != 0 {
		t.Errorf("expected 0 medias, got %d", len(medias))
	}
}

func TestSanitizeFilename(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"photo.jpg", "photo.jpg"},
		{"my photo.jpg", "my-photo.jpg"},
		{"../evil.jpg", "evil.jpg"},
		{"/etc/passwd", "passwd"},
	}
	for _, tt := range tests {
		got := SanitizeFilename(tt.input)
		if got != tt.expected {
			t.Errorf("sanitize(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestVariantIsGeneratedOnDemand(t *testing.T) {
	dir := setupTestProject(t)
	createTestImage(t, filepath.Join(dir, "medias", "photo.JPG"), 800, 600, "jpeg")
	published := filepath.Join(dir, "public", "medias")
	get := func(name string, configTime time.Time) string {
		t.Helper()
		path, err := Variant(dir, published, name, configTime, DefaultConfig())
		if err != nil {
			t.Fatal(err)
		}
		return path
	}
	for _, name := range []string{"photo-thumb.jpg", "photo-320w.jpg"} {
		if path := get(name, time.Time{}); path != filepath.Join(published, name) {
			t.Errorf("%s : %q", name, path)
		} else if _, err := os.Stat(path); err != nil {
			t.Error(err)
		}
	}
	for _, name := range []string{"photo-1024w.jpg", "photo-autre.jpg", "absente-thumb.jpg", "photo.JPG"} {
		if path := get(name, time.Time{}); path != "" {
			t.Errorf("%s ne correspond à aucune variante : %q", name, path)
		}
	}

	thumb := filepath.Join(published, "photo-thumb.jpg")
	old := time.Now().Add(-time.Hour)
	os.Chtimes(thumb, old, old)
	os.Chtimes(filepath.Join(dir, "medias", "photo.JPG"), old.Add(-time.Hour), old.Add(-time.Hour))
	modified := func() time.Time { info, _ := os.Stat(thumb); return info.ModTime() }
	if get("photo-thumb.jpg", time.Time{}); !modified().Equal(old) {
		t.Error("une miniature à jour ne doit pas être refaite")
	}
	if get("photo-thumb.jpg", old.Add(time.Minute)); modified().Equal(old) {
		t.Error("un changement des réglages doit refaire la miniature")
	}
}
