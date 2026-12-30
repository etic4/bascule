//go:build linux || darwin || freebsd || netbsd || openbsd || dragonfly

package media

import (
	"errors"
	"os"
	"syscall"
)

// lockProgram waits until no other process holds this lock, and returns what
// releases it. The locked file is the program itself, the only one that all the
// sites can open, whatever their user. Without it, the work goes on unlocked.
func lockProgram() (unlock func()) {
	path, err := os.Executable()
	if err != nil {
		return func() {}
	}
	return lockFile(path)
}

func lockFile(path string) (unlock func()) {
	file, err := os.Open(path)
	if err != nil {
		return func() {}
	}
	for {
		if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX); !errors.Is(err, syscall.EINTR) {
			break
		}
	}
	return func() { file.Close() }
}
