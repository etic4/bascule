package snapshot

import (
	"bytes"
	"errors"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

type site struct {
	*Store
	t *testing.T
}

func newSite(t *testing.T) *site {
	t.Helper()
	root := filepath.Join(t.TempDir(), "mon site?é") // caractères à échapper dans l'URL SQLite
	s := &site{t: t}
	if err := os.MkdirAll(root, 0755); err != nil {
		t.Fatal(err)
	}
	store, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	s.Store = store
	s.write("site.toml", "title = 'Test'")
	s.write("content/_index.md", "accueil")
	s.write("content/blog/un.md", "un")
	return s
}

func (s *site) write(path, content string) {
	s.t.Helper()
	full := filepath.Join(s.root, path)
	if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
		s.t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0644); err != nil {
		s.t.Fatal(err)
	}
}

func (s *site) remove(path string) {
	s.t.Helper()
	if err := os.RemoveAll(filepath.Join(s.root, path)); err != nil {
		s.t.Fatal(err)
	}
}

func (s *site) snap() int64 {
	s.t.Helper()
	snap, _, err := s.Create(KindAuto, "", "alice")
	if err != nil {
		s.t.Fatal(err)
	}
	return snap.ID
}

// tree returns every file of the site except the internal data.
func (s *site) tree() map[string]string {
	s.t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(s.root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Name() == ".bascule" {
			return filepath.SkipDir
		}
		if d.IsDir() {
			return nil
		}
		data, err := os.ReadFile(path)
		rel, _ := filepath.Rel(s.root, path)
		files[rel] = string(data)
		return err
	})
	if err != nil {
		s.t.Fatal(err)
	}
	return files
}

func (s *site) count(query string) (n int) {
	s.t.Helper()
	if err := s.db.QueryRow(query).Scan(&n); err != nil {
		s.t.Fatal(err)
	}
	return n
}

func TestCreateOnlyWhenChanged(t *testing.T) {
	s := newSite(t)
	first := s.snap()

	snap, created, err := s.Create(KindAuto, "", "bob")
	if err != nil || created || snap.ID != first {
		t.Errorf("sans changement : %+v created=%v err=%v", snap, created, err)
	}
	named, created, err := s.Create(KindManual, "avant refonte", "bob")
	if err != nil || !created || named.Name != "avant refonte" || named.Author != "bob" || named.Kind != KindManual {
		t.Errorf("un snapshot nommé doit toujours être créé : %+v created=%v err=%v", named, created, err)
	}
	if changes, _ := s.Changes(named.ID); len(changes) != 0 {
		t.Errorf("changements inattendus : %v", changes)
	}
}

func TestChanges(t *testing.T) {
	s := newSite(t)
	s.write("content/blog/deux.md", "deux")
	first := s.snap()
	s.write("content/blog/un.md", "UN")
	s.write("content/trois.md", "trois")
	s.remove("content/blog/deux.md")
	second := s.snap()

	got, err := s.Changes(second)
	want := []Change{{"content/blog/deux.md", "deleted"}, {"content/blog/un.md", "modified"}, {"content/trois.md", "added"}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Changes = %v, %v ; attendu %v", got, err, want)
	}
	if got, err := s.Changes(first); err != nil || len(got) != 4 {
		t.Errorf("le premier snapshot ajoute tout : %v, %v", got, err)
	}
	if _, err := s.Changes(99); !errors.Is(err, ErrNotFound) {
		t.Errorf("snapshot inconnu : %v", err)
	}
}

func TestSnapshotLeavesOutPrivateAndGeneratedFiles(t *testing.T) {
	s := newSite(t)
	s.write(".bascule/users.json", "secret")
	s.write("public/index.html", "généré")
	if err := os.Symlink("/etc/passwd", filepath.Join(s.root, "content", "lien.md")); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Changes(s.snap()); len(got) != 3 {
		t.Errorf("seuls les fichiers du site doivent être pris : %v", got)
	}
	info, err := os.Stat(filepath.Join(s.root, ".bascule", "snapshots.db"))
	if err != nil || info.Mode().Perm() != 0600 {
		t.Errorf("la base contient les brouillons, elle doit être privée : %v, %v", info.Mode(), err)
	}
}

func TestCreateRefusesMissingSite(t *testing.T) {
	s := newSite(t)
	first := s.snap()
	s.remove("site.toml")
	s.remove("content")
	if _, _, err := s.Create(KindAuto, "", ""); err == nil {
		t.Error("un dossier qui n'est plus un site ne doit pas être enregistré comme vidé")
	}
	if list, _ := s.List(10); len(list) != 1 || list[0].ID != first {
		t.Errorf("liste inattendue : %v", list)
	}
}

// Une écriture qui suit immédiatement un snapshot peut garder taille et date.
func TestCreateSeesChangeWithSameSizeAndDate(t *testing.T) {
	s := newSite(t)
	path := filepath.Join(s.root, "content", "blog", "un.md")
	date := time.Now()
	os.Chtimes(path, date, date)
	first := s.snap()
	s.write("content/blog/un.md", "UN")
	os.Chtimes(path, date, date)
	if s.snap() == first {
		t.Error("modification non détectée")
	}
}

func TestCreateDoesNotReadUnchangedFiles(t *testing.T) {
	s := newSite(t)
	path := filepath.Join(s.root, "content", "blog", "un.md")
	old := time.Now().Add(-time.Hour)
	os.Chtimes(path, old, old)
	first := s.snap()
	// Même taille et même date ancienne : le contenu n'est pas relu.
	s.write("content/blog/un.md", "UN")
	os.Chtimes(path, old, old)
	if s.snap() != first {
		t.Error("le fichier a été relu")
	}
	// Une date différente avec le même contenu n'est pas un changement.
	s.write("content/blog/un.md", "un")
	os.Chtimes(path, old.Add(time.Minute), old.Add(time.Minute))
	if s.snap() != first {
		t.Error("une simple date ne doit pas créer de snapshot")
	}
}

func TestStorageIsCompressedAndShared(t *testing.T) {
	s := newSite(t)
	text := strings.Repeat("Bonjour le monde. ", 1000)
	photo := make([]byte, 5000)
	rand.New(rand.NewSource(1)).Read(photo)
	s.write("content/long.md", text)
	s.write("content/copie.md", text)
	s.write("content/vide.md", "")
	s.write("medias/photo.jpg", string(photo))
	id := s.snap()

	if n := s.count("SELECT count(*) FROM blobs"); n != 6 {
		t.Errorf("%d contenus stockés, attendu 6 (la copie est partagée)", n)
	}
	if n := s.count("SELECT max(length(data)) FROM blobs WHERE gzipped"); n > 1000 {
		t.Errorf("texte mal compressé : %d octets", n)
	}
	for path, want := range map[string]string{"content/long.md": text, "content/vide.md": "", "medias/photo.jpg": string(photo)} {
		if got, err := s.ReadFile(id, path); err != nil || string(got) != want {
			t.Errorf("%s : contenu différent (%v)", path, err)
		}
	}
	if _, err := s.ReadFile(id, "content/absent.md"); !errors.Is(err, ErrNotFound) {
		t.Errorf("fichier absent : %v", err)
	}
}

func TestRestoreSiteAndUndo(t *testing.T) {
	s := newSite(t)
	s.write("content/vieux/page.md", "vieux")
	s.write("content/forme", "un fichier")
	original := s.tree()
	first := s.snap()

	// État non encore enregistré au moment de la restauration.
	s.remove("content/vieux")
	s.remove("content/forme")
	s.write("content/forme/devenu-dossier.md", "x")
	s.write("content/blog/un.md", "modifié")
	s.write("content/nouvelle/section/page.md", "nouveau")
	modified := s.tree()

	restored, err := s.RestoreSite(first, "bob")
	if err != nil {
		t.Fatal(err)
	}
	if got := s.tree(); !reflect.DeepEqual(got, original) {
		t.Errorf("site restauré = %v, attendu %v", got, original)
	}
	if _, err := os.Stat(filepath.Join(s.root, "content", "nouvelle")); !os.IsNotExist(err) {
		t.Error("une section ajoutée depuis ne doit pas laisser de dossier vide")
	}
	if restored.Kind != KindRestore || restored.Author != "bob" {
		t.Errorf("snapshot de restauration inattendu : %+v", restored)
	}

	list, _ := s.List(2)
	if len(list) != 2 || list[1].Kind != KindBeforeRestore {
		t.Fatalf("l'état remplacé doit être enregistré : %+v", list)
	}
	if _, err := s.RestoreSite(list[1].ID, "bob"); err != nil {
		t.Fatal(err)
	}
	if got := s.tree(); !reflect.DeepEqual(got, modified) {
		t.Errorf("après annulation = %v, attendu %v", got, modified)
	}
	if left, _ := filepath.Glob(filepath.Join(s.root, ".bascule", "restore-*")); len(left) != 0 {
		t.Errorf("fichiers temporaires oubliés : %v", left)
	}
}

func TestRestoreFileOnly(t *testing.T) {
	s := newSite(t)
	first := s.snap()
	s.write("content/blog/un.md", "modifié")
	s.write("content/_index.md", "accueil modifié")
	s.snap()

	if _, err := s.RestoreFile(first, "content/blog/un.md", "bob"); err != nil {
		t.Fatal(err)
	}
	got := s.tree()
	if got["content/blog/un.md"] != "un" || got["content/_index.md"] != "accueil modifié" {
		t.Errorf("seule la page demandée doit changer : %v", got)
	}

	// Une page supprimée depuis peut être récupérée.
	s.remove("content/blog")
	if _, err := s.RestoreFile(first, "content/blog/un.md", "bob"); err != nil {
		t.Fatal(err)
	}
	if s.tree()["content/blog/un.md"] != "un" {
		t.Error("page supprimée non récupérée")
	}
	for _, path := range []string{"content/absent.md", "../evade", ".bascule/users.json"} {
		if _, err := s.RestoreFile(first, path, "bob"); !errors.Is(err, ErrNotFound) {
			t.Errorf("RestoreFile(%q) : %v", path, err)
		}
	}
}

func TestRestoreFailureLeavesSiteUntouched(t *testing.T) {
	s := newSite(t)
	first := s.snap()
	s.write("content/blog/un.md", "modifié")
	s.write("content/_index.md", "accueil modifié")
	s.write("content/ajout.md", "ajout")
	before := s.tree()
	if _, err := s.db.Exec("UPDATE blobs SET gzipped = 0, data = x'00' WHERE id = (SELECT blob_id FROM versions WHERE path = 'content/blog/un.md')"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RestoreSite(first, "bob"); err == nil {
		t.Fatal("un contenu altéré doit être refusé")
	}
	if got := s.tree(); !reflect.DeepEqual(got, before) {
		t.Errorf("site modifié par une restauration en échec : %v", got)
	}
	if _, err := s.RestoreSite(99, "bob"); !errors.Is(err, ErrNotFound) {
		t.Errorf("snapshot inconnu : %v", err)
	}
}

// Un fichier que les snapshots ignorent n'aurait aucune copie s'il était écrasé.
func TestRestoreRefusesToOverwriteUnsavedFile(t *testing.T) {
	s := newSite(t)
	first := s.snap()
	defer func(size int64) { maxFileSize = size }(maxFileSize)
	maxFileSize = 50
	big := strings.Repeat("x", 60)
	s.write("content/blog/un.md", big)
	if _, err := s.RestoreSite(first, "bob"); err == nil {
		t.Error("la restauration devrait être refusée")
	}
	if s.tree()["content/blog/un.md"] != big {
		t.Error("fichier non sauvegardé perdu")
	}
}

func TestFileHistory(t *testing.T) {
	s := newSite(t)
	first := s.snap()
	s.write("content/_index.md", "sans rapport")
	s.snap()
	s.write("content/blog/un.md", "v2")
	third := s.snap()
	history, err := s.FileHistory("content/blog/un.md")
	if err != nil || len(history) != 2 || history[0].ID != third || history[1].ID != first {
		t.Errorf("historique = %+v, %v", history, err)
	}
}

func TestPruneRules(t *testing.T) {
	s := newSite(t)
	now := time.Now()
	take := func(days int, name string) int64 {
		t.Helper()
		s.now = func() time.Time { return now.AddDate(0, 0, -days) }
		s.write("content/blog/un.md", now.AddDate(0, 0, -days).String())
		snap, _, err := s.Create(KindAuto, name, "")
		if err != nil {
			t.Fatal(err)
		}
		return snap.ID
	}
	take(90, "")
	named := take(80, "avant refonte")
	take(70, "")
	inForce := take(60, "") // état du site il y a 30 jours
	recent := take(5, "")
	s.now = func() time.Time { return now }

	for range 2 {
		if _, err := s.Prune(30 * 24 * time.Hour); err != nil {
			t.Fatal(err)
		}
		list, err := s.List(10)
		if err != nil {
			t.Fatal(err)
		}
		var got []int64
		for _, snap := range list {
			got = append(got, snap.ID)
		}
		if want := []int64{recent, inForce, named}; !reflect.DeepEqual(got, want) {
			t.Errorf("conservés = %v, attendu %v", got, want)
		}
	}
}

func TestPruneKeepsRemainingSnapshotsIntact(t *testing.T) {
	s := newSite(t)
	now := time.Now()
	day := time.Date(now.Year(), now.Month(), now.Day(), 10, 0, 0, 0, time.Local).AddDate(0, 0, -60)
	big := make([]byte, 300_000)
	rng := rand.New(rand.NewSource(1))
	states := map[int64]map[string]string{}
	var ids []int64
	for i := range 4 {
		s.now = func() time.Time { return day.Add(time.Duration(i) * time.Hour) }
		rng.Read(big)
		s.write("medias/photo.jpg", string(big))
		id := s.snap()
		ids = append(ids, id)
		states[id] = s.tree()
	}
	s.now = time.Now
	s.write("content/blog/un.md", "récent")
	ids = append(ids, s.snap())
	states[ids[4]] = s.tree()

	pages := s.count("PRAGMA page_count")
	n, err := s.Prune(30 * 24 * time.Hour)
	if err != nil || n != 3 {
		t.Fatalf("Prune = %d, %v ; attendu 3", n, err)
	}
	if after := s.count("PRAGMA page_count"); after > pages/2 {
		t.Errorf("espace non rendu : %d pages, puis %d", pages, after)
	}
	for _, id := range []int64{ids[3], ids[4]} {
		if _, err := s.RestoreSite(id, ""); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(s.tree(), states[id]) {
			t.Errorf("snapshot %d altéré par le nettoyage", id)
		}
	}
	history, err := s.FileHistory("content/blog/un.md")
	if err != nil || len(history) == 0 || history[len(history)-1].ID != ids[3] {
		t.Errorf("l'historique doit désigner un snapshot existant : %+v, %v", history, err)
	}
}

func TestReopenAndBackup(t *testing.T) {
	s := newSite(t)
	id := s.snap()
	dest := filepath.Join(t.TempDir(), "copie.db")
	if err := s.Backup(dest); err != nil {
		t.Fatal(err)
	}
	if err := s.Backup(dest); err == nil {
		t.Error("une sauvegarde existante ne doit pas être écrasée")
	}

	// Un site vierge muni de la sauvegarde retrouve tout son contenu.
	root := t.TempDir()
	data, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(filepath.Join(root, ".bascule"), 0700)
	os.WriteFile(filepath.Join(root, ".bascule", "snapshots.db"), data, 0600)
	other, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	got, err := other.ReadFile(id, "content/blog/un.md")
	if err != nil || !bytes.Equal(got, []byte("un")) {
		t.Errorf("lecture depuis la copie : %q, %v", got, err)
	}
}

func TestOpenRefusesNewerDatabase(t *testing.T) {
	s := newSite(t)
	if _, err := s.db.Exec("PRAGMA user_version = 99"); err != nil {
		t.Fatal(err)
	}
	if other, err := Open(s.root); err == nil {
		other.Close()
		t.Error("une base plus récente doit être refusée")
	}
}

// Le serveur et la ligne de commande peuvent travailler en même temps.
func TestConcurrentStores(t *testing.T) {
	s := newSite(t)
	other, err := Open(s.root)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	var wg sync.WaitGroup
	for _, store := range []*Store{s.Store, other, s.Store, other} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 5 {
				if _, _, err := store.Create(KindManual, "parallèle", ""); err != nil {
					t.Error(err)
				}
			}
		}()
	}
	wg.Wait()
	if list, _ := s.List(100); len(list) != 20 {
		t.Errorf("%d snapshots, attendu 20", len(list))
	}
}

// Cas d'usage d'une sauvegarde : il ne reste rien du site.
func TestRestoreMissingSite(t *testing.T) {
	s := newSite(t)
	id := s.snap()
	want := s.tree()
	s.remove("site.toml")
	s.remove("content")
	if _, err := s.RestoreSite(id, ""); err != nil {
		t.Fatal(err)
	}
	if got := s.tree(); !reflect.DeepEqual(got, want) {
		t.Errorf("site restauré = %v, attendu %v", got, want)
	}

	s.remove("site.toml")
	if _, err := s.RestoreFile(id, "site.toml", ""); err != nil {
		t.Fatal(err)
	}
	if got := s.tree(); !reflect.DeepEqual(got, want) {
		t.Errorf("fichier restauré = %v, attendu %v", got, want)
	}
}
