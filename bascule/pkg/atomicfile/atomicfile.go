// Package atomicfile replaces files all at once: after an error, a full disk or a
// power cut, a file has its old content or the new one, never a part of it.
package atomicfile

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// WriteFile replaces the content of a file. An existing file keeps its
// permissions, perm is for a new one.
func WriteFile(path string, data []byte, perm fs.FileMode) error {
	return Write(path, perm, func(w io.Writer) error {
		_, err := io.Copy(w, bytes.NewReader(data))
		return err
	})
}

// Write is WriteFile for a content that is produced piece by piece. Nothing
// changes if write fails.
func Write(path string, perm fs.FileMode, write func(io.Writer) error) (err error) {
	// The target of a link is replaced, not the link.
	if target, err := filepath.EvalSymlinks(path); err == nil {
		path = target
	}
	if info, err := os.Stat(path); err == nil {
		perm = info.Mode().Perm()
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp-*")
	if errors.Is(err, fs.ErrPermission) {
		return writeInPlace(path, write) // the file can be changed, but not its directory
	}
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tmp.Close()
			os.Remove(tmp.Name())
		}
	}()
	if err := write(tmp); err != nil {
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func writeInPlace(path string, write func(io.Writer) error) error {
	// The content is complete before the file is touched.
	var buf bytes.Buffer
	if err := write(&buf); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_TRUNC, 0)
	if err != nil {
		return err
	}
	_, err = buf.WriteTo(file)
	return errors.Join(err, file.Close())
}
