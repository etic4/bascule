package ui

import (
	"maps"
	"slices"
	"testing"
	"time"
)

func TestLanguagesHaveTheSameKeys(t *testing.T) {
	reference, err := loadTexts(embedded, Languages[0].Code)
	if err != nil {
		t.Fatal(err)
	}
	for _, language := range Languages[1:] {
		list, err := loadTexts(embedded, language.Code)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(slices.Sorted(maps.Keys(list)), slices.Sorted(maps.Keys(reference))) {
			t.Errorf("%s et %s n'ont pas les mêmes clés", language.Code, Languages[0].Code)
		}
	}
	if reference["fields.title"] != "Titre" {
		t.Errorf("fields.title = %q", reference["fields.title"])
	}
}

func TestTextParameters(t *testing.T) {
	list := texts{"a": "{x} et {y}, {x}"}
	if got := list.t("a", "x", 1, "y", "deux"); got != "1 et deux, 1" {
		t.Errorf("texte = %q", got)
	}
	if got := list.t("absente"); got != "absente" {
		t.Errorf("clé absente = %q", got)
	}
}

func TestAgo(t *testing.T) {
	fr, err := loadTexts(embedded, "fr")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		elapsed     time.Duration
		long, short string
	}{
		{-time.Hour, fr["time_just_now"], "< 1 min"},
		{9 * time.Second, fr["time_just_now"], "< 1 min"},
		{59 * time.Second, "il y a 59 s", "< 1 min"},
		{61 * time.Second, "il y a 1 min", "1 min"},
		{25 * time.Hour, "il y a 1 j", "1j"},
		{31 * 24 * time.Hour, "il y a 31 j", "29/01/2026"},
	} {
		then := now.Add(-tc.elapsed)
		if long, short := fr.ago(then, now), fr.shortAgo(then, now); long != tc.long || short != tc.short {
			t.Errorf("%v : %q, %q", tc.elapsed, long, short)
		}
	}
}
