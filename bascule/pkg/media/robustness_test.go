package media

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/disintegration/imaging"
)

// photo returns a JPEG of 60x40, red on the left half, as a phone writes it when
// it is held on its side: orientation tells how to turn it.
func photo(t *testing.T, orientation uint16, order binary.ByteOrder) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 60, 40))
	for x := range 60 {
		for y := range 40 {
			c := color.RGBA{255, 0, 0, 255}
			if x >= 30 {
				c = color.RGBA{0, 0, 255, 255}
			}
			img.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatal(err)
	}
	mark := "II*\x00"
	if order == binary.ByteOrder(binary.BigEndian) {
		mark = "MM\x00*"
	}
	exif := bytes.NewBufferString("Exif\x00\x00" + mark)
	for _, v := range []any{uint32(8), uint16(1), uint16(0x0112), uint16(3), uint32(1), orientation, uint16(0), uint32(0)} {
		binary.Write(exif, order, v)
	}
	var out bytes.Buffer
	out.Write(buf.Bytes()[:2])
	out.Write([]byte{0xff, 0xe1})
	binary.Write(&out, binary.BigEndian, uint16(exif.Len()+2))
	out.Write(exif.Bytes())
	out.Write(buf.Bytes()[2:])
	return out.Bytes()
}

func isRed(t *testing.T, path string, x, y int) bool {
	t.Helper()
	img, err := imaging.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	r, _, b, _ := img.At(x, y).RGBA()
	return r > b
}

// Un navigateur redresse l'original ; les variantes doivent l'être aussi.
func TestPhotosAreUpright(t *testing.T) {
	for _, order := range []binary.ByteOrder{binary.LittleEndian, binary.BigEndian} {
		root := setupTestProject(t)
		config := Config{Widths: []int{20, 50}, ThumbnailWidth: 10}
		info, err := SaveUpload(root, filepath.Join(root, "public", "medias"), "photo.jpg", bytes.NewReader(photo(t, 6, order)), config)
		if err != nil {
			t.Fatal(err)
		}
		if info.Width != 40 || info.Height != 60 {
			t.Errorf("taille = %dx%d", info.Width, info.Height)
		}
		if len(info.Variants) != 1 {
			t.Errorf("variantes = %v : l'image redressée a 40 pixels de large", info.Variants)
		}
		variant := filepath.Join(root, "public", "medias", "photo-20w.jpg")
		if !isRed(t, variant, 10, 3) || isRed(t, variant, 10, 27) {
			t.Error("la variante est couchée")
		}
		list, _ := ListMedias(root)
		if list[0].Width != 40 || list[0].Height != 60 {
			t.Errorf("ListMedias : %dx%d", list[0].Width, list[0].Height)
		}
		if name, _ := VariantOriginal(root, "photo-50w.jpg", config); name != "" {
			t.Error("photo-50w.jpg n'existe pas")
		}
		// Une retouche part de ce qui est affiché.
		if _, err := EditImage(root, filepath.Join(root, "public", "medias"), "photo.jpg", EditRequest{Crop: &CropRect{Width: 40, Height: 20}}, config); err != nil {
			t.Fatal(err)
		}
		if edited := filepath.Join(root, "medias", "photo.jpg"); !isRed(t, edited, 20, 10) {
			t.Error("la partie gardée n'est pas celle du haut")
		}
	}
}

func TestImpossibleEditsKeepTheImage(t *testing.T) {
	root := setupTestProject(t)
	path := filepath.Join(root, "medias", "a.png")
	createTestImage(t, path, 40, 30, "png")
	before, _ := os.ReadFile(path)
	out := filepath.Join(root, "public", "medias")
	for name, req := range map[string]EditRequest{
		"recadrage vide":           {Crop: &CropRect{}},
		"recadrage dehors":         {Crop: &CropRect{X: 100, Y: 100, Width: 10, Height: 10}},
		"taille nulle":             {Resize: &ResizeDims{}},
		"taille négative":          {Resize: &ResizeDims{Width: -5, Height: 10}},
		"taille démesurée":         {Resize: &ResizeDims{Width: 1000000, Height: 1000000}},
		"démesurée par la hauteur": {Resize: &ResizeDims{Height: 1000000}},
		"rotation de 45 degrés":    {Rotate: 45},
	} {
		if _, err := EditImage(root, out, "a.png", req, DefaultConfig()); err == nil {
			t.Errorf("%s : accepté", name)
		}
		if after, _ := os.ReadFile(path); !bytes.Equal(before, after) {
			t.Fatalf("%s : l'image est abîmée", name)
		}
	}
	if entries, _ := os.ReadDir(filepath.Join(root, "medias")); len(entries) != 1 {
		t.Errorf("fichiers laissés dans medias/ : %v", entries)
	}
}

func TestEdits(t *testing.T) {
	out := func(root string) string { return filepath.Join(root, "public", "medias") }
	for name, test := range map[string]struct {
		req  EditRequest
		w, h int
	}{
		"recadrer":      {EditRequest{Crop: &CropRect{X: 30, Y: 20, Width: 50, Height: 50}}, 10, 10},
		"réduire":       {EditRequest{Resize: &ResizeDims{Width: 20}}, 20, 15},
		"tourner":       {EditRequest{Rotate: 90}, 30, 40},
		"retourner":     {EditRequest{Rotate: 180, FlipH: true, FlipV: true}, 40, 30},
		"tourner à 270": {EditRequest{Rotate: 270}, 30, 40},
		"couleurs":      {EditRequest{Brightness: 10, Contrast: -10, Saturation: 20}, 40, 30},
	} {
		root := setupTestProject(t)
		createTestImage(t, filepath.Join(root, "medias", "a.png"), 40, 30, "png")
		info, err := EditImage(root, out(root), "a.png", test.req, DefaultConfig())
		if err != nil || info.Width != test.w || info.Height != test.h {
			t.Errorf("%s : %+v, %v", name, info, err)
		}
	}
}

func TestSaveAsKeepsAnImageExtension(t *testing.T) {
	root := setupTestProject(t)
	createTestImage(t, filepath.Join(root, "medias", "a.png"), 40, 30, "png")
	for saveAs, want := range map[string]string{"b": "b.png", "c.txt": "c.txt.png", "d.JPG": "d.JPG", "a.png": "a-2.png"} {
		info, err := EditImage(root, filepath.Join(root, "public", "medias"), "a.png", EditRequest{FlipH: true, SaveAs: saveAs}, DefaultConfig())
		if err != nil || info.Name != want {
			t.Errorf("%s : %+v, %v", saveAs, info, err)
		}
	}
}

// Le contenu d'un fichier correspond à son extension.
func TestGIFStaysGIF(t *testing.T) {
	root := setupTestProject(t)
	var buf bytes.Buffer
	gif.Encode(&buf, image.NewPaletted(image.Rect(0, 0, 400, 300), color.Palette{color.White, color.Black}), nil)
	if _, err := SaveUpload(root, filepath.Join(root, "public", "medias"), "anim.gif", &buf, DefaultConfig()); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"anim-320w.gif", "anim-thumb.gif"} {
		file, err := os.Open(filepath.Join(root, "public", "medias", name))
		if err != nil {
			t.Fatal(err)
		}
		if _, format, err := image.DecodeConfig(file); err != nil || format != "gif" {
			t.Errorf("%s est en %s, %v", name, format, err)
		}
		file.Close()
	}
}

func TestUploadNames(t *testing.T) {
	for name, want := range map[string]string{
		"photo d'été.jpg":  "photo-d'été.jpg",
		`C:\Images\a.png`:  "a.png",
		"../../etc/passwd": "passwd",
		"50% #1?.png":      "50-1-.png",
		"a\tb\n.png":       "a-b-.png",
		".htaccess":        "htaccess",
		"..":               "fichier",
		"":                 "fichier",
		"???":              "fichier",
		`"<img>".svg`:      "img-.svg",
	} {
		if got := SanitizeFilename(name); got != want {
			t.Errorf("%q → %q, attendu %q", name, got, want)
		}
	}
}

// Un envoi interrompu ne laisse pas un fichier incomplet dans la médiathèque.
func TestInterruptedUploadLeavesNothing(t *testing.T) {
	root := setupTestProject(t)
	if _, err := SaveUpload(root, filepath.Join(root, "public", "medias"), "a.pdf", brokenReader{}, DefaultConfig()); err == nil {
		t.Fatal("l'erreur doit être signalée")
	}
	if entries, _ := os.ReadDir(filepath.Join(root, "medias")); len(entries) != 0 {
		t.Errorf("reste : %v", entries)
	}
}

var epoch = time.Unix(0, 0)

type brokenReader struct{}

func (brokenReader) Read(p []byte) (int, error) { return 0, os.ErrDeadlineExceeded }

func TestBuildVariantsReusesPublishedOnes(t *testing.T) {
	root := setupTestProject(t)
	createTestImage(t, filepath.Join(root, "medias", "a.png"), 400, 300, "png")
	os.Mkdir(filepath.Join(root, "medias", "dossier"), 0755)
	os.WriteFile(filepath.Join(root, "medias", "note.pdf"), []byte("x"), 0644)
	first, second := filepath.Join(root, "un"), filepath.Join(root, "deux")
	if _, err := ProcessImage(root, first, "a.png", DefaultConfig()); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(first, "a-320w.png"), []byte("déjà prête"), 0644)
	os.Mkdir(second, 0755)
	if err := BuildVariants(root, second, first, epoch, DefaultConfig()); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filepath.Join(second, "a-320w.png")); string(data) != "déjà prête" {
		t.Error("la variante publiée n'est pas reprise")
	}
	// Une image modifiée est réduite à nouveau.
	createTestImage(t, filepath.Join(root, "medias", "a.png"), 500, 300, "png")
	if err := BuildVariants(root, second, first, epoch, DefaultConfig()); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filepath.Join(second, "a-320w.png")); string(data) == "déjà prête" {
		t.Error("l'ancienne variante est restée")
	}
}
