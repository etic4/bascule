package auth

import (
	"os"
	"path/filepath"
	"testing"
)

func TestUserStore(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, ".bascule"), 0700)
	store := NewUserStore(dir)

	// Load empty
	err := store.Load()
	if err != nil {
		t.Fatalf("Load empty: %v", err)
	}
	if store.HasUsers() {
		t.Error("should have no users initially")
	}

	// Create user
	err = store.CreateUser("alice", "password123", "admin")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	if !store.HasUsers() {
		t.Error("should have users after create")
	}

	// Find user
	user := store.FindUser("alice")
	if user == nil {
		t.Fatal("alice should exist")
	}
	if user.Role != "admin" {
		t.Errorf("role = %q, want 'admin'", user.Role)
	}
	if !VerifyPassword(user.Hash, "password123") {
		t.Error("password should verify")
	}

	// Duplicate
	err = store.CreateUser("alice", "other", "editor")
	if err == nil {
		t.Error("duplicate username should fail")
	}

	// Persist and reload
	store2 := NewUserStore(dir)
	store2.Load()
	user2 := store2.FindUser("alice")
	if user2 == nil {
		t.Fatal("alice should persist after reload")
	}

	// Delete
	err = store.DeleteUser("alice")
	if err != nil {
		t.Fatalf("DeleteUser: %v", err)
	}
	if store.FindUser("alice") != nil {
		t.Error("alice should be deleted")
	}

	// Delete nonexistent
	err = store.DeleteUser("bob")
	if err == nil {
		t.Error("deleting nonexistent user should fail")
	}
}

func TestUserStoreFilePermissions(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, ".bascule"), 0700)
	store := NewUserStore(dir)
	store.CreateUser("test", "pass", "admin")

	info, err := os.Stat(filepath.Join(dir, ".bascule", "users.json"))
	if err != nil {
		t.Fatal(err)
	}
	perm := info.Mode().Perm()
	if perm != 0600 {
		t.Errorf("users.json permissions = %o, want 0600", perm)
	}
}

func TestUserStoreLegacyFallback(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, ".bascule"), 0700)

	// Write users.json at legacy root location
	legacy := `[{"username":"bob","hash":"$2a$12$test","role":"admin"}]`
	os.WriteFile(filepath.Join(dir, "users.json"), []byte(legacy), 0600)

	store := NewUserStore(dir)
	if err := store.Load(); err != nil {
		t.Fatalf("Load with legacy fallback: %v", err)
	}

	user := store.FindUser("bob")
	if user == nil {
		t.Fatal("bob should be loaded from legacy path")
	}

	// Legacy file should be removed after migration
	if _, err := os.Stat(filepath.Join(dir, "users.json")); !os.IsNotExist(err) {
		t.Error("legacy users.json should be removed after migration")
	}

	// New file should exist in .bascule/
	if _, err := os.Stat(filepath.Join(dir, ".bascule", "users.json")); err != nil {
		t.Errorf(".bascule/users.json should exist: %v", err)
	}
}

// create-admin est lancé sur un site neuf, avant tout démarrage du serveur.
func TestCreateUserOnNewSite(t *testing.T) {
	dir := t.TempDir()
	if err := NewUserStore(dir).CreateUser("alice", "secret", "admin"); err != nil {
		t.Fatal(err)
	}
	store := NewUserStore(dir)
	if err := store.Load(); err != nil {
		t.Fatal(err)
	}
	if store.FindUser("alice") == nil {
		t.Error("compte non enregistré")
	}
	info, err := os.Stat(filepath.Join(dir, ".bascule"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0700 {
		t.Errorf("permissions de .bascule = %o, attendu 0700", info.Mode().Perm())
	}
}
