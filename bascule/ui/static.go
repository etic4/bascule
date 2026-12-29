package ui

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"net/http"
	"time"
)

// Static serves the files of static/. The browser asks each time whether they
// changed: a new version of Bascule is applied at once.
func (u *UI) Static(w http.ResponseWriter, r *http.Request, name string) {
	name = "static/" + name
	data, err := fs.ReadFile(u.fsys, name) // refuses names that leave static/
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("ETag", fmt.Sprintf(`"%x"`, sha256.Sum256(data)))
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(data))
}
