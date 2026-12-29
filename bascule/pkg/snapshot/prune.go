package snapshot

import (
	"database/sql"
	"time"
)

// Prune deletes the snapshots older than keep and returns how many. Named
// snapshots are always kept, as is the state the site was in keep ago: what
// has been replaced since can therefore always be restored.
func (s *Store) Prune(keep time.Duration) (int, error) {
	var deleted int64
	err := s.inTx(func(tx *sql.Tx) error {
		limit := s.now().Add(-keep).UnixMilli()
		res, err := tx.Exec(`DELETE FROM snapshots WHERE created_at < ? AND name = ''
			AND id <> (SELECT max(id) FROM snapshots WHERE created_at < ?)`, limit, limit)
		if err != nil {
			return err
		}
		if deleted, err = res.RowsAffected(); err != nil || deleted == 0 {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM versions WHERE last_id IS NOT NULL
			AND NOT EXISTS (SELECT 1 FROM snapshots WHERE id BETWEEN first_id AND last_id)`); err != nil {
			return err
		}
		_, err = tx.Exec("DELETE FROM blobs WHERE NOT EXISTS (SELECT 1 FROM versions WHERE blob_id = blobs.id)")
		return err
	})
	if err != nil || deleted == 0 {
		return 0, err
	}
	return int(deleted), s.releaseSpace()
}

// releaseSpace gives the freed pages back to the disk. The pragma frees one
// page per step, and only a query is stepped to its end.
func (s *Store) releaseSpace() error {
	rows, err := s.db.Query("PRAGMA incremental_vacuum")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
	}
	return rows.Err()
}
