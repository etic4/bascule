package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"bascule/pkg/editor"
)

// Réordonner dans la barre latérale réécrit chaque page avec son nouveau poids.
func TestWriteContentKeepsWeight(t *testing.T) {
	srv, dir := createServerWithAdmin(t)
	e := srv.NewEcho("", nil)
	token := loginAndGetToken(t, srv, e)

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, authedRequest(http.MethodPost, "/api/content/write",
		`{"path":"blog/_index.md","front_matter":{"title":"Blog","weight":30},"body":""}`, token))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}

	nodes, err := editor.ListContent(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(nodes) != 1 || nodes[0].Weight != 30 {
		t.Errorf("poids perdu après enregistrement : %+v", nodes)
	}
}
