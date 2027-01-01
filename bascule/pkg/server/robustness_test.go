package server

import (
	"os"
	"path/filepath"
	"testing"
)

func TestServerRefusesUnreadableAccounts(t *testing.T) {
	dir := createTestSite(t)
	os.MkdirAll(filepath.Join(dir, ".bascule"), 0700)
	os.WriteFile(filepath.Join(dir, ".bascule", "users.json"), []byte("{"), 0600)
	if _, err := NewServer(dir); err == nil {
		t.Error("l'administration demanderait de créer un premier compte")
	}
}
