package server

import (
	"bytes"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnsureGitignoreCreatesFile(t *testing.T) {
	dir := t.TempDir()
	ensureGitignore(dir)

	data, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		t.Fatalf("expected .gitignore to be created: %v", err)
	}

	content := string(data)
	for _, entry := range requiredIgnores {
		if !strings.Contains(content, entry) {
			t.Errorf("missing entry %q in .gitignore", entry)
		}
	}
}

func TestEnsureGitignorePatchesExisting(t *testing.T) {
	dir := t.TempDir()
	// Write a partial .gitignore (missing .bascule/)
	os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("public/\n"), 0644)

	ensureGitignore(dir)

	data, _ := os.ReadFile(filepath.Join(dir, ".gitignore"))
	content := string(data)

	for _, entry := range requiredIgnores {
		if !strings.Contains(content, entry) {
			t.Errorf("missing entry %q after patching", entry)
		}
	}

	// public/ should appear only once
	if strings.Count(content, "public/") != 1 {
		t.Error("public/ should not be duplicated")
	}
}

func TestEnsureGitignoreLogsAddedEntries(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".gitignore")
	if err := os.WriteFile(path, []byte("public/\n"), 0644); err != nil {
		t.Fatalf("write partial .gitignore: %v", err)
	}

	var logs bytes.Buffer
	previousWriter := log.Writer()
	previousFlags := log.Flags()
	log.SetOutput(&logs)
	log.SetFlags(0)
	t.Cleanup(func() {
		log.SetOutput(previousWriter)
		log.SetFlags(previousFlags)
	})

	ensureGitignore(dir)

	want := "gitignore : entrées ajoutées dans " + path + " : .preview/, .bascule/, bascule.defaults.toml\n"
	if logs.String() != want {
		t.Fatalf("log = %q, want %q", logs.String(), want)
	}
}

func TestEnsureGitignoreNoopWhenComplete(t *testing.T) {
	dir := t.TempDir()
	original := "public/\n.preview/\n.bascule/\nbascule.defaults.toml\n"
	os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(original), 0644)

	ensureGitignore(dir)

	data, _ := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if string(data) != original {
		t.Error("file should not be modified when already complete")
	}
}
