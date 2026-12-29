package snapshot

import (
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// RestoreFile puts back a single file as it was in a snapshot.
func (s *Store) RestoreFile(id int64, path, author string) (*Snapshot, error) {
	return s.restore(id, path, author)
}

// RestoreSite puts back the whole site as it was in a snapshot. Files added
// since are deleted.
func (s *Store) RestoreSite(id int64, author string) (*Snapshot, error) {
	return s.restore(id, "", author)
}

// restore replaces one file, or all of them if only is empty. The replaced
// state is kept in a snapshot, so that a restoration can itself be undone.
// It returns the snapshot of the restored state.
//
// The site may be missing, even entirely: this is how a backup is used.
func (s *Store) restore(id int64, only, author string) (*Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, _, err := s.create(KindBeforeRestore, "", author); err != nil {
		return nil, err
	}

	// Everything is prepared aside first: an unreadable content or a full
	// disk must not leave the site half restored.
	staging, err := os.MkdirTemp(filepath.Join(s.root, ".bascule"), "restore-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(staging)

	staged := map[string]string{} // site path → prepared file
	var deleted []string
	err = s.inTx(func(tx *sql.Tx) error {
		if _, err := getSnapshot(tx, "WHERE s.id = ?", id); err != nil {
			return err
		}
		target, err := snapshotTree(tx, id)
		if err != nil {
			return err
		}
		current, err := queryVersions(tx, "last_id IS NULL")
		if err != nil {
			return err
		}
		paths := sortedKeys(target, current)
		if only != "" {
			if _, ok := target[only]; !ok {
				return ErrNotFound
			}
			paths = []string{only}
		}
		for _, path := range paths {
			want, ok := target[path]
			if !ok {
				deleted = append(deleted, path)
				continue
			}
			if !filepath.IsLocal(filepath.FromSlash(path)) {
				return fmt.Errorf("chemin invalide : %q", path)
			}
			cur, saved := current[path]
			if saved && cur.blobID == want.blobID {
				continue
			}
			if !saved {
				// Symbolic link or oversized file: no snapshot could bring it back.
				info, err := os.Lstat(filepath.Join(s.root, filepath.FromSlash(path)))
				if err == nil && !info.IsDir() {
					return fmt.Errorf("%s n'est pas couvert par les snapshots et serait perdu", path)
				}
			}
			data, err := readBlob(tx, want.blobID)
			if err != nil {
				return fmt.Errorf("%s : %w", path, err)
			}
			tmp := filepath.Join(staging, strconv.Itoa(len(staged)))
			if err := os.WriteFile(tmp, data, 0644); err != nil {
				return err
			}
			staged[path] = tmp
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("restauration : %w", err)
	}

	// Deletions first: a file may have taken the place of a directory.
	for _, path := range deleted {
		full := filepath.Join(s.root, filepath.FromSlash(path))
		if err := os.Remove(full); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("restauration : %w", err)
		}
		s.removeEmptyParents(path)
	}
	for path, tmp := range staged {
		full := filepath.Join(s.root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			return nil, fmt.Errorf("restauration : %w", err)
		}
		if err := os.Rename(tmp, full); err != nil {
			return nil, fmt.Errorf("restauration : %w", err)
		}
	}

	snap, _, err := s.create(KindRestore, "", author)
	return snap, err
}

// removeEmptyParents removes the directories a deletion left empty, except
// the top-level ones: an empty section would still be listed.
func (s *Store) removeEmptyParents(path string) {
	for dir := pathDir(path); strings.Contains(dir, "/"); dir = pathDir(dir) {
		if os.Remove(filepath.Join(s.root, filepath.FromSlash(dir))) != nil {
			return // not empty
		}
	}
}

func pathDir(path string) string {
	i := strings.LastIndexByte(path, '/')
	return path[:max(i, 0)]
}
