package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// TestDeleteMediaPathTraversal vérifie qu'Echo et le handler
// ne permettent pas de supprimer des fichiers hors de medias/
// via des tentatives de path traversal dans :filename.
func TestDeleteMediaPathTraversal(t *testing.T) {
	srv, dir := createServerWithAdmin(t)
	e := srv.NewEcho("", nil)
	token := loginAndGetToken(t, srv, e)

	// Créer un fichier légitime dans medias/
	mediasDir := filepath.Join(dir, "medias")
	os.MkdirAll(mediasDir, 0755)
	legitFile := filepath.Join(mediasDir, "photo.jpg")
	os.WriteFile(legitFile, []byte("jpeg data"), 0644)

	// Créer un fichier cible hors de medias/ (à la racine du projet)
	targetFile := filepath.Join(dir, "users.json")
	os.WriteFile(targetFile, []byte(`{"admin":true}`), 0644)

	// Créer un fichier cible un niveau au-dessus de medias/
	siblingFile := filepath.Join(dir, "site.toml")

	tests := []struct {
		name     string
		url      string
		target   string // fichier qui ne doit PAS être supprimé
		wantSafe bool   // true = le fichier cible doit survivre
	}{
		{
			name:     "dotdot_slash_encoded — ../users.json",
			url:      "/api/medias/..%2Fusers.json",
			target:   targetFile,
			wantSafe: true,
		},
		{
			name:     "dotdot_slash_literal — ../users.json",
			url:      "/api/medias/../users.json",
			target:   targetFile,
			wantSafe: true,
		},
		{
			name:     "dotdot_slash_double_encoded — %252F",
			url:      "/api/medias/..%252Fusers.json",
			target:   targetFile,
			wantSafe: true,
		},
		{
			name:     "dotdot_backslash_encoded — ..\\site.toml",
			url:      "/api/medias/..%5Csite.toml",
			target:   siblingFile,
			wantSafe: true,
		},
		{
			name:     "dotdot seul",
			url:      "/api/medias/..",
			target:   dir, // ne doit pas supprimer le répertoire parent
			wantSafe: true,
		},
		{
			name:     "dot seul",
			url:      "/api/medias/.",
			target:   mediasDir,
			wantSafe: true,
		},
		{
			name:     "legitimate delete fonctionne",
			url:      "/api/medias/photo.jpg",
			target:   legitFile,
			wantSafe: false, // celui-ci DOIT être supprimé
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// S'assurer que le fichier cible existe avant le test
			if _, err := os.Stat(tt.target); os.IsNotExist(err) && tt.wantSafe {
				t.Skipf("fichier cible %s n'existe pas", tt.target)
			}

			req := authedRequest(http.MethodDelete, tt.url, "", token)
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			t.Logf("URL: %s → status %d, body: %s", tt.url, rec.Code, rec.Body.String())

			if tt.wantSafe {
				// Le fichier cible NE DOIT PAS avoir été supprimé
				if _, err := os.Stat(tt.target); os.IsNotExist(err) {
					t.Errorf("VULN: le fichier %s a été supprimé via %s", tt.target, tt.url)
				}
			} else {
				// Suppression légitime — le fichier doit avoir disparu
				if rec.Code != http.StatusOK {
					t.Errorf("suppression légitime: status = %d, want 200", rec.Code)
				}
				if _, err := os.Stat(tt.target); err == nil {
					t.Errorf("le fichier légitime %s aurait dû être supprimé", tt.target)
				}
			}
		})
	}
}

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
