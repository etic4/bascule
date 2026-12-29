package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
)

// fetchPublishStatus hits GET /api/publish-status and returns the parsed JSON.
// Reuses an existing echo + token to avoid tripping the single-session lock.
func fetchPublishStatus(t *testing.T, srv *Server, e *echo.Echo, token string) map[string]any {
	t.Helper()
	req := authedRequest(http.MethodGet, "/api/publish-status", "", token)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var resp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return resp
}

func TestPublishStatus_RequiresAuth(t *testing.T) {
	srv, _ := createServerWithAdmin(t)
	e := srv.NewEcho("", nil)

	req := httptest.NewRequest(http.MethodGet, "/api/publish-status", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rec.Code)
	}
}

func TestPublishStatus_NeverPublished(t *testing.T) {
	srv, dir := createServerWithAdmin(t)

	// Ensure public/ does not exist.
	os.RemoveAll(filepath.Join(dir, "public"))

	e := srv.NewEcho("", nil)
	token := loginAndGetToken(t, srv, e)
	resp := fetchPublishStatus(t, srv, e, token)

	if resp["last_publish_at"] != nil {
		t.Errorf("last_publish_at = %v, want nil", resp["last_publish_at"])
	}
	// content/blog/_index.md + content/blog/article.md → both pending.
	count, _ := resp["pending_count"].(float64)
	if int(count) != 2 {
		t.Errorf("pending_count = %v, want 2", count)
	}
	paths, _ := resp["pending_paths"].([]any)
	if len(paths) != 2 {
		t.Errorf("len(pending_paths) = %d, want 2", len(paths))
	}
}

func TestPublishStatus_UpToDate(t *testing.T) {
	srv, dir := createServerWithAdmin(t)

	// Force content mtimes to the past.
	past := time.Now().Add(-2 * time.Hour)
	for _, rel := range []string{"content/blog/_index.md", "content/blog/article.md"} {
		if err := os.Chtimes(filepath.Join(dir, rel), past, past); err != nil {
			t.Fatalf("chtimes: %v", err)
		}
	}
	// Build the site, then bump public/ HTML mtimes into the future
	// so last_publish_at > content mtimes.
	e := srv.NewEcho("", nil)
	token := loginAndGetToken(t, srv, e)
	req := authedRequest(http.MethodPost, "/api/build", "", token)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("build failed: %s", rec.Body.String())
	}

	future := time.Now().Add(time.Hour)
	filepath.Walk(filepath.Join(dir, "public"), func(p string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			os.Chtimes(p, future, future)
		}
		return nil
	})

	resp := fetchPublishStatus(t, srv, e, token)
	if resp["last_publish_at"] == nil {
		t.Errorf("last_publish_at is nil, want a timestamp")
	}
	count, _ := resp["pending_count"].(float64)
	if int(count) != 0 {
		t.Errorf("pending_count = %v, want 0", count)
	}
}

func TestPublishStatus_PageModifiedSincePublish(t *testing.T) {
	srv, dir := createServerWithAdmin(t)

	// Build first.
	e := srv.NewEcho("", nil)
	token := loginAndGetToken(t, srv, e)
	req := authedRequest(http.MethodPost, "/api/build", "", token)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("build failed: %s", rec.Body.String())
	}

	// Bump the article's mtime forward to simulate a post-publish save.
	articlePath := filepath.Join(dir, "content", "blog", "article.md")
	future := time.Now().Add(time.Hour)
	if err := os.Chtimes(articlePath, future, future); err != nil {
		t.Fatalf("chtimes: %v", err)
	}

	resp := fetchPublishStatus(t, srv, e, token)
	count, _ := resp["pending_count"].(float64)
	if int(count) != 1 {
		t.Errorf("pending_count = %v, want 1", count)
	}
	paths, _ := resp["pending_paths"].([]any)
	if len(paths) != 1 {
		t.Fatalf("len(pending_paths) = %d, want 1", len(paths))
	}
	entry, _ := paths[0].(map[string]any)
	if p, _ := entry["path"].(string); p != "blog/article.md" {
		t.Errorf("pending path = %q, want blog/article.md", p)
	}
}

func TestPublishStatus_DraftsExcluded(t *testing.T) {
	srv, dir := createServerWithAdmin(t)

	// Write a new draft page that is younger than the build.
	draftPath := filepath.Join(dir, "content", "blog", "secret.md")
	if err := os.WriteFile(draftPath, []byte("+++\ntitle = \"Secret\"\ndraft = true\n+++\nCaché."), 0644); err != nil {
		t.Fatalf("write draft: %v", err)
	}

	// Build so last_publish_at is set.
	e := srv.NewEcho("", nil)
	token := loginAndGetToken(t, srv, e)
	req := authedRequest(http.MethodPost, "/api/build", "", token)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("build failed: %s", rec.Body.String())
	}

	// Touch the draft so its mtime > last_publish_at.
	future := time.Now().Add(time.Hour)
	if err := os.Chtimes(draftPath, future, future); err != nil {
		t.Fatalf("chtimes: %v", err)
	}

	resp := fetchPublishStatus(t, srv, e, token)
	// Only the draft was modified; since drafts are excluded, pending_count
	// should stay at 0.
	count, _ := resp["pending_count"].(float64)
	if int(count) != 0 {
		t.Errorf("pending_count = %v, want 0 (draft excluded)", count)
	}

	// Sanity check: modifying a non-draft bumps the count.
	nonDraft := filepath.Join(dir, "content", "blog", "article.md")
	if err := os.Chtimes(nonDraft, future, future); err != nil {
		t.Fatalf("chtimes: %v", err)
	}
	resp = fetchPublishStatus(t, srv, e, token)
	count, _ = resp["pending_count"].(float64)
	if int(count) != 1 {
		t.Errorf("pending_count after non-draft touch = %v, want 1", count)
	}
}

func TestPublishStatus_LastPublishIsMaxHTMLMtime(t *testing.T) {
	srv, dir := createServerWithAdmin(t)

	e := srv.NewEcho("", nil)
	token := loginAndGetToken(t, srv, e)
	req := authedRequest(http.MethodPost, "/api/build", "", token)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("build failed: %s", rec.Body.String())
	}

	// Set a known, unambiguous future mtime on one HTML file and a past
	// mtime on all the others. The handler must pick the latest.
	past := time.Now().Add(-3 * time.Hour)
	filepath.Walk(filepath.Join(dir, "public"), func(p string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() && filepath.Ext(p) == ".html" {
			os.Chtimes(p, past, past)
		}
		return nil
	})
	target := filepath.Join(dir, "public", "index.html")
	marker := time.Now().Add(time.Hour).Truncate(time.Second)
	if err := os.Chtimes(target, marker, marker); err != nil {
		t.Fatalf("chtimes: %v", err)
	}

	resp := fetchPublishStatus(t, srv, e, token)
	got, _ := resp["last_publish_at"].(string)
	if got == "" {
		t.Fatalf("last_publish_at missing")
	}
	parsed, err := time.Parse(time.RFC3339, got)
	if err != nil {
		t.Fatalf("parse last_publish_at %q: %v", got, err)
	}
	if !parsed.Equal(marker.UTC()) {
		t.Errorf("last_publish_at = %s, want %s (max HTML mtime)", parsed, marker.UTC())
	}
}
