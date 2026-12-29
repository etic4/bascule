package snapshot

import (
	"reflect"
	"testing"
	"time"
)

func TestActivity(t *testing.T) {
	s := newSite(t)
	if list, err := s.RecentActivity(10); err != nil || list == nil || len(list) != 0 {
		t.Fatalf("journal vide attendu, et non nul : %#v, %v", list, err)
	}
	date := time.UnixMilli(1_700_000_000_000)
	s.now = func() time.Time { return date }
	files := []string{"content/blog/un.md", `medias/l'été "2026".jpg`}
	for _, message := range []string{"un", "deux", "trois"} {
		if err := s.AddActivity("alice", message, files); err != nil {
			t.Fatal(err)
		}
	}
	list, err := s.RecentActivity(2)
	if err != nil || len(list) != 2 || list[0].Message != "trois" || list[1].Message != "deux" {
		t.Fatalf("journal inattendu : %+v, %v", list, err)
	}
	if a := list[0]; a.Author != "alice" || !a.Date.Equal(date) || !reflect.DeepEqual(a.Files, files) {
		t.Errorf("entrée altérée : %+v", a)
	}
}

func TestOpenMigratesFirstVersion(t *testing.T) {
	s := newSite(t)
	id := s.snap()
	if _, err := s.db.Exec("DROP TABLE activity; PRAGMA user_version = 1"); err != nil {
		t.Fatal(err)
	}
	s.Close()

	store, err := Open(s.root)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.AddActivity("alice", "un", nil); err != nil {
		t.Error(err)
	}
	if data, err := store.ReadFile(id, "content/blog/un.md"); err != nil || string(data) != "un" {
		t.Errorf("snapshot perdu par la migration : %q, %v", data, err)
	}
}
