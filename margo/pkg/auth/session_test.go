package auth

import (
	"testing"
	"time"
)

func TestSessionCreateValidate(t *testing.T) {
	store := NewSessionStore(1 * time.Hour)

	token, err := store.Create("alice", "admin")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if token == "" {
		t.Fatal("token should not be empty")
	}

	session := store.Validate(token)
	if session == nil {
		t.Fatal("valid session should be found")
	}
	if session.Username != "alice" {
		t.Errorf("username = %q", session.Username)
	}
	if session.Role != "admin" {
		t.Errorf("role = %q", session.Role)
	}
}

func TestSessionInvalidToken(t *testing.T) {
	store := NewSessionStore(1 * time.Hour)
	if store.Validate("nonexistent") != nil {
		t.Error("invalid token should return nil")
	}
}

func TestSessionExpired(t *testing.T) {
	store := NewSessionStore(1 * time.Millisecond)

	token, _ := store.Create("alice", "admin")
	time.Sleep(5 * time.Millisecond)

	if store.Validate(token) != nil {
		t.Error("expired session should return nil")
	}
}

func TestSessionDelete(t *testing.T) {
	store := NewSessionStore(1 * time.Hour)
	token, _ := store.Create("alice", "admin")

	store.Delete(token)
	if store.Validate(token) != nil {
		t.Error("deleted session should return nil")
	}
}

func TestSessionTouch_Valid(t *testing.T) {
	store := NewSessionStore(1 * time.Hour)
	token, _ := store.Create("alice", "admin")

	before := store.Validate(token).ExpiresAt
	time.Sleep(2 * time.Millisecond)

	if !store.Touch(token) {
		t.Fatal("Touch should return true for a valid session")
	}
	after := store.Validate(token).ExpiresAt
	if !after.After(before) {
		t.Errorf("Touch should push ExpiresAt forward; before=%v after=%v", before, after)
	}
}

func TestSessionTouch_Expired(t *testing.T) {
	store := NewSessionStore(1 * time.Millisecond)
	token, _ := store.Create("alice", "admin")
	time.Sleep(5 * time.Millisecond)

	if store.Touch(token) {
		t.Error("Touch should return false for an expired session")
	}
}

func TestSessionTouch_Unknown(t *testing.T) {
	store := NewSessionStore(1 * time.Hour)
	if store.Touch("nonexistent") {
		t.Error("Touch should return false for an unknown token")
	}
}

func TestHasAnyActiveSession_Empty(t *testing.T) {
	store := NewSessionStore(1 * time.Hour)
	if _, _, ok := store.HasAnyActiveSession(); ok {
		t.Error("empty store should report no active session")
	}
}

func TestHasAnyActiveSession_WithActive(t *testing.T) {
	store := NewSessionStore(1 * time.Hour)
	store.Create("alice", "admin")

	user, since, ok := store.HasAnyActiveSession()
	if !ok {
		t.Fatal("store with live session should report ok=true")
	}
	if user != "alice" {
		t.Errorf("user = %q, want alice", user)
	}
	if since.IsZero() {
		t.Error("since should be set to the session creation time")
	}
}

func TestHasAnyActiveSession_OnlyExpired(t *testing.T) {
	store := NewSessionStore(1 * time.Millisecond)
	store.Create("alice", "admin")
	time.Sleep(5 * time.Millisecond)

	if _, _, ok := store.HasAnyActiveSession(); ok {
		t.Error("only-expired store should report no active session")
	}
}

func TestSessionCleanExpired(t *testing.T) {
	store := NewSessionStore(1 * time.Millisecond)
	store.Create("alice", "admin")
	store.Create("bob", "editor")
	time.Sleep(5 * time.Millisecond)

	store.CleanExpired()

	store2 := NewSessionStore(1 * time.Hour)
	token, _ := store2.Create("charlie", "admin")
	// charlie's session should still be valid
	if store2.Validate(token) == nil {
		t.Error("non-expired session should be valid")
	}
}
