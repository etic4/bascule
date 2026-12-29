package extensions

import (
	"fmt"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
)

// FrenchIDs implements parser.IDs with a French-friendly slugifier.
// Create a new instance per page — do not share across pages,
// otherwise duplicate counters accumulate incorrectly.
type FrenchIDs struct {
	values map[string]bool
}

// NewFrenchIDs returns a new IDs instance for heading ID generation.
func NewFrenchIDs() parser.IDs {
	return &FrenchIDs{values: map[string]bool{}}
}

// Generate produces an ID for a heading based on its text content.
// Duplicate headings get suffixed with -1, -2, etc.
func (ids *FrenchIDs) Generate(value []byte, kind ast.NodeKind) []byte {
	slug := Slugify(string(value))
	if slug == "" {
		slug = "heading"
	}

	if !ids.values[slug] {
		ids.values[slug] = true
		return []byte(slug)
	}

	for i := 1; ; i++ {
		candidate := fmt.Sprintf("%s-%d", slug, i)
		if !ids.values[candidate] {
			ids.values[candidate] = true
			return []byte(candidate)
		}
	}
}

// Put registers an existing ID so it won't be reused.
func (ids *FrenchIDs) Put(value []byte) {
	ids.values[string(value)] = true
}
