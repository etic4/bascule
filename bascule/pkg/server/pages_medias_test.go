package server

import (
	"bytes"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bascule/pkg/media"
)

func TestMediasPage(t *testing.T) {
	c := newAPIClient(t)
	contains(t, c.get("/admin/medias", "", 200).Body.String(), "Aucun média", `class="sidebar-sub-item active" href="/admin/medias"`)

	// Several files at once
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for name, data := range map[string][]byte{"ma photo.PNG": pngBytes(t, 40, 20), "notes <b>.txt": []byte("texte"), "casse.jpg": []byte("texte")} {
		part, err := form.CreateFormFile("file", name)
		if err != nil {
			t.Fatal(err)
		}
		part.Write(data)
	}
	form.Close()
	req := httptest.NewRequest("POST", "/admin/medias", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.AddCookie(sessionCookie(c.token))
	html := string(c.do(req, 200))
	contains(t, html, `src="/medias/ma-photo.PNG?v=`, "40&times;20", "notes-&lt;b&gt;.txt")
	if strings.Contains(html, "<html") {
		t.Error("la réponse doit être une partie de page")
	}
	// Only the image that can be read is retouched, both images are shown.
	if edit, preview := strings.Count(html, "data-edit"), strings.Count(html, "<img"); edit != 1 || preview != 2 {
		t.Errorf("%d médias modifiables, %d aperçus", edit, preview)
	}
	if list := string(c.call("GET", "/admin/medias/list", "", 200)); list != html {
		t.Errorf("liste différente :\n%s", list)
	}
	c.call("POST", "/admin/medias", "", 400)
}

// A replaced image keeps its name: its address must change to be displayed again.
func TestReplacedImageIsDisplayedAgain(t *testing.T) {
	c := newAPIClient(t)
	c.upload("photo.png", pngBytes(t, 40, 20))
	before := string(c.call("GET", "/admin/medias/list", "", 200))
	c.call("POST", "/api/medias/photo.png/edit", `{"rotate":180}`, 200)
	if after := string(c.call("GET", "/admin/medias/list", "", 200)); after == before {
		t.Error("l'adresse de l'image n'a pas changé")
	}
	if cache := c.get("/medias/photo.png", "", 200).Header().Get("Cache-Control"); cache != "no-cache" {
		t.Errorf("Cache-Control = %q", cache)
	}
}

// Pasted images often have the same name: none replaces another one.
func TestNewMediaNeverReplacesAnother(t *testing.T) {
	c := newSnapshotClient(t, snapshotTiming{quiet: never, max: never, check: never, prune: never})
	for i, want := range []string{"image.png", "image-2.png", "image-3.png"} {
		if info := c.upload("image.png", pngBytes(t, 40+i, 20)); info.Name != want || info.Width != 40+i {
			t.Errorf("image %d : %+v", i, info)
		}
	}
	for _, want := range []string{"image-edit.png", "image-edit-2.png"} {
		edited := decode[media.MediaInfo](t, c.call("POST", "/api/medias/image.png/edit", `{"rotate":90,"save_as":"image-edit.png"}`, 200))
		if edited.Name != want {
			t.Errorf("copie %q, attendu %q", edited.Name, want)
		}
	}
	if last := c.activity()[0]; last.Message != "Édition média image-edit-2.png" || last.Files[0] != "medias/image-edit-2.png" {
		t.Errorf("journal : %+v", last)
	}
	// "Replace" still does.
	if info := decode[media.MediaInfo](t, c.call("POST", "/api/medias/image.png/edit", `{"rotate":90}`, 200)); info.Name != "image.png" {
		t.Errorf("remplacement sous le nom %q", info.Name)
	}
}

func TestDeleteMediaStaysInMedias(t *testing.T) {
	c := newAPIClient(t)
	photo := filepath.Join(c.dir, "medias", "photo.jpg")
	if err := os.WriteFile(photo, []byte("jpeg"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"", ".", "..", "../site.toml", "..%2Fsite.toml", "/etc/passwd"} {
		c.call("POST", "/admin/medias/delete", "name="+name, 400)
	}
	c.readSite("site.toml")
	contains(t, string(c.call("POST", "/admin/medias/delete", "name=photo.jpg", 200)), "Aucun média")
	c.call("POST", "/admin/medias/delete", "name=photo.jpg", 404)
	if _, err := os.Stat(photo); err == nil {
		t.Error("le média existe encore")
	}
}

// A preview displays the thumbnails before the first publication.
func TestThumbnailsAreServed(t *testing.T) {
	c := newAPIClient(t)
	if err := os.WriteFile(filepath.Join(c.dir, "medias", "photo.png"), pngBytes(t, 400, 300), 0644); err != nil {
		t.Fatal(err)
	}
	c.call("GET", "/medias/photo-thumb.png", "", 200)
	c.call("GET", "/medias/photo.png", "", 200)
	c.call("GET", "/medias/absente-thumb.png", "", 404)
	c.call("GET", "/medias/..%2Fsite.toml", "", 404)
}
