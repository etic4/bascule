package server

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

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

// snapshot records the site, which must have changed or be given a name.
func (c *apiClient) snapshot(name string) snapshot.Snapshot {
	c.t.Helper()
	snap, created, err := c.srv.snapshots.take(snapshot.KindManual, name, "admin")
	if err != nil || !created {
		c.t.Fatalf("snapshot non pris : %v", err)
	}
	return *snap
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

func TestSnapshotChanges(t *testing.T) {
	c := newSnapshotClient(t, manualTiming)
	c.save("un")
	id := c.snapshot("").ID
	contains(t, string(c.call("GET", fmt.Sprintf("/admin/snapshots/%d/changes", id), "", 200)),
		"modifié", fmt.Sprintf(`data-versions="content/blog/article.md" data-snapshot="%d"`, id))
	c.call("GET", "/admin/snapshots/999/changes", "", 404)
	c.call("GET", "/admin/snapshots/abc/changes", "", 404)
	newAPIClient(t).call("POST", "/admin/history/restore", "id=1", 503)
}

func TestRestoreFileAPI(t *testing.T) {
	c := newSnapshotClient(t, manualTiming)
	c.save("bon texte")
	good := c.snapshot("")
	c.save("erreur")
	c.call("POST", "/admin/content", "type=page&parent=blog&title=Autre", 200)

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
	editor.call("POST", "/admin/history/restore", fmt.Sprintf("id=%d", id), 403)
	for _, path := range []string{"site.toml", "templates/page.html"} {
		editor.call("POST", fmt.Sprintf("/api/snapshots/%d/restore-file", id), `{"path":"`+path+`"}`, 403)
		c.call("POST", fmt.Sprintf("/api/snapshots/%d/restore-file", id), `{"path":"`+path+`"}`, 200)
	}
}

func TestRestoreSiteAPI(t *testing.T) {
	c := newSnapshotClient(t, manualTiming)
	original := c.readSite("content/blog/article.md")
	start := c.snapshotList()[0]
	c.save("erreur")
	c.call("POST", "/admin/content", "type=subsection&slug=docs&title=Docs", 200)

	c.call("POST", "/admin/history/restore", fmt.Sprintf("id=%d", start.ID), 303)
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
	c.call("POST", "/admin/history/restore", fmt.Sprintf("id=%d", before.ID), 303)
	if got := c.readSite("content/blog/article.md"); !strings.Contains(got, "erreur") {
		t.Errorf("restauration non annulée : %q", got)
	}
}
