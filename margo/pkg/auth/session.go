package auth

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

// Session represents an active user session.
type Session struct {
	Token     string
	Username  string
	Role      string
	CreatedAt time.Time
	ExpiresAt time.Time
}

// SessionStore manages active sessions in memory.
type SessionStore struct {
	sessions map[string]*Session
	mu       sync.RWMutex
	ttl      time.Duration
	done     chan struct{}
}

// NewSessionStore creates a session store with the given TTL.
// A background goroutine cleans expired sessions every 10 minutes.
// Call Close() to stop the goroutine.
func NewSessionStore(ttl time.Duration) *SessionStore {
	s := &SessionStore{
		sessions: make(map[string]*Session),
		ttl:      ttl,
		done:     make(chan struct{}),
	}
	go s.cleanupLoop()
	return s
}

// Close stops the background cleanup goroutine.
func (s *SessionStore) Close() {
	close(s.done)
}

func (s *SessionStore) cleanupLoop() {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			s.CleanExpired()
		case <-s.done:
			return
		}
	}
}

// Create creates a new session for a user. Returns the session token.
func (s *SessionStore) Create(username, role string) (string, error) {
	token, err := generateToken()
	if err != nil {
		return "", err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	s.sessions[token] = &Session{
		Token:     token,
		Username:  username,
		Role:      role,
		CreatedAt: now,
		ExpiresAt: now.Add(s.ttl),
	}
	return token, nil
}

// Validate checks if a token is valid and returns the session.
func (s *SessionStore) Validate(token string) *Session {
	s.mu.RLock()
	defer s.mu.RUnlock()

	session, ok := s.sessions[token]
	if !ok {
		return nil
	}
	if time.Now().After(session.ExpiresAt) {
		return nil
	}
	return session
}

// Delete removes a session by token.
func (s *SessionStore) Delete(token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, token)
}

// Touch extends the expiration of a live session to now + ttl.
// Returns false if the token is unknown or the session has already expired.
func (s *SessionStore) Touch(token string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.sessions[token]
	if !ok {
		return false
	}
	now := time.Now()
	if now.After(sess.ExpiresAt) {
		return false
	}
	sess.ExpiresAt = now.Add(s.ttl)
	return true
}

// HasAnyActiveSession returns the username and creation time of any
// non-expired session, or ("", zero, false) if the store holds none.
// Used by the login handler to enforce a single-session-at-a-time lock.
func (s *SessionStore) HasAnyActiveSession() (string, time.Time, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	now := time.Now()
	for _, sess := range s.sessions {
		if now.Before(sess.ExpiresAt) {
			return sess.Username, sess.CreatedAt, true
		}
	}
	return "", time.Time{}, false
}

// CleanExpired removes all expired sessions.
func (s *SessionStore) CleanExpired() {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	for token, session := range s.sessions {
		if now.After(session.ExpiresAt) {
			delete(s.sessions, token)
		}
	}
}

func generateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
