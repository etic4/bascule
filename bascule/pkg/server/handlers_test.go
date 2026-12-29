package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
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

func loginAndGetToken(t *testing.T, srv *Server, e *echo.Echo) string {
	t.Helper()
	body := `{"username":"admin","password":"password123"}`
	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("login status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var resp map[string]string
	json.Unmarshal(rec.Body.Bytes(), &resp)
	return resp["token"]
}

func authedRequest(method, path string, body string, token string) *http.Request {
	var req *http.Request
	if body != "" {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	return req
}

// --- Tests ---

func TestLoginSuccess(t *testing.T) {
	srv, _ := createServerWithAdmin(t)
	e := srv.NewEcho("", nil)

	body := `{"username":"admin","password":"password123"}`
	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var resp map[string]string
	json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp["token"] == "" {
		t.Error("token should not be empty")
	}
	if resp["username"] != "admin" {
		t.Errorf("username = %q", resp["username"])
	}
	if resp["role"] != "admin" {
		t.Errorf("role = %q", resp["role"])
	}
}

func TestLoginBadPassword(t *testing.T) {
	srv, _ := createServerWithAdmin(t)
	e := srv.NewEcho("", nil)

	body := `{"username":"admin","password":"wrong"}`
	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rec.Code)
	}
}

func TestLoginUnknownUser(t *testing.T) {
	srv, _ := createServerWithAdmin(t)
	e := srv.NewEcho("", nil)

	body := `{"username":"unknown","password":"whatever"}`
	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rec.Code)
	}
}

func TestLogout(t *testing.T) {
	srv, _ := createServerWithAdmin(t)
	e := srv.NewEcho("", nil)

	token := loginAndGetToken(t, srv, e)

	req := authedRequest(http.MethodPost, "/api/logout", "", token)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("logout status = %d", rec.Code)
	}

	// Token should now be invalid
	req = authedRequest(http.MethodGet, "/api/me", "", token)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("after logout, /me status = %d, want 401", rec.Code)
	}
}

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

func TestCreateUser(t *testing.T) {
	srv, _ := createServerWithAdmin(t)
	e := srv.NewEcho("", nil)
	token := loginAndGetToken(t, srv, e)

	body := `{"username":"editor1","password":"pass123","role":"editor"}`
	req := authedRequest(http.MethodPost, "/api/users", body, token)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("status = %d, body = %s", rec.Code, rec.Body.String())
	}

	// Verify user exists
	user := srv.Users.FindUser("editor1")
	if user == nil {
		t.Error("editor1 should exist")
	}
}

func TestCreateUserEditorForbidden(t *testing.T) {
	srv, _ := createServerWithAdmin(t)
	e := srv.NewEcho("", nil)

	// Create editor user
	srv.Users.CreateUser("editor", "pass123", "editor")

	// Login as editor
	body := `{"username":"editor","password":"pass123"}`
	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	var resp map[string]string
	json.Unmarshal(rec.Body.Bytes(), &resp)
	editorToken := resp["token"]

	// Try to create user as editor
	body = `{"username":"new","password":"pass","role":"editor"}`
	req = authedRequest(http.MethodPost, "/api/users", body, editorToken)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", rec.Code)
	}
}

func TestDeleteUser(t *testing.T) {
	srv, _ := createServerWithAdmin(t)
	e := srv.NewEcho("", nil)
	token := loginAndGetToken(t, srv, e)

	// Create a user to delete
	srv.Users.CreateUser("todelete", "pass", "editor")

	req := authedRequest(http.MethodDelete, "/api/users/todelete", "", token)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, body = %s", rec.Code, rec.Body.String())
	}

	if srv.Users.FindUser("todelete") != nil {
		t.Error("user should be deleted")
	}
}

func TestDeleteSelf(t *testing.T) {
	srv, _ := createServerWithAdmin(t)
	e := srv.NewEcho("", nil)
	token := loginAndGetToken(t, srv, e)

	req := authedRequest(http.MethodDelete, "/api/users/admin", "", token)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400 (cannot delete self)", rec.Code)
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

func TestGitStatus_NoRepo(t *testing.T) {
	srv, _ := createServerWithAdmin(t)
	e := srv.NewEcho("", nil)
	token := loginAndGetToken(t, srv, e)

	req := authedRequest(http.MethodGet, "/api/git/status", "", token)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var resp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if enabled, _ := resp["enabled"].(bool); enabled {
		t.Errorf("enabled should be false on non-git site, got %+v", resp)
	}
}

func TestGitStatus_WithRepo(t *testing.T) {
	srv, dir := createServerWithAdmin(t)

	// Init a git repo on the test site.
	runGit := func(args ...string) {
		t.Helper()
		full := append([]string{"-C", dir}, args...)
		if out, err := exec.Command("git", full...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	runGit("init")
	runGit("config", "user.email", "test@test.com")
	runGit("config", "user.name", "Test")
	runGit("add", ".")
	runGit("commit", "-m", "initial")

	// Recreate server so it picks up the fresh git repo.
	srv = NewServer(dir)
	srv.InitSchema()
	srv.Users.CreateUser("admin2", "password123", "admin")
	e := srv.NewEcho("", nil)

	body := `{"username":"admin2","password":"password123"}`
	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	var loginResp map[string]string
	json.Unmarshal(rec.Body.Bytes(), &loginResp)
	token := loginResp["token"]

	req = authedRequest(http.MethodGet, "/api/git/status", "", token)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var resp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if enabled, _ := resp["enabled"].(bool); !enabled {
		t.Errorf("enabled should be true, got %+v", resp)
	}
	if hasRemote, _ := resp["hasRemote"].(bool); hasRemote {
		t.Errorf("hasRemote should be false (no remote configured), got %+v", resp)
	}
	if _, ok := resp["lastCommitAt"]; !ok {
		t.Errorf("lastCommitAt should be set")
	}
}

func TestLoginLocked_WhenSessionAlreadyActive(t *testing.T) {
	srv, _ := createServerWithAdmin(t)
	e := srv.NewEcho("", nil)

	// First login succeeds.
	firstToken := loginAndGetToken(t, srv, e)
	if firstToken == "" {
		t.Fatal("expected first login to succeed")
	}

	// Second login attempt (same user) must be rejected with 423.
	body := `{"username":"admin","password":"password123"}`
	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusLocked {
		t.Fatalf("status = %d, want 423; body = %s", rec.Code, rec.Body.String())
	}

	var resp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp["error"] != "session_occupee" {
		t.Errorf("error = %v, want session_occupee", resp["error"])
	}
	if resp["user"] != "admin" {
		t.Errorf("user = %v, want admin", resp["user"])
	}
	if _, ok := resp["since"].(string); !ok {
		t.Errorf("since missing or not a string: %v", resp["since"])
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
	body := `{"username":"admin","password":"password123"}`
	var wg sync.WaitGroup
	var ok, locked int32
	start := make(chan struct{})

	for i := 0; i < N; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)
			switch rec.Code {
			case http.StatusOK:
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

	body := `{"username":"admin","password":"password123"}`
	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (lock released by expiry); body = %s", rec.Code, rec.Body.String())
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

	body := `{"username":"admin","password":"wrong"}`

	// Make 5 attempts (rate limit is 5/min)
	for i := 0; i < 5; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
	}

	// 6th attempt should be rate limited
	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusTooManyRequests {
		t.Errorf("status = %d, want 429", rec.Code)
	}
}
