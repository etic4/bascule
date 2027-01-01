package atomicfile

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func check(t *testing.T, path, want string, perm os.FileMode) {
	t.Helper()
	data, err := os.ReadFile(path)
	info, _ := os.Stat(path)
	if err != nil || string(data) != want || info.Mode().Perm() != perm {
		t.Errorf("%s = %q, %v, %v ; attendu %q, %v", path, data, info, err, want, perm)
	}
}

func TestWriteFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.md")
	if err := WriteFile(path, []byte("un"), 0600); err != nil {
		t.Fatal(err)
	}
	check(t, path, "un", 0600)
	os.Chmod(path, 0664)
	if err := WriteFile(path, []byte("deux"), 0600); err != nil {
		t.Fatal(err)
	}
	check(t, path, "deux", 0664)

	failure := errors.New("panne")
	err := Write(path, 0600, func(w io.Writer) error { io.WriteString(w, "à moitié"); return failure })
	if !errors.Is(err, failure) {
		t.Errorf("erreur = %v", err)
	}
	check(t, path, "deux", 0664)
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("fichiers laissés : %v", entries)
	}
	if err := WriteFile(filepath.Join(dir, "absent", "a.md"), nil, 0600); err == nil {
		t.Error("un dossier absent doit être signalé")
	}
}

func TestLinksAreKept(t *testing.T) {
	dir := t.TempDir()
	target, link := filepath.Join(dir, "cible"), filepath.Join(dir, "lien")
	os.WriteFile(target, []byte("un"), 0644)
	if err := os.Symlink(target, link); err != nil {
		t.Skip(err)
	}
	if err := WriteFile(link, []byte("deux"), 0644); err != nil {
		t.Fatal(err)
	}
	check(t, target, "deux", 0644)
	if info, _ := os.Lstat(link); info.Mode()&os.ModeSymlink == 0 {
		t.Error("le lien a été remplacé")
	}
}

func TestReadOnlyDirectory(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root écrit partout")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "a.md")
	os.WriteFile(path, []byte("un, plus long"), 0644)
	os.Chmod(dir, 0555)
	defer os.Chmod(dir, 0755)
	if err := WriteFile(path, []byte("deux"), 0644); err != nil {
		t.Fatal(err)
	}
	check(t, path, "deux", 0644)
}
