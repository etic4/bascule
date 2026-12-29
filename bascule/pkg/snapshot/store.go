// Package snapshot keeps the history of a site in a SQLite database.
//
// The files on disk remain the reference: losing the database loses the
// history, never the site.
package snapshot

import (
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

// Kind tells why a snapshot was taken.
type Kind string

const (
	KindAuto          Kind = "auto"           // some time after a change
	KindManual        Kind = "manual"         // on request
	KindPublish       Kind = "publish"        // before a publication
	KindBeforeRestore Kind = "before-restore" // state replaced by a restoration
	KindRestore       Kind = "restore"        // state obtained by a restoration
)

// ErrNotFound is returned when a snapshot, or a file in it, does not exist.
var ErrNotFound = errors.New("snapshot ou fichier introuvable")

// Snapshot is the state of the site at a given time.
type Snapshot struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	Kind      Kind      `json:"kind"`
	Name      string    `json:"name"`
	Author    string    `json:"author"`
}

// migrations lists the steps that bring the database to the current schema. Its
// user_version is the number of steps applied: only ever add to the end.
//
// A version is the content of a file from snapshot first_id to snapshot
// last_id included (NULL: still current). An unchanged file therefore costs
// nothing, however many snapshots are taken.
//
// mtime_ns is 0 when the date cannot be trusted to detect a change.
var migrations = []string{`
CREATE TABLE snapshots (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	created_at INTEGER NOT NULL,
	kind       TEXT NOT NULL,
	name       TEXT NOT NULL,
	author     TEXT NOT NULL
);
CREATE TABLE blobs (
	id      INTEGER PRIMARY KEY,
	hash    BLOB NOT NULL UNIQUE,
	gzipped INTEGER NOT NULL,
	data    BLOB NOT NULL
);
CREATE TABLE versions (
	id       INTEGER PRIMARY KEY,
	path     TEXT NOT NULL,
	blob_id  INTEGER NOT NULL REFERENCES blobs(id),
	size     INTEGER NOT NULL,
	mtime_ns INTEGER NOT NULL,
	first_id INTEGER NOT NULL,
	last_id  INTEGER
);
CREATE INDEX versions_path ON versions(path, first_id);
CREATE INDEX versions_blob ON versions(blob_id);
CREATE UNIQUE INDEX versions_current ON versions(path) WHERE last_id IS NULL;
`, `
CREATE TABLE activity (
	id         INTEGER PRIMARY KEY,
	created_at INTEGER NOT NULL,
	author     TEXT NOT NULL,
	message    TEXT NOT NULL,
	files      TEXT NOT NULL -- JSON array of paths
);
`}

// Store gives access to the snapshots of a site.
type Store struct {
	root string
	db   *sql.DB
	mu   sync.Mutex // serializes operations that read or write site files
	now  func() time.Time
}

// Open opens the snapshot database of a site, creating it if needed.
func Open(root string) (*Store, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(root, ".bascule")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "snapshots.db")
	// Created here to set its permissions: it contains drafts.
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	f.Close()

	dsn := url.URL{Scheme: "file", Path: path, RawQuery: url.Values{
		"_txlock": {"immediate"},
		"_pragma": {"busy_timeout(30000)", "auto_vacuum(incremental)", "journal_mode(wal)", "foreign_keys(1)"},
	}.Encode()}
	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)

	s := &Store{root: root, db: db, now: time.Now}
	if err := s.inTx(migrate); err != nil {
		db.Close()
		return nil, fmt.Errorf("ouverture de snapshots.db : %w", err)
	}
	return s, nil
}

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

func migrate(tx *sql.Tx) error {
	var version int
	if err := tx.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version > len(migrations) {
		return fmt.Errorf("version %d inconnue, créée par un bascule plus récent", version)
	}
	if version == len(migrations) {
		return nil
	}
	for _, step := range migrations[version:] {
		if _, err := tx.Exec(step); err != nil {
			return err
		}
	}
	_, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", len(migrations)))
	return err
}

func (s *Store) inTx(fn func(*sql.Tx) error) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// queryAll runs a query and scans every row before returning, so that the
// single connection is free for the next query.
func queryAll[T any](tx *sql.Tx, scan func(*sql.Rows) (T, error), query string, args ...any) ([]T, error) {
	rows, err := tx.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []T{}
	for rows.Next() {
		item, err := scan(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

const snapshotColumns = "s.id, s.created_at, s.kind, s.name, s.author"

func scanSnapshot(rows *sql.Rows) (Snapshot, error) {
	var snap Snapshot
	var createdAt int64
	err := rows.Scan(&snap.ID, &createdAt, &snap.Kind, &snap.Name, &snap.Author)
	snap.CreatedAt = time.UnixMilli(createdAt)
	return snap, err
}

func getSnapshot(tx *sql.Tx, where string, args ...any) (*Snapshot, error) {
	found, err := queryAll(tx, scanSnapshot, "SELECT "+snapshotColumns+" FROM snapshots s "+where+" LIMIT 1", args...)
	if err != nil {
		return nil, err
	}
	if len(found) == 0 {
		return nil, ErrNotFound
	}
	return &found[0], nil
}

// Get returns a snapshot.
func (s *Store) Get(id int64) (snap *Snapshot, err error) {
	err = s.inTx(func(tx *sql.Tx) error {
		snap, err = getSnapshot(tx, "WHERE s.id = ?", id)
		return err
	})
	return snap, err
}

// List returns the most recent snapshots, newest first.
func (s *Store) List(limit int) (list []Snapshot, err error) {
	err = s.inTx(func(tx *sql.Tx) error {
		list, err = queryAll(tx, scanSnapshot, "SELECT "+snapshotColumns+" FROM snapshots s ORDER BY s.id DESC LIMIT ?", limit)
		return err
	})
	return list, err
}

// FileHistory returns, newest first, the first snapshot holding each version
// of a file.
func (s *Store) FileHistory(path string) (list []Snapshot, err error) {
	err = s.inTx(func(tx *sql.Tx) error {
		list, err = queryAll(tx, scanSnapshot, "SELECT "+snapshotColumns+` FROM versions v
			JOIN snapshots s ON s.id = (SELECT min(id) FROM snapshots WHERE id >= v.first_id AND id <= coalesce(v.last_id, id))
			WHERE v.path = ? ORDER BY s.id DESC`, path)
		return err
	})
	return list, err
}

// ReadFile returns the content of a file in a snapshot.
func (s *Store) ReadFile(id int64, path string) (data []byte, err error) {
	err = s.inTx(func(tx *sql.Tx) error {
		if _, err := getSnapshot(tx, "WHERE s.id = ?", id); err != nil {
			return err
		}
		var blobID int64
		err := tx.QueryRow("SELECT blob_id FROM versions WHERE path = ? AND "+inSnapshot, path, id, id).Scan(&blobID)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		data, err = readBlob(tx, blobID)
		return err
	})
	return data, err
}

// inSnapshot selects the versions belonging to a snapshot (its id, twice).
const inSnapshot = "first_id <= ? AND (last_id IS NULL OR last_id >= ?)"

// Change is a difference between two successive snapshots.
type Change struct {
	Path   string `json:"path"`
	Status string `json:"status"` // "added", "modified" or "deleted"
}

// Changes returns what a snapshot changed compared to the previous one.
func (s *Store) Changes(id int64) (changes []Change, err error) {
	changes = []Change{}
	err = s.inTx(func(tx *sql.Tx) error {
		if _, err := getSnapshot(tx, "WHERE s.id = ?", id); err != nil {
			return err
		}
		after, err := snapshotTree(tx, id)
		if err != nil {
			return err
		}
		before := map[string]version{}
		previous, err := getSnapshot(tx, "WHERE s.id < ? ORDER BY s.id DESC", id)
		if err == nil {
			before, err = snapshotTree(tx, previous.ID)
		}
		if err != nil && !errors.Is(err, ErrNotFound) {
			return err
		}
		for _, path := range sortedKeys(before, after) {
			old, existed := before[path]
			cur, exists := after[path]
			switch {
			case !existed:
				changes = append(changes, Change{path, "added"})
			case !exists:
				changes = append(changes, Change{path, "deleted"})
			case old.blobID != cur.blobID:
				changes = append(changes, Change{path, "modified"})
			}
		}
		return nil
	})
	return changes, err
}

// Backup writes a copy of the database to a new file.
func (s *Store) Backup(dest string) error {
	f, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	f.Close()
	if _, err := s.db.Exec("VACUUM INTO ?", dest); err != nil {
		os.Remove(dest)
		return err
	}
	return nil
}
