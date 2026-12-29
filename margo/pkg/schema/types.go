package schema

// FieldDef describes a front matter field for the dynamic form.
type FieldDef struct {
	Name        string         `json:"name" toml:"name"`
	Type        string         `json:"type" toml:"type"`                                 // text, number, date, boolean, image, select, etc.
	Label       string         `json:"label,omitempty" toml:"label,omitempty"`
	Required    bool           `json:"required,omitempty" toml:"required,omitempty"`
	Default     any            `json:"default,omitempty" toml:"default,omitempty"`
	Placeholder string         `json:"placeholder,omitempty" toml:"placeholder,omitempty"`
	Help        string         `json:"help,omitempty" toml:"help,omitempty"`
	Hidden      bool           `json:"hidden,omitempty" toml:"hidden,omitempty"`
	Options     []SelectOption `json:"options,omitempty" toml:"options,omitempty"`
}

// SelectOption is a value/label pair for select fields.
type SelectOption struct {
	Value string `json:"value" toml:"value"`
	Label string `json:"label" toml:"label"`
}

// SectionSchema contains the detected/configured fields for a section.
type SectionSchema struct {
	SectionFields []FieldDef        `json:"section_fields,omitempty"`
	PageFields    []FieldDef        `json:"page_fields,omitempty"`
	Title         string            `json:"-"` // section title (internal, for building content_source options)
	PageTitles    map[string]string `json:"-"` // pageName → title (internal)
}

// SiteSchema contains schemas for all sections.
type SiteSchema struct {
	Title    string                   `json:"title"`
	Sections map[string]SectionSchema `json:"sections"`
	Tags     []string                 `json:"tags,omitempty"`
}

// BasePageFields returns the fields that are always present for pages.
func BasePageFields() []FieldDef {
	return []FieldDef{
		{Name: "title", Type: "text", Label: "Titre", Required: true},
		{Name: "weight", Type: "number", Label: "Ordre", Hidden: true},
		{Name: "draft", Type: "boolean", Label: "Brouillon", Default: false},
	}
}

// BaseSectionFields returns the fields that are always present for sections.
func BaseSectionFields() []FieldDef {
	return []FieldDef{
		{Name: "title", Type: "text", Label: "Titre", Required: true},
		{Name: "weight", Type: "number", Label: "Ordre", Hidden: true},
	}
}
