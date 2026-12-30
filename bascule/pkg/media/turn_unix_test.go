//go:build linux || darwin || freebsd || netbsd || openbsd || dragonfly

package media

import (
	"os"
	"testing"
	"time"
)

// Two openings of a file exclude each other as two processes would.
func TestImagesWaitForOtherProcesses(t *testing.T) {
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	unlock := lockFile(program) // held by another site
	done := make(chan struct{})
	go func() {
		inTurn(func() error { return nil })
		close(done)
	}()
	select {
	case <-done:
		t.Fatal("the image did not wait")
	case <-time.After(100 * time.Millisecond):
	}
	unlock()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the image is still waiting")
	}
}
