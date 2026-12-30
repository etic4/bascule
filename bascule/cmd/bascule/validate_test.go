package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"bascule/pkg/starter"
)

func TestValidate(t *testing.T) {
	site := filepath.Join(t.TempDir(), "site")
	if err := starter.InitProject("minimal", site); err != nil {
		t.Fatal(err)
	}
	check := func(wantCode int, want ...string) {
		t.Helper()
		var out bytes.Buffer
		if code := cmdValidate([]string{"--root", site}, &out); code != wantCode {
			t.Errorf("code %d, attendu %d", code, wantCode)
		}
		for _, text := range want {
			if !strings.Contains(out.String(), text) {
				t.Errorf("%q absent de :\n%s", text, &out)
			}
		}
	}
	check(0, "Aucun problème trouvé.")
	write(t, filepath.Join(site, "content/notes/a.md"), "texte\n")
	check(0, "content/notes/a.md : attention : pas de titre\n    → ajouter", "0 erreur, 1 avertissement\n")
	write(t, filepath.Join(site, "content/notes/a.md"), "+++\ntitle = \"A\"\n+++\n\n[x](@/rien) [y](@/rien2)\n")
	check(1, "content/notes/a.md:5 : erreur : lien cassé : @/rien\n", "2 erreurs, 0 avertissement\n")
}

func TestPrintProblems(t *testing.T) {
	var out bytes.Buffer
	if errors := printProblems(&out, nil); errors != 0 || out.Len() > 0 {
		t.Errorf("rien à afficher : %q", &out)
	}
}
