package auth

import (
	"sync"
	"time"
)

type rateLimitEntry struct {
	attempts int
	resetAt  time.Time
}

// RateLimiter limits login attempts per IP.
type RateLimiter struct {
	entries map[string]*rateLimitEntry
	mu      sync.Mutex
	max     int
	window  time.Duration
	done    chan struct{}
}

// NewRateLimiter creates a rate limiter.
// A background goroutine cleans expired entries every 10 minutes.
// Call Close() to stop the goroutine.
func NewRateLimiter(max int, window time.Duration) *RateLimiter {
	rl := &RateLimiter{
		entries: make(map[string]*rateLimitEntry),
		max:     max,
		window:  window,
		done:    make(chan struct{}),
	}
	go rl.cleanupLoop()
	return rl
}

// Close stops the background cleanup goroutine.
func (rl *RateLimiter) Close() {
	close(rl.done)
}

func (rl *RateLimiter) cleanupLoop() {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			rl.CleanExpired()
		case <-rl.done:
			return
		}
	}
}

// Allow counts an attempt and tells if it is within the limit.
func (rl *RateLimiter) Allow(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	now := time.Now()
	entry, ok := rl.entries[ip]
	if !ok || now.After(entry.resetAt) {
		rl.entries[ip] = &rateLimitEntry{attempts: 1, resetAt: now.Add(rl.window)}
		return true
	}
	if entry.attempts >= rl.max {
		return false
	}
	entry.attempts++
	return true
}

// CleanExpired removes expired entries from the rate limiter.
func (rl *RateLimiter) CleanExpired() {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	now := time.Now()
	for ip, entry := range rl.entries {
		if now.After(entry.resetAt) {
			delete(rl.entries, ip)
		}
	}
}
