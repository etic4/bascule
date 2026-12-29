package auth

import (
	"net/http"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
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

// RateLimitMiddleware returns Echo middleware that limits requests per IP.
func (rl *RateLimiter) RateLimitMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			ip := c.RealIP()

			rl.mu.Lock()
			entry, ok := rl.entries[ip]
			now := time.Now()

			if !ok || now.After(entry.resetAt) {
				rl.entries[ip] = &rateLimitEntry{
					attempts: 1,
					resetAt:  now.Add(rl.window),
				}
				rl.mu.Unlock()
				return next(c)
			}

			if entry.attempts >= rl.max {
				rl.mu.Unlock()
				return c.JSON(http.StatusTooManyRequests, map[string]string{
					"error": "trop de tentatives, réessayez plus tard",
				})
			}

			entry.attempts++
			rl.mu.Unlock()
			return next(c)
		}
	}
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
