package schema

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/BurntSushi/toml"
)

func TestInferDates(t *testing.T) {
	for _, test := range []struct {
		name  string
		value any
		want  string
	}{
		{"date", "2026-01-31", "date"},
		{"date", "", "date"},
		{"date_pub", "2026-01-31T10:00:00", "date"},
		{"date", time.Now(), "date"}, // date = 2026-01-31, sans guillemets
		{"parution", time.Now(), "date"},
		{"candidate", "Jeanne", "text"},
		{"update", "chaque mois", "text"},
		{"auteur", "2026-01-31", "text"},
	} {
		if got := inferFieldType(test.name, test.value); got != test.want {
			t.Errorf("%s = %v : %s, attendu %s", test.name, test.value, got, test.want)
		}
	}
}

func TestSchemaOfUnusualSites(t *testing.T) {
	root := t.TempDir()
	for name, text := range map[string]string{
		"content/à propos/_index.md":  "\ufeff+++\r\ntitle = \"C+++\"\r\n+++\r\n",
		"content/à propos/a.md":       "+++\ntitle = \"a +++ b\"\nprix = 3.5\n+++\n",
		"content/à propos/._a.md":     "+++\nparasite = 1\n+++\n",
		"content/.obsidian/_index.md": "+++\ntitle = \"x\"\n+++\n",
	} {
		path := filepath.Join(root, name)
		os.MkdirAll(filepath.Dir(path), 0755)
		os.WriteFile(path, []byte(text), 0644)
	}
	s, err := BuildSiteSchema(root)
	if err != nil {
		t.Fatal(err)
	}
	section, ok := s.Sections["à propos"]
	if !ok || len(s.Sections) != 1 || section.Title != "C+++" {
		t.Errorf("sections = %+v", s.Sections)
	}
	if !hasField(section.PageFields, "prix") || hasField(section.PageFields, "parasite") {
		t.Errorf("champs = %+v", section.PageFields)
	}
	var defaults map[string]any
	if _, err := toml.DecodeFile(filepath.Join(root, "bascule.defaults.toml"), &defaults); err != nil {
		t.Errorf("bascule.defaults.toml est illisible : %v", err)
	}
}

// Un texte saisi à leur place effacerait ces valeurs.
func TestNestedValuesAreHidden(t *testing.T) {
	for _, field := range extractFieldDefs(map[string]any{
		"extra": map[string]any{"a": "b"}, "liste": []any{int64(1)}, "liens": []map[string]any{{"a": "b"}},
		"vide": []any{}, "tags": []any{"a"}, "texte": "x",
	}) {
		if want := slices.Contains([]string{"extra", "liste", "liens"}, field.Name); field.Hidden != want {
			t.Errorf("%s : caché = %v", field.Name, field.Hidden)
		}
	}
}
