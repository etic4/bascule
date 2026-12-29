package server

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"bascule/pkg/editor"
	"bascule/pkg/snapshot"
)

var manualTiming = snapshotTiming{quiet: never, max: never, check: never, prune: never}

func (c *apiClient) readSite(path string) string {
	c.t.Helper()
	data, err := os.ReadFile(filepath.Join(c.dir, path))
	if err != nil {
		c.t.Fatal(err)
	}
	return string(data)
}

func (c *apiClient) snapshot(name string, wantStatus int) snapshot.Snapshot {
	c.t.Helper()
	return decode[snapshot.Snapshot](c.t, c.call("POST", "/api/snapshots", `{"name":"`+name+`"}`, wantStatus))
}

func (c *apiClient) asEditor() *apiClient {
	c.t.Helper()
	token, err := c.srv.Sessions.Create("eve", "editor")
	if err != nil {
		c.t.Fatal(err)
	}
	editor := *c
	editor.token = token
	return &editor
}

func TestSnapshotAPI(t *testing.T) {
	c := newSnapshotClient(t, manualTiming)
	c.save("un")
	first := c.snapshot("", 201)
	if first.Kind != snapshot.KindManual || first.Author != "admin" {
		t.Errorf("snapshot inattendu : %+v", first)
	}
	if again := c.snapshot("", 200); again.ID != first.ID {
		t.Errorf("rien n'a changé, snapshot %d attendu : %+v", first.ID, again)
	}
	named := c.snapshot(" avant refonte ", 201)
	if named.Name != "avant refonte" {
		t.Errorf("nom inattendu : %+v", named)
	}

	list := decode[[]snapshot.Snapshot](t, c.call("GET", "/api/snapshots?limit=2", "", 200))
	if len(list) != 2 || list[0].ID != named.ID || list[1].ID != first.ID {
		t.Errorf("liste inattendue : %+v", list)
	}
	changes := decode[[]snapshot.Change](t, c.call("GET", fmt.Sprintf("/api/snapshots/%d/changes", first.ID), "", 200))
	if len(changes) != 1 || changes[0] != (snapshot.Change{Path: "content/blog/article.md", Status: "modified"}) {
		t.Errorf("changements inattendus : %+v", changes)
	}
	history := decode[[]snapshot.Snapshot](t, c.call("GET", "/api/snapshots?path=content/blog/article.md", "", 200))
	if len(history) != 2 || history[0].ID != first.ID {
		t.Errorf("historique du fichier inattendu : %+v", history)
	}

	c.call("GET", "/api/snapshots?limit=0", "", 400)
	c.call("GET", "/api/snapshots/999/changes", "", 404)
	c.call("GET", "/api/snapshots/abc/changes", "", 404)
	c.call("POST", "/api/snapshots", `{`, 400)
}

func TestSnapshotPageAPI(t *testing.T) {
	c := newSnapshotClient(t, manualTiming)
	c.save("ancien texte")
	old := c.snapshot("", 201)
	c.save("nouveau texte")
	c.snapshot("", 201)
	current := c.readSite("content/blog/article.md")

	url := fmt.Sprintf("/api/snapshots/%d/page?path=", old.ID)
	page := decode[editor.FileContent](t, c.asEditor().call("GET", url+"content/blog/article.md", "", 200))
	if page.FrontMatter["title"] != "Article" || strings.TrimSpace(page.Body) != "ancien texte" || page.Hash == "" {
		t.Errorf("ancienne version inattendue : %+v", page)
	}
	if got := c.readSite("content/blog/article.md"); got != current {
		t.Errorf("la lecture ne doit rien modifier : %q", got)
	}

	// Seules les pages se lisent, même pour un administrateur.
	for _, path := range []string{"", "site.toml", "templates/page.html", "medias/photo.png"} {
		c.call("GET", url+path, "", 400)
	}
	c.call("GET", url+"content/inconnu.md", "", 404)
	c.call("GET", url+"content/../site.toml.md", "", 404)
	c.call("GET", "/api/snapshots/999/page?path=content/blog/article.md", "", 404)

	os.WriteFile(filepath.Join(c.dir, "content", "blog", "article.md"), []byte("+++\ntitle ="), 0644)
	broken := c.snapshot("", 201)
	c.call("GET", fmt.Sprintf("/api/snapshots/%d/page?path=content/blog/article.md", broken.ID), "", 422)
}

func TestSnapshotStatusAPI(t *testing.T) {
	type status struct {
		Last    *snapshot.Snapshot `json:"last"`
		Error   string             `json:"error"`
		ErrorAt *time.Time         `json:"error_at"`
	}
	c := newSnapshotClient(t, manualTiming)
	get := func() status {
		t.Helper()
		return decode[status](t, c.asEditor().call("GET", "/api/snapshots/status", "", 200))
	}
	c.save("un")
	snap := c.snapshot("", 201)
	if got := get(); got.Last == nil || got.Last.ID != snap.ID || got.Error != "" || got.ErrorAt != nil {
		t.Errorf("état inattendu : %+v", got)
	}

	// Sans site.toml, le snapshot échoue.
	config := filepath.Join(c.dir, "site.toml")
	os.Rename(config, config+".bak")
	c.call("POST", "/api/snapshots", `{}`, 500)
	if got := get(); got.Last.ID != snap.ID || got.Error == "" || got.ErrorAt == nil {
		t.Errorf("échec non signalé : %+v", got)
	}
	os.Rename(config+".bak", config)
	c.snapshot("", 200)
	if got := get(); got.Error != "" || got.ErrorAt != nil {
		t.Errorf("l'erreur doit disparaître après un succès : %+v", got)
	}
}

func TestRestoreFileAPI(t *testing.T) {
	c := newSnapshotClient(t, manualTiming)
	c.save("bon texte")
	good := c.snapshot("", 201)
	c.save("erreur")
	c.call("POST", "/api/content/page", `{"section":"blog","slug":"autre","title":"Autre","weight":1}`, 200)

	url := fmt.Sprintf("/api/snapshots/%d/restore-file", good.ID)
	c.asEditor().call("POST", url, `{"path":"content/blog/article.md"}`, 200)
	if body := c.readSite("content/blog/article.md"); !strings.Contains(body, "bon texte") {
		t.Errorf("page non restaurée : %q", body)
	}
	c.readSite("content/blog/autre.md") // les autres fichiers restent en place

	// L'état remplacé est gardé, au nom de celui qui l'avait écrit.
	list := c.snapshotList()
	if list[0].Kind != snapshot.KindRestore || list[0].Author != "eve" ||
		list[1].Kind != snapshot.KindBeforeRestore || list[1].Author != "admin" {
		t.Errorf("snapshots inattendus : %+v", list)
	}
	if a := c.activity()[0]; a.Author != "eve" || a.Message != fmt.Sprintf("Restauration blog/article.md (snapshot %d)", good.ID) {
		t.Errorf("journal inattendu : %+v", a)
	}

	c.call("POST", url, `{}`, 400)
	c.call("POST", url, `{"path":"content/inconnu.md"}`, 404)
	c.call("POST", url, `{"path":"content/../../evade"}`, 404)
	c.call("POST", "/api/snapshots/999/restore-file", `{"path":"content/blog/article.md"}`, 404)
}

func TestEditorCannotRestoreEverything(t *testing.T) {
	c := newSnapshotClient(t, manualTiming)
	id := c.snapshotList()[0].ID
	editor := c.asEditor()
	editor.call("POST", fmt.Sprintf("/api/snapshots/%d/restore-site", id), "", 403)
	for _, path := range []string{"site.toml", "templates/page.html"} {
		editor.call("POST", fmt.Sprintf("/api/snapshots/%d/restore-file", id), `{"path":"`+path+`"}`, 403)
		c.call("POST", fmt.Sprintf("/api/snapshots/%d/restore-file", id), `{"path":"`+path+`"}`, 200)
	}
	editor.call("GET", "/api/backup", "", 403)
}

func TestRestoreSiteAPI(t *testing.T) {
	c := newSnapshotClient(t, manualTiming)
	original := c.readSite("content/blog/article.md")
	start := c.snapshotList()[0]
	c.save("erreur")
	c.call("POST", "/api/content/section", `{"slug":"docs","title":"Docs","weight":2}`, 200)

	c.call("POST", fmt.Sprintf("/api/snapshots/%d/restore-site", start.ID), "", 200)
	if got := c.readSite("content/blog/article.md"); got != original {
		t.Errorf("page non restaurée : %q", got)
	}
	if _, ok := c.srv.Schema.Sections["docs"]; ok {
		t.Error("le schéma doit suivre la restauration")
	}
	if a := c.activity()[0]; a.Files == nil || len(a.Files) != 0 {
		t.Errorf("liste de fichiers vide attendue : %+v", a)
	}

	// Une restauration s'annule.
	before := c.snapshotList()[1]
	c.call("POST", fmt.Sprintf("/api/snapshots/%d/restore-site", before.ID), "", 200)
	if got := c.readSite("content/blog/article.md"); !strings.Contains(got, "erreur") {
		t.Errorf("restauration non annulée : %q", got)
	}
}

func TestBackupAPI(t *testing.T) {
	c := newSnapshotClient(t, manualTiming)
	c.save("dernière minute")
	data := c.call("GET", "/api/backup", "", 200)

	// Un dossier vide muni de la copie redevient le site.
	dir := t.TempDir()
	os.Mkdir(filepath.Join(dir, ".bascule"), 0700)
	if err := os.WriteFile(filepath.Join(dir, ".bascule", "snapshots.db"), data, 0600); err != nil {
		t.Fatal(err)
	}
	store, err := snapshot.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	list, err := store.List(1)
	if err != nil || len(list) != 1 {
		t.Fatalf("copie inutilisable : %+v, %v", list, err)
	}
	if _, err := store.RestoreSite(list[0].ID, ""); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "content", "blog", "article.md"))
	if err != nil || string(got) != c.readSite("content/blog/article.md") {
		t.Errorf("site reconstruit inattendu : %q, %v", got, err)
	}
	if left, _ := filepath.Glob(filepath.Join(c.dir, ".bascule", "backup-*")); len(left) != 0 {
		t.Errorf("fichiers temporaires oubliés : %v", left)
	}
}

func TestSnapshotAPIWithoutHistory(t *testing.T) {
	c := newAPIClient(t)
	c.call("GET", "/api/snapshots", "", 503)
	c.call("GET", "/api/snapshots/status", "", 503)
	c.call("GET", "/api/snapshots/1/page?path=content/_index.md", "", 503)
	c.call("POST", "/api/snapshots/1/restore-site", "", 503)
	c.call("GET", "/api/backup", "", 503)
}
