package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestSpaRouteServesIndex(t *testing.T) {
	fsys := fstest.MapFS{
		"index.html":       {Data: []byte("<html>SPA</html>")},
		"assets/style.css": {Data: []byte("body{}")},
	}

	srv, _ := createServerWithAdmin(t)
	e := srv.NewEcho("", fsys)
	token := loginAndGetToken(t, srv, e)

	// Request / -> should serve index.html
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("/ status = %d, want 200", rec.Code)
	}
	if body := rec.Body.String(); body != "<html>SPA</html>" {
		t.Errorf("/ body = %q", body)
	}
}

func TestSpaRouteServesAsset(t *testing.T) {
	fsys := fstest.MapFS{
		"index.html":       {Data: []byte("<html>SPA</html>")},
		"assets/style.css": {Data: []byte("body{}")},
	}

	srv, _ := createServerWithAdmin(t)
	e := srv.NewEcho("", fsys)

	req := httptest.NewRequest(http.MethodGet, "/assets/style.css", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("/assets/style.css status = %d", rec.Code)
	}
}

func TestSpaRouteFallback(t *testing.T) {
	fsys := fstest.MapFS{
		"index.html": {Data: []byte("<html>SPA</html>")},
	}

	srv, _ := createServerWithAdmin(t)
	e := srv.NewEcho("", fsys)

	// Unknown path -> should fallback to index.html
	req := httptest.NewRequest(http.MethodGet, "/some/route", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("/some/route status = %d, want 200", rec.Code)
	}
}

func TestSpaRouteAPIPassthrough(t *testing.T) {
	fsys := fstest.MapFS{
		"index.html": {Data: []byte("<html>SPA</html>")},
	}

	srv, _ := createServerWithAdmin(t)
	e := srv.NewEcho("", fsys)

	// API route should NOT be intercepted by SPA catch-all
	req := httptest.NewRequest(http.MethodGet, "/api/content", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	// Should get 401 (not authed), not the SPA HTML
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("/api/content status = %d, want 401", rec.Code)
	}
}

func TestSpaRouteStaticPassthrough(t *testing.T) {
	// Verify that project static routes (/css/*) take priority over the SPA catch-all
	srv, _ := createServerWithAdmin(t)

	// Create a temp CSS dir with a file
	cssDir := filepath.Join(srv.ProjectRoot, "css")
	os.MkdirAll(cssDir, 0755)
	os.WriteFile(filepath.Join(cssDir, "style.css"), []byte("h1{color:red}"), 0644)

	fsys := fstest.MapFS{
		"index.html": {Data: []byte("<html>SPA</html>")},
	}
	e := srv.NewEcho("", fsys)

	req := httptest.NewRequest(http.MethodGet, "/css/style.css", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("/css/style.css status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if body != "h1{color:red}" {
		t.Errorf("/css/style.css body = %q, want project CSS not SPA fallback", body)
	}
}
