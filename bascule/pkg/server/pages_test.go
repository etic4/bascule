package server

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// get asks for a page of the admin, with cookies besides the session.
func (c *apiClient) get(path, cookies string, wantStatus int) *httptest.ResponseRecorder {
	c.t.Helper()
	req := authedRequest("GET", path, "", c.token)
	if cookies != "" {
		req.Header.Set("Cookie", req.Header.Get("Cookie")+"; "+cookies)
	}
	rec := httptest.NewRecorder()
	c.e.ServeHTTP(rec, req)
	if rec.Code != wantStatus {
		c.t.Fatalf("GET %s : status = %d, attendu %d, body = %s", path, rec.Code, wantStatus, rec.Body.String())
	}
	return rec
}

func contains(t *testing.T, html string, wanted ...string) {
	t.Helper()
	for _, want := range wanted {
		if !strings.Contains(html, want) {
			t.Errorf("%q absent de la page :\n%s", want, html)
		}
	}
}

func (c *apiClient) writePage(path, text string) {
	c.t.Helper()
	path = filepath.Join(c.dir, "content", path)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		c.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0644); err != nil {
		c.t.Fatal(err)
	}
}

func TestPagesRequireSession(t *testing.T) {
	c := newSnapshotClient(t, manualTiming)
	c.get("/admin/", "", 200)

	anonymous := *c
	anonymous.token = "invalide"
	if to := anonymous.get("/admin/", "", 303).Header().Get("Location"); to != "/" {
		t.Errorf("redirection vers %q", to)
	}
	anonymous.get("/admin/snapshot-status", "", 401)
	anonymous.call("POST", "/admin/snapshots", "", 401)
	c.get("/admin/inconnue", "", 404)
}

func TestPagesClosedWithoutAccount(t *testing.T) {
	srv := NewServer(createTestSite(t))
	c := &apiClient{t: t, e: srv.NewEcho("", nil), srv: srv}
	c.get("/admin/", "", 303)
}

func TestPageExtendsSession(t *testing.T) {
	c := newAPIClient(t)
	session := c.srv.Sessions.Validate(c.token)
	session.ExpiresAt = time.Now().Add(time.Second)
	c.get("/admin/", "", 200)
	if left := time.Until(session.ExpiresAt); left < time.Minute {
		t.Errorf("la session expire dans %v", left)
	}
}

func TestPageLogout(t *testing.T) {
	c := newAPIClient(t)
	c.call("POST", "/admin/logout", "", 303)
	c.get("/admin/", "", 303)
}

func TestPageLanguageAndTheme(t *testing.T) {
	c := newSnapshotClient(t, manualTiming)
	contains(t, c.get("/admin/", "", 200).Body.String(),
		`<html lang="fr" class="theme-bascule" style="--accent:#C2185B;`, "Préférences")
	contains(t, c.get("/admin/", "bascule_lang=en; bascule_theme=shadcn; bascule_accent_shadcn=%23336699", 200).Body.String(),
		`<html lang="en" class="theme-shadcn" style="--accent:#336699;`, "Preferences")
}

func TestDashboard(t *testing.T) {
	c := newSnapshotClient(t, manualTiming)
	c.writePage("blog/titre.md", "+++\ntitle = \"<script>alert(1)</script>\"\n+++\n")
	c.save("un")
	c.snapshot("", 201)
	html := c.get("/admin/", "", 200).Body.String()
	contains(t, html, `&lt;script&gt;alert(1)`, `class="activity-message"`, "par admin · ", "Dernier snapshot : à l&#39;instant",
		`href="/?edit=blog%2Farticle.md"`)
	if strings.Contains(html, "<script>alert") {
		t.Error("le titre d'une page doit être échappé")
	}
}

func TestSidebarEntriesByRole(t *testing.T) {
	c := newSnapshotClient(t, manualTiming)
	contains(t, c.get("/admin/", "", 200).Body.String(), "Utilisateurs")
	if html := c.asEditor().get("/admin/", "", 200).Body.String(); strings.Contains(html, "Utilisateurs") {
		t.Error("un éditeur ne gère pas les comptes")
	}
}

func TestContentTree(t *testing.T) {
	c := newAPIClient(t)
	c.writePage("_index.md", "+++\ntitle = \"Accueil\"\n+++\n")
	c.writePage("blog/brouillon.md", "+++\ntitle = \"Idée\"\ndraft = true\n+++\n")
	c.writePage("blog/2026/_index.md", "+++\ntitle = \"Année\"\n+++\n")
	c.writePage("blog/2026/mars.md", "Sans titre")
	c.call("POST", "/api/build", "", 200)
	future := time.Now().Add(time.Hour)
	for _, path := range []string{"_index.md", "blog/article.md", "blog/brouillon.md", "blog/2026/_index.md", "blog/2026/mars.md"} {
		if err := os.Chtimes(filepath.Join(c.dir, "content", path), future, future); err != nil {
			t.Fatal(err)
		}
	}

	tree, err := c.srv.contentTree("blog/2026/mars.md")
	if err != nil {
		t.Fatal(err)
	}
	home, blog := tree[0], tree[1]
	if !home.Home || home.Path != "_index.md" || home.Pending != 1 || home.Active {
		t.Errorf("accueil : %+v", home)
	}
	if blog.Key != "blog" || blog.Path != "blog/_index.md" || blog.Count != 2 || blog.Pending != 3 || !blog.Active {
		t.Errorf("section : %+v", blog)
	}
	year := blog.Sections[0]
	if year.Key != "blog/2026" || year.Path != "blog/2026/_index.md" || year.Count != 1 || year.Pending != 2 || !year.Active {
		t.Errorf("sous-section : %+v", year)
	}
	if page := year.Pages[0]; page.Title != "mars" || page.Pending != 1 || !page.Active {
		t.Errorf("page : %+v", page)
	}
}

func TestSnapshotStatusPart(t *testing.T) {
	c := newSnapshotClient(t, manualTiming)
	c.save("un")
	contains(t, string(c.call("POST", "/admin/snapshots", "", 200)), "Snapshot enregistré", `class="sidebar-snapshot"`)
	contains(t, string(c.call("POST", "/admin/snapshots", "", 200)), "Rien de nouveau")
	html := string(c.call("GET", "/admin/snapshot-status", "", 200))
	contains(t, html, "Dernier snapshot")
	if strings.Contains(html, "<html") || strings.Contains(html, "Rien de nouveau") {
		t.Errorf("partie inattendue : %s", html)
	}

	without := newAPIClient(t)
	contains(t, string(without.call("POST", "/admin/snapshots", "", 200)), "Historique indisponible")
	contains(t, without.get("/admin/", "", 200).Body.String(), "Historique indisponible")
}

func TestStaticFilesAreRevalidated(t *testing.T) {
	c := newAPIClient(t)
	rec := c.get("/admin/static/app.css", "", 200)
	etag := rec.Header().Get("ETag")
	if etag == "" || rec.Header().Get("Cache-Control") != "no-cache" || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/css") {
		t.Fatalf("en-têtes : %v", rec.Header())
	}
	req := authedRequest("GET", "/admin/static/app.css", "", "")
	req.Header.Set("If-None-Match", etag)
	c.do(req, 304)
	c.get("/admin/static/absent.css", "", 404)
	c.get("/admin/static/../icons.json", "", 404)
	c.get("/admin/static/%2e%2e/icons.json", "", 404)
}
