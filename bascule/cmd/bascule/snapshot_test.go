package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

func run(t *testing.T, cmd func([]string, io.Writer) error, args ...string) string {
	t.Helper()
	var out bytes.Buffer
	if err := cmd(args, &out); err != nil {
		t.Fatalf("%v : %v", args, err)
	}
	return out.String()
}

func TestSnapshotRestoreBackupCommands(t *testing.T) {
	root := t.TempDir()
	page := filepath.Join(root, "content", "blog", "un.md")
	write(t, filepath.Join(root, "site.toml"), "title = 'Test'")
	write(t, page, "bon")
	expect := func(path, want string) {
		t.Helper()
		if got, err := os.ReadFile(path); err != nil || string(got) != want {
			t.Errorf("%s = %q, %v ; attendu %q", path, got, err, want)
		}
	}

	if out := run(t, cmdSnapshot, "--root", root, "--name", "départ"); out != "Snapshot 1 créé.\n" {
		t.Errorf("sortie inattendue : %q", out)
	}
	if out := run(t, cmdSnapshot, "--root", root); out != "Rien n'a changé depuis le snapshot 1.\n" {
		t.Errorf("sortie inattendue : %q", out)
	}

	write(t, page, "erreur")
	run(t, cmdRestore, "--root", root, "--file", "content/blog/un.md", "1")
	expect(page, "bon")
	list := run(t, cmdSnapshot, "list", "--root", root, "--limit", "2")
	if strings.Count(list, "\n") != 3 || !strings.Contains(list, "avant restauration") || strings.Contains(list, "départ") {
		t.Errorf("liste inattendue :\n%s", list)
	}

	copied := filepath.Join(t.TempDir(), "copie.db")
	run(t, cmdBackup, "--root", root, copied)
	data, err := os.ReadFile(copied)
	if err != nil {
		t.Fatal(err)
	}
	empty := t.TempDir()
	write(t, filepath.Join(empty, ".bascule", "snapshots.db"), string(data))
	run(t, cmdRestore, "--root", empty, "1")
	expect(filepath.Join(empty, "content", "blog", "un.md"), "bon")
}

func TestRestoreRefusesAmbiguousArguments(t *testing.T) {
	root := t.TempDir()
	page := filepath.Join(root, "content", "un.md")
	write(t, filepath.Join(root, "site.toml"), "title = 'Test'")
	write(t, page, "avant")
	run(t, cmdSnapshot, "--root", root)
	write(t, page, "après")
	for _, args := range [][]string{
		{"--root", root},
		{"--root", root, "abc"},
		{"--root", root, "1", "2"},
		{"--root", root, "--file", "", "1"},
	} {
		if err := cmdRestore(args, io.Discard); err == nil {
			t.Errorf("%v doit être refusé", args)
		}
	}
	if got, _ := os.ReadFile(page); string(got) != "après" {
		t.Errorf("le site a été modifié : %q", got)
	}
	// Une option placée après le numéro compte aussi.
	run(t, cmdRestore, "--root", root, "1", "--file", "site.toml")
	if got, _ := os.ReadFile(page); string(got) != "après" {
		t.Errorf("--file a été ignoré : %q", got)
	}
}

func TestCommandsLeaveOtherDirectoriesAlone(t *testing.T) {
	dir := t.TempDir()
	if err := cmdSnapshot([]string{"--root", dir}, io.Discard); err == nil {
		t.Error("un dossier quelconque doit être refusé")
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("fichiers créés : %v", entries)
	}
}
