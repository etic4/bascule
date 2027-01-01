package server

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func (c *apiClient) write(path, text string) {
	c.t.Helper()
	full := filepath.Join(c.dir, path)
	os.MkdirAll(filepath.Dir(full), 0755)
	if err := os.WriteFile(full, []byte(text), 0644); err != nil {
		c.t.Fatal(err)
	}
}

func (c *apiClient) exists(path string) bool {
	_, err := os.Stat(filepath.Join(c.dir, path))
	return err == nil
}

func TestServerRefusesUnreadableAccounts(t *testing.T) {
	dir := createTestSite(t)
	os.MkdirAll(filepath.Join(dir, ".bascule"), 0700)
	os.WriteFile(filepath.Join(dir, ".bascule", "users.json"), []byte("{"), 0600)
	if _, err := NewServer(dir); err == nil {
		t.Error("l'administration demanderait de créer un premier compte")
	}
}

func TestDashboardCounts(t *testing.T) {
	c := newAPIClient(t)
	for _, section := range []string{"blog", "a-propos"} { // selon createTestSite
		os.RemoveAll(filepath.Join(c.dir, "content", section))
	}
	c.write("content/_index.md", "+++\ntitle = \"Accueil\"\n+++\n")
	c.write("content/un/_index.md", "")
	c.write("content/un/a.md", "")
	c.write("content/un/sous/_index.md", "")
	c.write("content/un/sous/b.md", "")
	c.write("content/un/sous/c.md", "")
	contains(t, c.get("/admin/", "", 200).Body.String(), `<span class="stat-value">2</span>`, `<span class="stat-value">3</span>`)
}

func TestActiveSectionInTree(t *testing.T) {
	c := newAPIClient(t)
	c.write("content/monblog/_index.md", "")
	c.write("content/monblog/blog/x.md", "")
	tree, err := c.srv.contentTree("monblog/blog/x.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range tree {
		if node.Active != (node.Key == "monblog") {
			t.Errorf("%s : Active = %v", node.Key, node.Active)
		}
	}
}

func TestLongPasswords(t *testing.T) {
	long := strings.Repeat("é", 40)
	c := newAPIClient(t)
	form := url.Values{"username": {"max"}, "password": {long}, "role": {"editor"}}.Encode()
	contains(t, string(c.call("POST", "/admin/users", form, 409)), "72")
	contains(t, string(c.call("PUT", "/api/me/password", `{"current_password":"password123","new_password":"`+long+`"}`, 400)), "72")

	c = newSiteWithoutAccount(t)
	contains(t, string(c.call("POST", "/admin/setup", url.Values{"username": {"a"}, "password": {long}, "code": {c.srv.SetupCode}}.Encode(), 400)), "72")
}

func TestUsernamesAreTrimmed(t *testing.T) {
	c := newAPIClient(t)
	c.call("POST", "/admin/users", "username=+max+&password=secret&role=editor", 303)
	if c.srv.Users.FindUser("max") == nil {
		t.Error("le nom garde ses espaces")
	}
	c.call("POST", "/admin/users", "username=+++&password=secret&role=editor", 409)
	c.call("POST", "/admin/logout", "", 303)
	c.call("POST", "/admin/login", "username=max+&password=secret", 303)
}

// Le nom d'une page peut contenir tout ce que permet un fichier.
func TestDeleteUnusualNames(t *testing.T) {
	c := newAPIClient(t)
	for _, name := range []string{"été.md", "a b.md", "c#.md", "100%.md", "quoi?.md", "a+b.md"} {
		c.write("content/blog/"+name, "x")
		c.call("DELETE", "/api/content/blog/"+url.PathEscape(name), "", 200)
		if c.exists("content/blog/" + name) {
			t.Errorf("%s existe encore", name)
		}
	}
	c.call("DELETE", "/api/content/blog/absente.md", "", 404)
}

func TestEditUnusualMediaNames(t *testing.T) {
	c := newAPIClient(t)
	c.write("medias/été 100%.png", string(pngBytes(t, 20, 10)))
	c.call("POST", "/api/medias/"+url.PathEscape("été 100%.png")+"/edit", `{"rotate":90}`, 200)
	c.call("POST", "/api/medias/absente.png/edit", `{"rotate":90}`, 404)
	c.call("POST", "/api/medias/"+url.PathEscape("été 100%.png")+"/edit", `{"crop":{"x":0,"y":0,"width":0,"height":0}}`, 400)
	c.write("medias/note.pdf", "x")
	c.call("POST", "/api/medias/note.pdf/edit", `{"rotate":90}`, 400)
}

func TestSavingADeletedPage(t *testing.T) {
	c := newAPIClient(t)
	c.call("POST", "/api/content/write", `{"path":"blog/absente.md","front_matter":{},"body":"","expected_hash":"abc"}`, 404)
	// Le fichier est apparu depuis l'ouverture de la page.
	c.call("POST", "/api/content/write", `{"path":"blog/article.md","front_matter":{},"body":"","expected_hash":""}`, 409)
}

// Les images vont dans le dossier publié, et pas toujours dans public/.
func TestUploadFollowsOutputDir(t *testing.T) {
	c := newAPIClient(t)
	c.write("site.toml", "title = \"Test\"\n[build]\noutput_dir = \"dist\"\n")
	c.upload("a.png", pngBytes(t, 400, 300))
	if c.exists("public") || !c.exists("dist/medias/a-320w.png") {
		t.Error("les variantes ne sont pas dans dist/")
	}
	c.call("POST", "/api/medias/a.png/edit", `{"rotate":90,"save_as":"b.png"}`, 200)
	if c.exists("public") || !c.exists("dist/medias/b-thumb.png") {
		t.Error("les variantes de l'image retouchée ne sont pas dans dist/")
	}
}

// Un fichier envoyé par un éditeur ne doit pas agir dans l'administration.
func TestUploadedScriptsDoNotRun(t *testing.T) {
	c := newAPIClient(t)
	for name, sandboxed := range map[string]bool{"a.svg": true, "a.html": true, "a.XHTML": true, "a.xml": true, "a.pdf": false, "a.png": false} {
		c.write("medias/"+name, "<svg/>")
		header := c.get("/medias/"+name, "", 200).Header()
		if got := strings.Contains(header.Get("Content-Security-Policy"), "sandbox"); got != sandboxed {
			t.Errorf("%s : isolé = %v", name, got)
		}
		if header.Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s : type deviné par le navigateur", name)
		}
	}
}

func TestPagesOutsideThePath(t *testing.T) {
	c := newAPIClient(t)
	c.write("content/blog/_schema.toml", "")
	c.get("/admin/edit?path=blog/_schema.toml", "", 500)
	c.get("/admin/edit?path=../site.toml", "", 500)
	c.get("/admin/edit?path=blog/absente.md", "", 404)
}

// Publier et consulter en même temps : à lancer avec -race.
func TestConcurrentUse(t *testing.T) {
	c := newAPIClient(t)
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() { c.call("POST", "/api/build", "", 200) })
		wg.Go(func() { c.get("/admin/edit?path=blog/article.md", "", 200) })
		wg.Go(func() { c.srv.Users.ListUsers() })
	}
	wg.Wait()
}
