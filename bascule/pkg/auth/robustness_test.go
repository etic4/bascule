package auth

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Un fichier de comptes illisible ne doit jamais être remplacé par un fichier
// qui ne contient que le nouveau compte.
func TestUnreadableUsersAreNotReplaced(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, ".bascule", "users.json")
	os.MkdirAll(filepath.Dir(file), 0700)
	os.WriteFile(file, []byte(`[{"username":"lea",`), 0600)

	store := NewUserStore(dir)
	if err := store.Load(); err == nil {
		t.Fatal("un fichier illisible doit être signalé")
	}
	if err := store.CreateUser("intrus", "secret", "admin"); err == nil {
		t.Error("un compte a été créé")
	}
	if data, _ := os.ReadFile(file); string(data) != `[{"username":"lea",` {
		t.Errorf("fichier des comptes remplacé : %s", data)
	}
}

func TestPasswordTooLong(t *testing.T) {
	store := NewUserStore(t.TempDir())
	err := store.CreateUser("lea", strings.Repeat("a", 73), "admin")
	if !errors.Is(err, ErrPasswordTooLong) {
		t.Errorf("erreur = %v", err)
	}
	if store.HasUsers() {
		t.Error("le compte a été créé")
	}
	if err := store.CreateUser("lea", strings.Repeat("a", 72), "admin"); err != nil {
		t.Error(err)
	}
}

// Un enregistrement impossible ne change pas non plus les comptes en mémoire.
func TestFailedSaveChangesNothing(t *testing.T) {
	dir := t.TempDir()
	store := NewUserStore(dir)
	if err := store.CreateUser("lea", "ancien", "admin"); err != nil {
		t.Fatal(err)
	}
	// Un dossier à la place du fichier empêche de l'écrire.
	file := filepath.Join(dir, ".bascule", "users.json")
	os.Remove(file)
	os.MkdirAll(filepath.Join(file, "x"), 0700)

	if store.CreateUser("max", "secret", "editor") == nil || store.ChangePassword("lea", "nouveau") == nil || store.DeleteUser("lea") == nil {
		t.Error("l'échec n'est pas signalé")
	}
	if store.FindUser("max") != nil {
		t.Error("max a été créé")
	}
	if user := store.FindUser("lea"); user == nil || !VerifyPassword(user.Hash, "ancien") {
		t.Error("le compte de lea a changé")
	}
}

func TestListAndChangePassword(t *testing.T) {
	dir := t.TempDir()
	store := NewUserStore(dir)
	store.CreateUser("lea", "ancien", "admin")
	store.CreateUser("max", "secret", "editor")
	if list := store.ListUsers(); len(list) != 2 || list[1]["username"] != "max" || list[1]["role"] != "editor" || list[0]["hash"] != "" {
		t.Errorf("liste = %v", list)
	}
	if err := store.ChangePassword("lea", "nouveau"); err != nil {
		t.Fatal(err)
	}
	if err := store.ChangePassword("personne", "x"); !errors.Is(err, ErrUserNotFound) {
		t.Errorf("erreur = %v", err)
	}
	again := NewUserStore(dir)
	if err := again.Load(); err != nil {
		t.Fatal(err)
	}
	if user := again.FindUser("lea"); user == nil || !VerifyPassword(user.Hash, "nouveau") {
		t.Error("le nouveau mot de passe n'est pas enregistré")
	}
}

func TestRateLimiterForgets(t *testing.T) {
	limiter := NewRateLimiter(1, time.Millisecond)
	defer limiter.Close()
	limiter.Allow("a")
	time.Sleep(5 * time.Millisecond)
	limiter.CleanExpired()
	if len(limiter.entries) != 0 || !limiter.Allow("a") {
		t.Error("les essais anciens doivent être oubliés")
	}
}
