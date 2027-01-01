package schema

import (
	"maps"
	"slices"
	"strings"
)

// Fields that Bascule reads itself, whether or not the site already uses them.
var (
	knownPageFields = []FieldDef{
		{Name: "date", Type: "date"},
		{Name: "tags", Type: "tags"},
		{Name: "draft", Type: "boolean"},
	}
	knownSectionFields = []FieldDef{
		{Name: "sort_by", Type: "select", Options: []SelectOption{{Value: "date", Label: "date"}, {Value: "weight", Label: "weight"}}},
		{Name: "paginate_by", Type: "number"},
	}
)

// NewPageFields returns the fields that a new page of a section can have, besides
// its title and its place. The site may be nil.
func (s *SiteSchema) NewPageFields(section string) []FieldDef {
	var fields, known []FieldDef
	if s != nil {
		name, _, _ := strings.Cut(section, "/")
		fields = s.Sections[name].PageFields
	}
	for _, field := range knownPageFields {
		if field.Type == "tags" && s != nil {
			for _, tag := range s.Tags {
				field.Options = append(field.Options, SelectOption{Value: tag, Label: tag})
			}
		}
		known = append(known, field)
	}
	return newFields(fields, known)
}

// SectionFields returns the fields of an existing section, with those that Bascule
// reads itself. Their type does not depend on the values found in the site.
func (s *SiteSchema) SectionFields(section string) []FieldDef {
	var fields []FieldDef
	if s != nil {
		name, _, _ := strings.Cut(section, "/")
		fields = slices.Clone(s.Sections[name].SectionFields)
	}
	for _, known := range knownSectionFields {
		i := slices.IndexFunc(fields, func(field FieldDef) bool { return field.Name == known.Name })
		if i < 0 {
			fields = append(fields, known)
		} else {
			fields[i] = known
		}
	}
	return fields
}

// NewSectionFields is NewPageFields for a section. It has no schema of its own yet:
// its fields are those of the other sections.
func (s *SiteSchema) NewSectionFields() []FieldDef {
	fields := slices.Clone(knownSectionFields) // before those deduced from a text
	if s != nil {
		for _, name := range slices.Sorted(maps.Keys(s.Sections)) {
			fields = append(fields, s.Sections[name].SectionFields...)
		}
	}
	return newFields(fields, nil)
}

// newFields keeps the first field of each name. A hidden one stays so.
func newFields(fields, known []FieldDef) []FieldDef {
	var result []FieldDef
	seen := map[string]bool{"title": true, "weight": true}
	for _, field := range slices.Concat(fields, known) {
		if !seen[field.Name] && !field.Hidden {
			result = append(result, field)
		}
		seen[field.Name] = true
	}
	return result
}
