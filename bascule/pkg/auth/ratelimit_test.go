package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
)

func TestRateLimiterAllow(t *testing.T) {
	rl := NewRateLimiter(3, 1*time.Minute)
	e := echo.New()

	for i := 0; i < 3; i++ {
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		handler := rl.RateLimitMiddleware()(func(c echo.Context) error {
			return c.String(http.StatusOK, "ok")
		})

		handler(c)
		if rec.Code != http.StatusOK {
			t.Errorf("attempt %d: status = %d, want 200", i+1, rec.Code)
		}
	}
}

func TestRateLimiterBlock(t *testing.T) {
	rl := NewRateLimiter(2, 1*time.Minute)
	e := echo.New()

	ok := func(c echo.Context) error { return c.String(http.StatusOK, "ok") }
	mw := rl.RateLimitMiddleware()

	// Use up the limit
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		rec := httptest.NewRecorder()
		mw(ok)(e.NewContext(req, rec))
	}

	// Third attempt should be blocked
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	rec := httptest.NewRecorder()
	mw(ok)(e.NewContext(req, rec))
	if rec.Code != http.StatusTooManyRequests {
		t.Errorf("status = %d, want 429", rec.Code)
	}
}

func TestRateLimiterWindowReset(t *testing.T) {
	rl := NewRateLimiter(1, 10*time.Millisecond)
	e := echo.New()

	ok := func(c echo.Context) error { return c.String(http.StatusOK, "ok") }
	mw := rl.RateLimitMiddleware()

	// Use up the limit
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	rec := httptest.NewRecorder()
	mw(ok)(e.NewContext(req, rec))

	// Wait for window to expire
	time.Sleep(15 * time.Millisecond)

	// Should be allowed again
	req = httptest.NewRequest(http.MethodPost, "/", nil)
	rec = httptest.NewRecorder()
	mw(ok)(e.NewContext(req, rec))
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d after window reset, want 200", rec.Code)
	}
}
