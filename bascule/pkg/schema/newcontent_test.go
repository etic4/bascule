package schema

import (
	"slices"
	"testing"
)

func names(fields []FieldDef) (list []string) {
	for _, field := range fields {
		list = append(list, field.Name)
	}
	return list
}

func TestNewPageFields(t *testing.T) {
	site := &SiteSchema{Tags: []string{"été"}, Sections: map[string]SectionSchema{"blog": {PageFields: []FieldDef{
		{Name: "title"}, {Name: "weight"}, {Name: "secret", Hidden: true}, {Name: "date", Type: "date", Label: "Le", Hidden: false},
		{Name: "draft", Type: "boolean", Hidden: true}, {Name: "niveau", Type: "select"},
	}}}}
	if got := site.NewPageFields("blog/sous"); !slices.Equal(names(got), []string{"date", "niveau", "tags"}) || got[0].Label != "Le" {
		t.Errorf("%+v", got)
	}
	// A section created since the last publication has no schema.
	got := site.NewPageFields("neuve")
	if !slices.Equal(names(got), []string{"date", "tags", "draft"}) || len(got[1].Options) != 1 {
		t.Errorf("%+v", got)
	}
	site.NewPageFields("neuve")
	if len(knownPageFields[1].Options) != 0 {
		t.Error("les tags du site sont restés dans les champs connus")
	}
	if got := (*SiteSchema)(nil).NewPageFields("blog"); len(got) != 3 {
		t.Errorf("%+v", got)
	}
}

func TestSectionFields(t *testing.T) {
	site := &SiteSchema{Sections: map[string]SectionSchema{"a": {SectionFields: []FieldDef{{Name: "title"}, {Name: "sort_by", Type: "text"}, {Name: "resume"}}}}}
	got := site.SectionFields("a/sous")
	if !slices.Equal(names(got), []string{"title", "sort_by", "resume", "paginate_by"}) || got[1].Type != "select" {
		t.Errorf("%+v", got)
	}
	if site.Sections["a"].SectionFields[1].Type != "text" {
		t.Error("le schéma du site a été modifié")
	}
	if got := (*SiteSchema)(nil).SectionFields("neuve"); !slices.Equal(names(got), []string{"sort_by", "paginate_by"}) {
		t.Errorf("%+v", got)
	}
}

func TestNewSectionFields(t *testing.T) {
	site := &SiteSchema{Sections: map[string]SectionSchema{
		"a": {SectionFields: []FieldDef{{Name: "title"}, {Name: "sort_by", Type: "text"}, {Name: "resume", Type: "text"}}},
		"b": {SectionFields: []FieldDef{{Name: "resume", Type: "text"}, {Name: "couleur", Type: "text"}}},
	}}
	got := site.NewSectionFields()
	if !slices.Equal(names(got), []string{"sort_by", "paginate_by", "resume", "couleur"}) || got[0].Type != "select" {
		t.Errorf("%+v", got)
	}
	if got := (*SiteSchema)(nil).NewSectionFields(); len(got) != 2 {
		t.Errorf("%+v", got)
	}
}
