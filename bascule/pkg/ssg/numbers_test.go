package ssg

import (
	"reflect"
	"strings"
	"testing"
)

func TestFrontMatterWholeNumbers(t *testing.T) {
	// Ce que produit le décodage JSON d'une page envoyée par l'administration.
	fm := map[string]any{
		"weight": float64(5),
		"prix":   12.5,
		"notes":  []any{float64(1), 2.5},
		"extra":  map[string]any{"annee": float64(2026)},
	}
	raw, err := SerializeFrontMatter(fm, "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(raw, "weight = 5\n") || !strings.Contains(raw, "prix = 12.5\n") {
		t.Errorf("front matter inattendu :\n%s", raw)
	}
	if fm["weight"] != float64(5) {
		t.Error("la map de l'appelant ne doit pas être modifiée")
	}

	got, _, err := ParseFrontMatter(raw)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"weight": int64(5),
		"prix":   12.5,
		"notes":  []any{int64(1), 2.5},
		"extra":  map[string]any{"annee": int64(2026)},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("obtenu %#v\nattendu %#v", got, want)
	}
}

func TestParseFrontMatterRepairsSavedFloats(t *testing.T) {
	fm, _, err := ParseFrontMatter("+++\nweight = 5.0\npaginate_by = 10.0\n[[liens]]\nordre = 2.0\n+++\n")
	if err != nil {
		t.Fatal(err)
	}
	if fm["weight"] != int64(5) || getPaginateBy(fm) != 10 {
		t.Errorf("valeurs entières non reconnues : %#v", fm)
	}
	if links := fm["liens"].([]map[string]any); links[0]["ordre"] != int64(2) {
		t.Errorf("tableau de tables non réparé : %#v", links)
	}
}
