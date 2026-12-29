package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// TestEditMediaPathTraversal vérifie que le handler EditMedia
// ne permet pas de lire/écrire hors de medias/.
func TestEditMediaPathTraversal(t *testing.T) {
	srv, dir := createServerWithAdmin(t)
	e := srv.NewEcho("", nil)
	token := loginAndGetToken(t, srv, e)

	mediasDir := filepath.Join(dir, "medias")
	os.MkdirAll(mediasDir, 0755)

	// Fichier cible hors medias/
	targetFile := filepath.Join(dir, "users.json")
	os.WriteFile(targetFile, []byte(`{"admin":true}`), 0644)

	tests := []struct {
		name string
		url  string
	}{
		{"dotdot_slash_encoded", "/api/medias/..%2Fusers.json/edit"},
		{"dotdot_slash_literal", "/api/medias/../users.json/edit"},
		{"dotdot_double_encoded", "/api/medias/..%252Fusers.json/edit"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := `{"crop":{"x":0,"y":0,"width":100,"height":100}}`
			req := authedRequest(http.MethodPost, tt.url, body, token)
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			t.Logf("URL: %s → status %d, body: %s", tt.url, rec.Code, rec.Body.String())

			// Le fichier cible ne doit pas avoir été modifié
			data, err := os.ReadFile(targetFile)
			if err != nil {
				t.Fatalf("impossible de relire %s: %v", targetFile, err)
			}
			if string(data) != `{"admin":true}` {
				t.Errorf("VULN: le fichier %s a été modifié via %s", targetFile, tt.url)
			}
		})
	}
}
