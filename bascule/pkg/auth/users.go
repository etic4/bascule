package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"bascule/pkg/atomicfile"
)

var (
	ErrUserExists   = errors.New("ce nom d'utilisateur est déjà pris")
	ErrUserNotFound = errors.New("utilisateur introuvable")
	errNotLoaded    = errors.New("users.json n'a pas pu être lu : il n'est pas modifié")
)

// User represents a user account.
type User struct {
	Username string `json:"username"`
	Hash     string `json:"hash"`
	Role     string `json:"role"` // "admin" or "editor"
}

// UserStore manages users persisted in a JSON file.
type UserStore struct {
	path  string
	users []User
	// unread is true when the file exists but could not be read: writing it
	// would delete the accounts it contains.
	unread bool
	mu     sync.RWMutex
}

// NewUserStore creates a user store backed by a JSON file.
func NewUserStore(root string) *UserStore {
	return &UserStore{
		path: filepath.Join(root, ".bascule", "users.json"),
	}
}

// Load reads users from the JSON file.
// Falls back to legacy root/users.json and migrates it to .bascule/.
func (s *UserStore) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.unread = true
	data, err := os.ReadFile(s.path)
	if err != nil && os.IsNotExist(err) {
		// Fallback: try legacy path at project root
		legacyPath := filepath.Join(filepath.Dir(filepath.Dir(s.path)), "users.json")
		data, err = os.ReadFile(legacyPath)
		if err == nil {
			// Migrate: write to .bascule/ then remove legacy
			os.MkdirAll(filepath.Dir(s.path), 0700)
			if wErr := os.WriteFile(s.path, data, 0600); wErr == nil {
				os.Remove(legacyPath)
				log.Printf("migration : users.json déplacé vers .bascule/")
			}
		}
	}
	if err != nil {
		if os.IsNotExist(err) {
			s.users, s.unread = nil, false
			return nil
		}
		return fmt.Errorf("erreur lecture users.json : %w", err)
	}
	var users []User
	if err := json.Unmarshal(data, &users); err != nil {
		return fmt.Errorf("%s est illisible : %w", s.path, err)
	}
	s.users, s.unread = users, false
	return nil
}

// FindUser returns a copy of a user, or nil if not found.
func (s *UserStore) FindUser(username string) *User {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for i := range s.users {
		if s.users[i].Username == username {
			user := s.users[i]
			return &user
		}
	}
	return nil
}

// CreateUser adds a new user. Returns error if username already exists.
func (s *UserStore) CreateUser(username, password, role string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, u := range s.users {
		if u.Username == username {
			return fmt.Errorf("%w : %s", ErrUserExists, username)
		}
	}

	hash, err := HashPassword(password)
	if err != nil {
		return fmt.Errorf("erreur hachage mot de passe : %w", err)
	}

	return s.replace(append(slices.Clone(s.users), User{Username: username, Hash: hash, Role: role}))
}

// DeleteUser removes a user by username.
func (s *UserStore) DeleteUser(username string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, u := range s.users {
		if u.Username == username {
			return s.replace(slices.Delete(slices.Clone(s.users), i, i+1))
		}
	}
	return fmt.Errorf("%w : %s", ErrUserNotFound, username)
}

// ListUsers returns all usernames and roles (no hashes).
func (s *UserStore) ListUsers() []map[string]string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := []map[string]string{}
	for _, u := range s.users {
		result = append(result, map[string]string{
			"username": u.Username,
			"role":     u.Role,
		})
	}
	return result
}

// ChangePassword updates the password for a given user.
func (s *UserStore) ChangePassword(username, newPassword string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.users {
		if s.users[i].Username == username {
			hash, err := HashPassword(newPassword)
			if err != nil {
				return fmt.Errorf("erreur hachage mot de passe : %w", err)
			}
			users := slices.Clone(s.users)
			users[i].Hash = hash
			return s.replace(users)
		}
	}
	return fmt.Errorf("%w : %s", ErrUserNotFound, username)
}

// HasUsers returns true if at least one user exists.
func (s *UserStore) HasUsers() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.users) > 0
}

// replace saves the accounts, then uses them. If they cannot be saved, nothing
// changes.
func (s *UserStore) replace(users []User) error {
	if s.unread {
		return errNotLoaded
	}
	data, err := json.MarshalIndent(users, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0700); err != nil {
		return err
	}
	if err := atomicfile.WriteFile(s.path, data, 0600); err != nil {
		return err
	}
	s.users = users
	return nil
}
