package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"

	"bascule/pkg/auth"
)

func TestMain(m *testing.M) {
	auth.BcryptCost = bcrypt.MinCost
	os.Exit(m.Run())
}

func createTestSite(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	os.WriteFile(filepath.Join(dir, "site.toml"), []byte(`
title = "Test"
base_url = "https://test.fr"
`), 0644)

	contentDir := filepath.Join(dir, "content", "blog")
	os.MkdirAll(contentDir, 0755)
	os.WriteFile(filepath.Join(contentDir, "_index.md"), []byte("+++\ntitle = \"Blog\"\nweight = 1\n+++\n"), 0644)
	os.WriteFile(filepath.Join(contentDir, "article.md"), []byte("+++\ntitle = \"Article\"\nweight = 1\n+++\nContenu"), 0644)

	tmplDir := filepath.Join(dir, "templates")
	os.MkdirAll(tmplDir, 0755)
	os.WriteFile(filepath.Join(tmplDir, "base.html"), []byte("<!DOCTYPE html><html><body>{% block content %}{% endblock %}</body></html>"), 0644)
	os.WriteFile(filepath.Join(tmplDir, "index.html"), []byte(`{% extends "base.html" %}{% block content %}{{ site.title }}{% endblock %}`), 0644)
	os.WriteFile(filepath.Join(tmplDir, "section.html"), []byte(`{% extends "base.html" %}{% block content %}{{ section.title }}{% endblock %}`), 0644)
	os.WriteFile(filepath.Join(tmplDir, "page.html"), []byte(`{% extends "base.html" %}{% block content %}{{ page.title }}{% endblock %}`), 0644)

	return dir
}

func createServerWithAdmin(t *testing.T) (*Server, string) {
	t.Helper()
	dir := createTestSite(t)
	srv := NewServer(dir)
	srv.InitSchema()

	// Create admin user
	srv.Users.CreateUser("admin", "password123", "admin")

	return srv, dir
}

const loginBody = "username=admin&password=password123"

func loginAndGetToken(t *testing.T, srv *Server, e *echo.Echo) string {
	t.Helper()
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, authedRequest(http.MethodPost, "/admin/login", loginBody, ""))
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("login status = %d, body = %s", rec.Code, rec.Body.String())
	}
	return sessionToken(t, rec)
}

// sessionToken returns the token of the session cookie set by a response.
func sessionToken(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	for _, cookie := range rec.Result().Cookies() {
		if cookie.Name == "bascule_session" && cookie.Value != "" {
			return cookie.Value
		}
	}
	t.Fatalf("aucun cookie de session : %v", rec.Header())
	return ""
}

func sessionCookie(token string) *http.Cookie {
	return &http.Cookie{Name: "bascule_session", Value: token}
}

func authedRequest(method, path string, body string, token string) *http.Request {
	var req *http.Request
	if body != "" {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
		contentType := "application/x-www-form-urlencoded"
		if strings.HasPrefix(body, "{") {
			contentType = "application/json"
		}
		req.Header.Set("Content-Type", contentType)
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	req.AddCookie(sessionCookie(token))
	return req
}

// --- Tests ---

func TestMe(t *testing.T) {
	srv, _ := createServerWithAdmin(t)
	e := srv.NewEcho("", nil)
	token := loginAndGetToken(t, srv, e)

	req := authedRequest(http.MethodGet, "/api/me", "", token)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}

	var resp map[string]string
	json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp["username"] != "admin" {
		t.Errorf("username = %q", resp["username"])
	}
}

func TestProtectedRouteWithoutAuth(t *testing.T) {
	srv, _ := createServerWithAdmin(t)
	e := srv.NewEcho("", nil)

	req := httptest.NewRequest(http.MethodGet, "/api/content", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rec.Code)
	}
}

func TestListContentAuthed(t *testing.T) {
	srv, _ := createServerWithAdmin(t)
	e := srv.NewEcho("", nil)
	token := loginAndGetToken(t, srv, e)

	req := authedRequest(http.MethodGet, "/api/content", "", token)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestSiteInfo(t *testing.T) {
	srv, _ := createServerWithAdmin(t)
	e := srv.NewEcho("", nil)
	token := loginAndGetToken(t, srv, e)

	req := authedRequest(http.MethodGet, "/api/site-info", "", token)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d", rec.Code)
	}
}

func TestBuild(t *testing.T) {
	srv, _ := createServerWithAdmin(t)
	e := srv.NewEcho("", nil)
	token := loginAndGetToken(t, srv, e)

	req := authedRequest(http.MethodPost, "/api/build", "", token)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestLogin_Concurrent_OnlyOneSucceeds(t *testing.T) {
	// Ne pas t.Parallel() : t.Setenv l'interdit.
	// Rate limit élevé pour laisser passer N logins ; barrier + N grand pour
	// maximiser la probabilité que plusieurs goroutines soient entre
	// HasAnyActiveSession et Create au même instant (fenêtre de ~µs).
	t.Setenv("BASCULE_LOGIN_RATE_LIMIT", "100000") // lu dans NewServer
	srv, _ := createServerWithAdmin(t)
	t.Cleanup(func() { srv.Sessions.Close() })
	e := srv.NewEcho("", nil)

	const N = 500
	var wg sync.WaitGroup
	var ok, locked int32
	start := make(chan struct{})

	for i := 0; i < N; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			req := authedRequest(http.MethodPost, "/admin/login", loginBody, "")
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)
			switch rec.Code {
			case http.StatusSeeOther:
				atomic.AddInt32(&ok, 1)
			case http.StatusLocked:
				atomic.AddInt32(&locked, 1)
			}
		}()
	}
	close(start)
	wg.Wait()

	if ok != 1 {
		t.Errorf("want exactly 1 OK, got %d; locked=%d (total=%d)", ok, locked, ok+locked)
	}
	if ok+locked != N {
		t.Errorf("status inattendus : ok=%d locked=%d total=%d (want %d)", ok, locked, ok+locked, N)
	}
}

func TestLogin_SucceedsAfterPreviousSessionExpired(t *testing.T) {
	srv, _ := createServerWithAdmin(t)
	srv.Sessions.Close()
	srv.Sessions = auth.NewSessionStore(10 * time.Millisecond)
	t.Cleanup(func() { srv.Sessions.Close() })
	e := srv.NewEcho("", nil)

	if tok := loginAndGetToken(t, srv, e); tok == "" {
		t.Fatal("expected first login to succeed")
	}
	time.Sleep(30 * time.Millisecond)

	req := authedRequest(http.MethodPost, "/admin/login", loginBody, "")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303 (lock released by expiry); body = %s", rec.Code, rec.Body.String())
	}
}

func TestPing_Refreshes(t *testing.T) {
	srv, _ := createServerWithAdmin(t)
	e := srv.NewEcho("", nil)

	token := loginAndGetToken(t, srv, e)

	sess := srv.Sessions.Validate(token)
	if sess == nil {
		t.Fatal("expected valid session after login")
	}
	before := sess.ExpiresAt

	// Sleep explicite pour garantir que `now` côté serveur dépasse `before`
	// indépendamment de la granularité de l'horloge ou du coût HTTP.
	time.Sleep(1 * time.Millisecond)

	req := authedRequest(http.MethodPost, "/api/ping", "", token)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("ping status = %d, want 204; body = %s", rec.Code, rec.Body.String())
	}

	after := srv.Sessions.Validate(token).ExpiresAt
	if !after.After(before) {
		t.Errorf("ping should have pushed ExpiresAt forward: before=%v after=%v", before, after)
	}
}

func TestPing_Unauthorized(t *testing.T) {
	srv, _ := createServerWithAdmin(t)
	e := srv.NewEcho("", nil)

	// No login: missing token → RequireAuth rejects before HandlePing runs.
	req := httptest.NewRequest(http.MethodPost, "/api/ping", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestRateLimitOnLogin(t *testing.T) {
	srv, _ := createServerWithAdmin(t)
	e := srv.NewEcho("", nil)

	// Make 5 attempts (rate limit is 5/min)
	for i := 0; i < 5; i++ {
		req := authedRequest(http.MethodPost, "/admin/login", "username=admin&password=faux", "")
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
	}

	// 6th attempt should be rate limited
	req := authedRequest(http.MethodPost, "/admin/login", "username=admin&password=faux", "")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusTooManyRequests {
		t.Errorf("status = %d, want 429", rec.Code)
	}
}
