package server

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"

	"bascule/pkg/editor"
	"bascule/pkg/media"
)

// apiClient sends authenticated requests to a test server.
type apiClient struct {
	t     *testing.T
	e     *echo.Echo
	srv   *Server
	dir   string
	token string
}

func newAPIClient(t *testing.T) *apiClient {
	t.Helper()
	srv, dir := createServerWithAdmin(t)
	e := srv.NewEcho("", nil)
	return &apiClient{t: t, e: e, srv: srv, dir: dir, token: loginAndGetToken(t, srv, e)}
}

func (c *apiClient) do(req *http.Request, wantStatus int) []byte {
	c.t.Helper()
	rec := httptest.NewRecorder()
	c.e.ServeHTTP(rec, req)
	if rec.Code != wantStatus {
		c.t.Fatalf("%s %s : status = %d, attendu %d, body = %s", req.Method, req.URL, rec.Code, wantStatus, rec.Body.String())
	}
	return rec.Body.Bytes()
}

func (c *apiClient) call(method, path, body string, wantStatus int) []byte {
	c.t.Helper()
	return c.do(authedRequest(method, path, body, c.token), wantStatus)
}

func decode[T any](t *testing.T, data []byte) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatalf("JSON invalide %q : %v", data, err)
	}
	return v
}

// --- Contenu ---

func TestContentReadWrite(t *testing.T) {
	c := newAPIClient(t)

	file := decode[editor.FileContent](t, c.call("GET", "/api/content/read?path=blog/article.md", "", 200))
	if file.FrontMatter["title"] != "Article" || file.Body != "Contenu" || file.Hash == "" {
		t.Fatalf("lecture inattendue : %+v", file)
	}

	payload := func(body, hash string) string {
		return `{"path":"blog/article.md","front_matter":{"title":"Titre"},"body":"` + body + `","expected_hash":"` + hash + `"}`
	}
	saved := decode[map[string]string](t, c.call("POST", "/api/content/write", payload("Un", file.Hash), 200))

	// Le hash renvoyé permet d'enregistrer à nouveau, l'ancien est refusé.
	c.call("POST", "/api/content/write", payload("Deux", saved["hash"]), 200)
	c.call("POST", "/api/content/write", payload("Perdu", file.Hash), 409)

	file = decode[editor.FileContent](t, c.call("GET", "/api/content/read?path=blog/article.md", "", 200))
	if file.FrontMatter["title"] != "Titre" || strings.TrimSpace(file.Body) != "Deux" {
		t.Errorf("contenu enregistré inattendu : %+v", file)
	}
}

func TestContentCreateAndDelete(t *testing.T) {
	c := newAPIClient(t)

	c.call("POST", "/api/content/section", `{"slug":"docs","title":"Docs","weight":2}`, 200)
	c.call("POST", "/api/content/section", `{"slug":"guide","title":"Guide","weight":1,"parent":"docs"}`, 200)
	c.call("POST", "/api/content/page", `{"section":"docs/guide","slug":"debut","title":"Début","weight":1}`, 200)
	c.call("POST", "/api/content/page", `{"section":"docs/guide","slug":"debut","title":"Doublon","weight":1}`, 500)

	exists := func(slug string) bool {
		return decode[map[string]bool](t, c.call("GET", "/api/content/check-slug?section=docs/guide&slug="+slug, "", 200))["exists"]
	}
	if !exists("debut") || exists("autre") {
		t.Error("check-slug ne reflète pas le contenu")
	}

	c.call("DELETE", "/api/content/docs/guide/debut.md", "", 200)
	if exists("debut") {
		t.Error("la page supprimée existe encore")
	}
	c.call("DELETE", "/api/content/docs/", "", 200)
	if _, err := os.Stat(filepath.Join(c.dir, "content", "docs")); !os.IsNotExist(err) {
		t.Error("la section supprimée existe encore")
	}
	if _, err := os.Stat(filepath.Join(c.dir, "content", "blog", "article.md")); err != nil {
		t.Errorf("le reste du contenu doit être intact : %v", err)
	}
}

func TestContentRejectsInvalidRequests(t *testing.T) {
	c := newAPIClient(t)
	c.call("GET", "/api/content/read", "", 400)
	c.call("GET", "/api/content/read?path=../site.toml", "", 500)
	c.call("POST", "/api/content/write", `{`, 400)
	c.call("POST", "/api/content/write", `{"path":"../evade.md","body":"x"}`, 500)
	c.call("POST", "/api/content/section", `{`, 400)
	c.call("POST", "/api/content/page", `{`, 400)
	if _, err := os.Stat(filepath.Join(c.dir, "evade.md")); !os.IsNotExist(err) {
		t.Error("fichier écrit hors de content/")
	}
}

func TestPreviewRendersUnsavedPage(t *testing.T) {
	c := newAPIClient(t)
	if err := os.WriteFile(filepath.Join(c.dir, "templates", "page.html"), []byte(`<h1>{{ page.title }}</h1>{{ page.content|safe }}`), 0644); err != nil {
		t.Fatal(err)
	}
	html := string(c.call("POST", "/api/preview",
		`{"path":"blog/article.md","front_matter":{"title":"Brouillon"},"markdown":"du **gras**"}`, 200))
	if !strings.Contains(html, "<h1>Brouillon</h1>") || !strings.Contains(html, "<strong>gras</strong>") {
		t.Errorf("aperçu inattendu : %s", html)
	}
	saved, err := editor.ReadFile(c.dir, "blog/article.md")
	if err != nil {
		t.Fatal(err)
	}
	if saved.Body != "Contenu" {
		t.Error("l'aperçu ne doit pas enregistrer la page")
	}
	c.call("POST", "/api/preview", `{"path":"blog/absent.md","front_matter":{},"markdown":""}`, 404)
}

// Sites created before the removal of the site preview may still have a
// .preview directory, with drafts in it.
func TestSitePreviewIsNoLongerServed(t *testing.T) {
	c := newAPIClient(t)
	if err := os.MkdirAll(filepath.Join(c.dir, ".preview"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(c.dir, ".preview", "index.html"), []byte("secret"), 0644); err != nil {
		t.Fatal(err)
	}
	c.call("GET", "/_preview/", "", 404)
	c.call("GET", "/_preview/index.html", "", 404)
	c.call("POST", "/api/preview-build", "{}", 404)
}

// --- Comptes ---

func TestSetupCreatesFirstAdminOnly(t *testing.T) {
	srv := NewServer(createTestSite(t))
	c := &apiClient{t: t, e: srv.NewEcho("", nil), srv: srv}

	status := func() bool {
		return decode[map[string]bool](t, c.call("GET", "/api/setup/status", "", 200))["setup_required"]
	}
	if !status() {
		t.Fatal("un site sans compte doit demander la configuration")
	}
	c.call("POST", "/api/setup", `{"username":"","password":""}`, 400)
	rec := httptest.NewRecorder()
	c.e.ServeHTTP(rec, authedRequest("POST", "/api/setup", `{"username":"premier","password":"secret"}`, ""))
	if rec.Code != 201 {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if status() {
		t.Error("la configuration ne doit plus être demandée")
	}
	c.call("POST", "/api/setup", `{"username":"intrus","password":"secret"}`, 403)

	c.token = sessionToken(t, rec)
	me := decode[map[string]string](t, c.call("GET", "/api/me", "", 200))
	if me["username"] != "premier" || me["role"] != "admin" {
		t.Errorf("session inattendue : %v", me)
	}
	users := decode[[]map[string]string](t, c.call("GET", "/api/users", "", 200))
	if len(users) != 1 || users[0]["username"] != "premier" || users[0]["hash"] != "" {
		t.Errorf("liste des comptes inattendue : %v", users)
	}
}

func TestChangePassword(t *testing.T) {
	c := newAPIClient(t)
	c.call("PUT", "/api/me/password", `{"current_password":"password123","new_password":""}`, 400)
	c.call("PUT", "/api/me/password", `{"current_password":"faux","new_password":"nouveau"}`, 401)
	c.call("PUT", "/api/me/password", `{"current_password":"password123","new_password":"nouveau"}`, 200)
	c.call("POST", "/api/logout", "", 200)
	c.call("POST", "/api/login", `{"username":"admin","password":"password123"}`, 401)
	c.call("POST", "/api/login", `{"username":"admin","password":"nouveau"}`, 200)
}

// --- Médias ---

func pngBytes(t *testing.T, width, height int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, width, height))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func (c *apiClient) upload(name string, data []byte) media.MediaInfo {
	c.t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("file", name)
	if err != nil {
		c.t.Fatal(err)
	}
	part.Write(data)
	form.Close()

	req := httptest.NewRequest("POST", "/api/medias", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.AddCookie(sessionCookie(c.token))
	return decode[media.MediaInfo](c.t, c.do(req, 201))
}

func TestMediaLifecycle(t *testing.T) {
	c := newAPIClient(t)
	c.call("POST", "/api/medias", "", 400)

	info := c.upload("ma photo.png", pngBytes(t, 400, 200))
	if info.Name != "ma-photo.png" || info.Width != 400 || info.Height != 200 {
		t.Fatalf("média envoyé inattendu : %+v", info)
	}

	edited := decode[media.MediaInfo](t, c.call("POST", "/api/medias/ma-photo.png/edit",
		`{"crop":{"x":0,"y":0,"width":100,"height":50},"rotate":90,"save_as":"recadree.png"}`, 200))
	if edited.Name != "recadree.png" || edited.Width != 50 || edited.Height != 100 {
		t.Errorf("média édité inattendu : %+v", edited)
	}

	list := decode[[]media.MediaInfo](t, c.call("GET", "/api/medias", "", 200))
	if len(list) != 2 || list[0].Name != "ma-photo.png" || list[0].Width != 400 || list[1].Name != "recadree.png" {
		t.Errorf("l'original doit être conservé à côté de la copie : %+v", list)
	}

	c.call("DELETE", "/api/medias/ma-photo.png", "", 200)
	c.call("DELETE", "/api/medias/ma-photo.png", "", 404)
}
