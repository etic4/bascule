//go:build !(linux || darwin || freebsd || netbsd || openbsd || dragonfly)

package media

// lockProgram does nothing: here, only the images of one process wait for each
// other.
func lockProgram() (unlock func()) { return func() {} }
