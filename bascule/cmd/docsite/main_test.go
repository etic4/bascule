package main

import (
	"os"
	"path/filepath"
	"testing"
)

// The documentation of the repository has no broken link, and none of its pages
// is forgotten.
func TestDocumentation(t *testing.T) {
	out := filepath.Join(t.TempDir(), "site")
	for range 2 { // the second one replaces the first
		if err := run("../../../doc", "../../../site", out); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(filepath.Join(out, "public", "reference", "limites", "index.html")); err != nil {
		t.Error(err)
	}
}

func TestLinks(t *testing.T) {
	doc := t.TempDir()
	if err := os.Mkdir(filepath.Join(doc, "a"), 0755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"README.md", "a/README.md", "a/b.md"} {
		if err := os.WriteFile(filepath.Join(doc, name), []byte("# T\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	c := converter{doc: doc}
	for text, want := range map[string]string{
		"[x](b.md) et [`y`](../README.md)":        "[x](@/a/b) et [`y`](@/)",
		"[x](README.md)":                          "[x](@/a)",
		"[x](b.md#été-à-la-plage)":                "[x](/a/b/#ete-a-la-plage)",
		"[x](https://a.fr/b.md) [y](#z)":          "[x](https://a.fr/b.md) [y](#z)",
		"`[x](rien.md)`":                          "`[x](rien.md)`",
		"```md\n[x](rien.md)\n```\n[x](b.md)":     "```md\n[x](rien.md)\n```\n[x](@/a/b)",
		"````md\n```\n[x](n.md)\n````\n[x](b.md)": "````md\n```\n[x](n.md)\n````\n[x](@/a/b)",
	} {
		if got, err := c.convertLinks(text, "a"); err != nil || got != want {
			t.Errorf("%q: %q, %v, want %q", text, got, err, want)
		}
	}
	for _, text := range []string{"[x](rien.md)", "[x](../../ailleurs.md)"} {
		if _, err := c.convertLinks(text, "a"); err == nil {
			t.Errorf("%q: the broken link is not reported", text)
		}
	}
}

func TestKeepsOtherDirectories(t *testing.T) {
	out := t.TempDir()
	file := filepath.Join(out, "important.txt")
	if err := os.WriteFile(file, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := writeSite("../../../doc", "../../../site", out); err == nil {
		t.Error("a directory that is not a site must not be replaced")
	}
	if _, err := os.Stat(file); err != nil {
		t.Error(err)
	}
}
