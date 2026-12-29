package ui

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFromDirReadsFilesAgain(t *testing.T) {
	dir := t.TempDir()
	if err := os.CopyFS(dir, embedded); err != nil {
		t.Fatal(err)
	}
	pages, err := FromDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "templates", "pages", "essai.html")
	if err := os.WriteFile(file, []byte(`{{define "essai"}}{{t "publish"}} {{.}}{{end}}`), 0644); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	if err := pages.RenderPart(rec, httptest.NewRequest("GET", "/", nil), 200, "essai", "essai", "<b>"); err != nil {
		t.Fatal(err)
	}
	if got := rec.Body.String(); got != "Publier &lt;b&gt;" {
		t.Errorf("rendu = %q", got)
	}
}

func TestFailedRenderSendsNothing(t *testing.T) {
	pages, err := New()
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	if err := pages.Render(rec, httptest.NewRequest("GET", "/", nil), 200, "dashboard", "mauvaises données"); err == nil {
		t.Error("erreur attendue")
	}
	if strings.TrimSpace(rec.Body.String()) != "" {
		t.Errorf("page incomplète envoyée : %q", rec.Body.String())
	}
}
