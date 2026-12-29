package snapshot

import (
	"database/sql"
	"encoding/json"
	"time"
)

// Activity is a change made by a user through the admin.
type Activity struct {
	ID      int64     `json:"id"`
	Date    time.Time `json:"date"`
	Author  string    `json:"author"`
	Message string    `json:"message"`
	Files   []string  `json:"files"`
}

// AddActivity records a change in the activity log.
func (s *Store) AddActivity(author, message string, files []string) error {
	if files == nil {
		files = []string{} // not null in JSON
	}
	list, err := json.Marshal(files)
	if err != nil {
		return err
	}
	return s.inTx(func(tx *sql.Tx) error {
		_, err := tx.Exec("INSERT INTO activity (created_at, author, message, files) VALUES (?, ?, ?, ?)",
			s.now().UnixMilli(), author, message, string(list))
		return err
	})
}

// RecentActivity returns the last recorded changes, newest first.
func (s *Store) RecentActivity(limit int) (list []Activity, err error) {
	err = s.inTx(func(tx *sql.Tx) error {
		list, err = queryAll(tx, scanActivity,
			"SELECT id, created_at, author, message, files FROM activity ORDER BY id DESC LIMIT ?", limit)
		return err
	})
	return list, err
}

func scanActivity(rows *sql.Rows) (Activity, error) {
	var a Activity
	var createdAt int64
	var files string
	if err := rows.Scan(&a.ID, &createdAt, &a.Author, &a.Message, &files); err != nil {
		return a, err
	}
	a.Date = time.UnixMilli(createdAt)
	return a, json.Unmarshal([]byte(files), &a.Files)
}
