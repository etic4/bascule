package server

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHomeLeadsToTheAdmin(t *testing.T) {
	c := newAPIClient(t)
	if to := c.location("/"); to != "/admin/" {
		t.Errorf("redirection vers %q", to)
	}
	c.call("GET", "/inconnue", "", 404)
}

func TestSiteFilesAreServed(t *testing.T) {
	srv, dir := createServerWithAdmin(t)
	os.Mkdir(filepath.Join(dir, "css"), 0755)
	os.WriteFile(filepath.Join(dir, "css", "style.css"), []byte("h1{color:red}"), 0644)
	c := &apiClient{t: t, e: srv.NewEcho(), srv: srv}
	if css := string(c.call("GET", "/css/style.css", "", 200)); css != "h1{color:red}" {
		t.Errorf("contenu inattendu : %q", css)
	}
}
