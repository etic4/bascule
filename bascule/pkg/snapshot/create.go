package snapshot

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// Files and directories of a site that are part of a snapshot. User accounts
// are left out so that restoring never brings back an old password.
var (
	siteDirs  = []string{"content", "medias", "templates", "css", "static", "racine"}
	siteFiles = []string{"site.toml"}
)

// maxFileSize bounds memory use: a file is read whole. Larger ones are left
// out of snapshots, and never touched by a restoration.
var maxFileSize int64 = 200 << 20

// racyDelay is how old a modification date must be to be trusted: a file
// written again right after being read could keep the same date.
const racyDelay = 2 * time.Second

// version is the content of a file in some snapshots.
type version struct {
	id      int64
	path    string
	blobID  int64
	size    int64
	mtimeNS int64
}

const versionColumns = "id, path, blob_id, size, mtime_ns"

func queryVersions(tx *sql.Tx, where string, args ...any) (map[string]version, error) {
	list, err := queryAll(tx, func(rows *sql.Rows) (v version, err error) {
		err = rows.Scan(&v.id, &v.path, &v.blobID, &v.size, &v.mtimeNS)
		return v, err
	}, "SELECT "+versionColumns+" FROM versions WHERE "+where, args...)
	if err != nil {
		return nil, err
	}
	tree := make(map[string]version, len(list))
	for _, v := range list {
		tree[v.path] = v
	}
	return tree, nil
}

func snapshotTree(tx *sql.Tx, id int64) (map[string]version, error) {
	return queryVersions(tx, inSnapshot, id, id)
}

func sortedKeys(trees ...map[string]version) []string {
	all := map[string]bool{}
	for _, tree := range trees {
		for path := range tree {
			all[path] = true
		}
	}
	return slices.Sorted(maps.Keys(all))
}

// Create takes a snapshot of the site. If nothing changed since the last one,
// it returns that one and false, unless a name is given.
func (s *Store) Create(kind Kind, name, author string) (*Snapshot, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Without it, this is not a site: do not record everything as deleted.
	if _, err := os.Stat(filepath.Join(s.root, "site.toml")); err != nil {
		return nil, false, fmt.Errorf("snapshot : %w", err)
	}
	return s.create(kind, name, author)
}

func (s *Store) create(kind Kind, name, author string) (snap *Snapshot, created bool, err error) {
	err = s.inTx(func(tx *sql.Tx) error {
		current, err := queryVersions(tx, "last_id IS NULL")
		if err != nil {
			return err
		}
		found, err := s.scan(tx, current)
		if err != nil {
			return err
		}
		latest, err := getSnapshot(tx, "ORDER BY s.id DESC")
		if err != nil && !errors.Is(err, ErrNotFound) {
			return err
		}

		var closed, added []version
		for _, path := range sortedKeys(current, found) {
			old, existed := current[path]
			cur, exists := found[path]
			if existed && exists && old.blobID == cur.blobID {
				if old.mtimeNS != cur.mtimeNS {
					if _, err := tx.Exec("UPDATE versions SET mtime_ns = ? WHERE id = ?", cur.mtimeNS, old.id); err != nil {
						return err
					}
				}
				continue
			}
			if existed {
				closed = append(closed, old)
			}
			if exists {
				added = append(added, cur)
			}
		}
		if latest != nil && name == "" && len(closed) == 0 && len(added) == 0 {
			snap = latest
			return nil
		}

		now := s.now()
		res, err := tx.Exec("INSERT INTO snapshots (created_at, kind, name, author) VALUES (?, ?, ?, ?)", now.UnixMilli(), kind, name, author)
		if err != nil {
			return err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		for _, v := range closed {
			if _, err := tx.Exec("UPDATE versions SET last_id = ? WHERE id = ?", id-1, v.id); err != nil {
				return err
			}
		}
		for _, v := range added {
			if _, err := tx.Exec("INSERT INTO versions (path, blob_id, size, mtime_ns, first_id) VALUES (?, ?, ?, ?, ?)",
				v.path, v.blobID, v.size, v.mtimeNS, id); err != nil {
				return err
			}
		}
		created = true
		snap, err = getSnapshot(tx, "WHERE s.id = ?", id)
		return err
	})
	if err != nil {
		return nil, false, fmt.Errorf("snapshot : %w", err)
	}
	return snap, created, nil
}

// scan returns the files of the site, storing the contents not yet known.
// Files whose size and date match the current version are not read again.
func (s *Store) scan(tx *sql.Tx, current map[string]version) (map[string]version, error) {
	files, err := s.siteFiles()
	if err != nil {
		return nil, err
	}
	trusted := time.Now().Add(-racyDelay)
	found := make(map[string]version, len(files))
	for path, info := range files {
		if info.Size() > maxFileSize {
			log.Printf("snapshot : %s ignoré, trop volumineux (%d Mo)", path, info.Size()>>20)
			continue
		}
		v := version{path: path, size: info.Size(), mtimeNS: info.ModTime().UnixNano()}
		if old, ok := current[path]; ok && old.mtimeNS != 0 && old.mtimeNS == v.mtimeNS && old.size == v.size {
			v.blobID = old.blobID
			found[path] = v
			continue
		}
		if info.ModTime().After(trusted) {
			v.mtimeNS = 0
		}
		data, err := os.ReadFile(filepath.Join(s.root, filepath.FromSlash(path)))
		if errors.Is(err, fs.ErrNotExist) {
			continue // deleted meanwhile
		}
		if err != nil {
			return nil, err
		}
		v.size = int64(len(data))
		if v.blobID, err = writeBlob(tx, data); err != nil {
			return nil, err
		}
		found[path] = v
	}
	return found, nil
}

// siteFiles lists the regular files of the site, by slash-separated path.
// Symbolic links are ignored.
func (s *Store) siteFiles() (map[string]fs.FileInfo, error) {
	files := map[string]fs.FileInfo{}
	for _, name := range append(slices.Clone(siteFiles), siteDirs...) {
		err := filepath.WalkDir(filepath.Join(s.root, name), func(path string, d fs.DirEntry, err error) error {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			if err != nil {
				return err
			}
			if !d.Type().IsRegular() {
				return nil
			}
			info, err := d.Info()
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(s.root, path)
			if err != nil {
				return err
			}
			files[filepath.ToSlash(rel)] = info
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return files, nil
}

// writeBlob stores a content once, compressed when that saves space (images
// already are).
func writeBlob(tx *sql.Tx, data []byte) (int64, error) {
	hash := sha256.Sum256(data)
	var id int64
	err := tx.QueryRow("SELECT id FROM blobs WHERE hash = ?", hash[:]).Scan(&id)
	if !errors.Is(err, sql.ErrNoRows) {
		return id, err
	}

	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write(data); err != nil {
		return 0, err
	}
	if err := zw.Close(); err != nil {
		return 0, err
	}
	stored, gzipped := buf.Bytes(), true
	if len(stored) >= len(data) {
		stored, gzipped = data, false
	}
	if stored == nil {
		stored = []byte{} // nil would be NULL
	}
	res, err := tx.Exec("INSERT INTO blobs (hash, gzipped, data) VALUES (?, ?, ?)", hash[:], gzipped, stored)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// readBlob returns a stored content after checking its integrity.
func readBlob(tx *sql.Tx, id int64) ([]byte, error) {
	var hash, data []byte
	var gzipped bool
	if err := tx.QueryRow("SELECT hash, gzipped, data FROM blobs WHERE id = ?", id).Scan(&hash, &gzipped, &data); err != nil {
		return nil, err
	}
	if gzipped {
		zr, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return nil, err
		}
		if data, err = io.ReadAll(zr); err != nil {
			return nil, err
		}
	}
	if sum := sha256.Sum256(data); !bytes.Equal(sum[:], hash) {
		return nil, errors.New("contenu altéré dans snapshots.db")
	}
	return data, nil
}
