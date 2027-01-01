package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestInitOptionsAroundDirectory(t *testing.T) {
	for _, before := range []bool{true, false} {
		dir := filepath.Join(t.TempDir(), "site")
		args := []string{dir, "--template", "blog"}
		if before {
			args = []string{"--template", "blog", dir}
		}
		if out := run(t, cmdInit, args...); !strings.Contains(out, "modèle : blog") {
			t.Errorf("%v : %s", args, out)
		}
		want, err := os.ReadFile("../../pkg/starter/templates/blog/site.toml")
		if err != nil {
			t.Fatal(err)
		}
		if got, err := os.ReadFile(filepath.Join(dir, "site.toml")); err != nil || !bytes.Equal(got, want) {
			t.Errorf("%v : ce n'est pas le modèle blog (%v)", args, err)
		}
		if err := cmdInit(args, io.Discard); err == nil {
			t.Error("un dossier qui n'est pas vide doit être refusé")
		}
	}
	for _, args := range [][]string{{}, {"a", "b"}} {
		if err := cmdInit(args, io.Discard); err == nil {
			t.Errorf("%v doit être refusé", args)
		}
	}
}

func TestParseArgs(t *testing.T) {
	fs := newFlags("restore")
	root := rootFlag(fs)
	got, err := parseArgs(fs, []string{"a", "--root", "x", "b", "--", "--root"})
	if want := []string{"a", "b", "--root"}; err != nil || !slices.Equal(got, want) || *root != "x" {
		t.Errorf("%q, %v, root %q", got, err, *root)
	}
	for option, want := range map[string]string{"--rot": "option inconnue : --rot", "--root": "il manque une valeur à l'option --root"} {
		if _, err := parseArgs(fs, []string{option}); err == nil || !strings.HasPrefix(err.Error(), want+"\n") {
			t.Errorf("%s : %v", option, err)
		}
	}
}

func TestEveryCommandIsDocumented(t *testing.T) {
	if len(commandNames) != len(helps) {
		t.Errorf("%d commandes listées, %d documentées", len(commandNames), len(helps))
	}
	for _, name := range commandNames {
		help := helps[name]
		if help.summary == "" || len(help.usage) == 0 || len(help.examples) == 0 {
			t.Errorf("aide incomplète : %s", name)
		}
	}
	var out bytes.Buffer
	fs := newFlags("build")
	rootFlag(fs)
	printHelp(&out, fs)
	if !strings.Contains(out.String(), "\n  --root <dossier>   dossier du site") {
		t.Errorf("options mal affichées :\n%s", &out)
	}
}
