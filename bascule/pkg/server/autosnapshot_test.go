package server

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"bascule/pkg/snapshot"
)

// never disables a trigger in a test.
const never = time.Hour

func newSnapshotClient(t *testing.T, timing snapshotTiming) *apiClient {
	t.Helper()
	c := newAPIClient(t)
	if err := c.srv.startSnapshots(timing); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if !c.srv.snapshots.closed {
			c.srv.StopSnapshots()
		}
	})
	c.waitSnapshots(1) // état au démarrage
	return c
}

func (c *apiClient) snapshotList() []snapshot.Snapshot {
	c.t.Helper()
	list, err := c.srv.snapshots.store.List(100)
	if err != nil {
		c.t.Fatal(err)
	}
	return list
}

func (c *apiClient) waitSnapshots(want int) []snapshot.Snapshot {
	c.t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		list := c.snapshotList()
		if len(list) == want {
			return list
		}
		if time.Now().After(deadline) {
			c.t.Fatalf("%d snapshots, attendu %d : %+v", len(list), want, list)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func (c *apiClient) save(body string) {
	c.t.Helper()
	c.call("POST", "/api/content/write", `{"path":"blog/article.md","front_matter":{"title":"Article"},"body":"`+body+`"}`, 200)
}

func TestSnapshotGroupsChanges(t *testing.T) {
	c := newSnapshotClient(t, snapshotTiming{quiet: 300 * time.Millisecond, max: never, check: never, prune: never})
	c.save("un")
	c.save("deux")
	c.srv.snapshots.changed("bob")
	if n := len(c.snapshotList()); n != 1 {
		t.Errorf("snapshot pris sans attendre la fin des modifications (%d)", n)
	}
	list := c.waitSnapshots(2)
	if list[0].Kind != snapshot.KindAuto || list[0].Author != "admin, bob" {
		t.Errorf("snapshot inattendu : %+v", list[0])
	}
	time.Sleep(400 * time.Millisecond)
	c.waitSnapshots(2)
}

func TestSnapshotDoesNotWaitForever(t *testing.T) {
	c := newSnapshotClient(t, snapshotTiming{quiet: never, max: 100 * time.Millisecond, check: never, prune: never})
	c.save("un")
	c.waitSnapshots(2)
}

func TestSnapshotSeesOutsideChanges(t *testing.T) {
	c := newSnapshotClient(t, snapshotTiming{quiet: never, max: never, check: 20 * time.Millisecond, prune: never})
	if err := os.WriteFile(filepath.Join(c.dir, "templates", "page.html"), []byte("modifié par ssh"), 0644); err != nil {
		t.Fatal(err)
	}
	if list := c.waitSnapshots(2); list[0].Author != "" {
		t.Errorf("auteur inconnu attendu : %+v", list[0])
	}

	// La vérification périodique ne coupe pas court à des modifications en cours.
	c.save("un")
	time.Sleep(100 * time.Millisecond)
	c.waitSnapshots(2)
}

func TestSnapshotBeforePublish(t *testing.T) {
	c := newSnapshotClient(t, snapshotTiming{quiet: never, max: never, check: never, prune: never})
	c.save("publié")
	c.call("POST", "/api/build", "", 200)
	list := c.snapshotList()
	if len(list) != 2 || list[0].Kind != snapshot.KindPublish || list[0].Author != "admin" {
		t.Fatalf("un snapshot doit précéder la publication : %+v", list)
	}
	if c.srv.snapshots.pending() {
		t.Error("il ne reste rien à enregistrer")
	}
	c.call("POST", "/api/build", "", 200)
	c.waitSnapshots(2) // rien n'a changé
}

func TestStopRecordsPendingChanges(t *testing.T) {
	c := newSnapshotClient(t, snapshotTiming{quiet: never, max: never, check: never, prune: never})
	c.save("juste avant l'arrêt")
	c.srv.StopSnapshots()
	c.srv.snapshots.due() // un minuteur en retard ne doit rien casser

	store, err := snapshot.Open(c.dir)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	list, err := store.List(10)
	if err != nil || len(list) != 2 || list[0].Author != "admin" {
		t.Errorf("modification perdue à l'arrêt : %+v, %v", list, err)
	}
}

func TestSnapshotRetriesAfterFailure(t *testing.T) {
	c := newSnapshotClient(t, snapshotTiming{quiet: 50 * time.Millisecond, max: never, check: never, prune: never})
	toml := filepath.Join(c.dir, "site.toml")
	if err := os.Rename(toml, toml+".bak"); err != nil { // fait échouer les snapshots
		t.Fatal(err)
	}
	c.save("un")
	time.Sleep(150 * time.Millisecond)
	c.waitSnapshots(1)
	if err := os.Rename(toml+".bak", toml); err != nil {
		t.Fatal(err)
	}
	if list := c.waitSnapshots(2); list[0].Author != "admin" {
		t.Errorf("auteur perdu après un échec : %+v", list[0])
	}
}

func TestSiteWorksWithoutHistory(t *testing.T) {
	c := newAPIClient(t)
	if err := os.WriteFile(filepath.Join(c.dir, ".bascule", "snapshots.db"), []byte("pas une base de données SQLite"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := c.srv.StartSnapshots(); err == nil {
		t.Fatal("une base illisible doit être signalée")
	}
	c.save("un")
	c.call("POST", "/api/build", "", 200)
	c.srv.StopSnapshots()
}

func TestPruneFollowsSiteConfig(t *testing.T) {
	c := newSnapshotClient(t, snapshotTiming{quiet: never, max: never, check: never, prune: 20 * time.Millisecond})
	for _, body := range []string{"un", "deux", "trois"} {
		c.save(body)
		c.srv.snapshots.due()
	}
	time.Sleep(60 * time.Millisecond)
	c.waitSnapshots(4)

	// Les snapshots vieillissent de 40 jours, au-delà des 30 par défaut.
	db, err := sql.Open("sqlite", filepath.Join(c.dir, ".bascule", "snapshots.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	old := time.Now().AddDate(0, 0, -40).UnixMilli()
	if _, err := db.Exec("UPDATE snapshots SET created_at = ?", old); err != nil {
		t.Fatal(err)
	}
	c.waitSnapshots(1) // l'état en vigueur est toujours gardé
}
