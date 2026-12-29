package auth

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestRateLimiter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		rl := NewRateLimiter(2, time.Minute)
		defer rl.Close()
		for i, want := range []bool{true, true, false, false} {
			if got := rl.Allow("192.0.2.1"); got != want {
				t.Errorf("essai %d : %v, attendu %v", i+1, got, want)
			}
		}
		if !rl.Allow("192.0.2.2") {
			t.Error("chaque adresse a son propre compte")
		}
		time.Sleep(time.Minute + time.Second)
		if !rl.Allow("192.0.2.1") {
			t.Error("les essais doivent être oubliés après une minute")
		}
	})
}
