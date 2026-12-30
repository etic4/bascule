package validate

import (
	"fmt"
	"maps"
	"path"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"bascule/pkg/ssg"
)

// configKeys are the settings of site.toml: "title", "build", "build.output_dir".
var configKeys = tomlKeys(reflect.TypeFor[ssg.SiteConfig](), "")

func tomlKeys(t reflect.Type, prefix string) []string {
	if t.Kind() == reflect.Slice {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return nil
	}
	var keys []string
	for i := range t.NumField() {
		key := prefix + t.Field(i).Tag.Get("toml")
		keys = append(keys, key)
		keys = append(keys, tomlKeys(t.Field(i).Type, key+".")...)
	}
	return keys
}

// splitKey separates the table of a TOML key from its name.
func splitKey(key string) (table, name string) {
	if i := strings.LastIndex(key, "."); i >= 0 {
		return key[:i], key[i+1:]
	}
	return "", key
}

// suggestKey tells how to correct an unknown TOML key.
func suggestKey(key string, known []string) string {
	table, name := splitKey(key)
	var here, elsewhere []string
	for _, candidate := range known {
		candidateTable, candidateName := splitKey(candidate)
		if candidateTable == table {
			here = append(here, candidateName)
		}
		if candidateName == name {
			elsewhere = append(elsewhere, candidateTable)
		}
	}
	if found := closest(name, here); found != "" {
		return fmt.Sprintf("écrire « %s »", found)
	}
	if len(elsewhere) == 1 && elsewhere[0] == "" {
		return fmt.Sprintf("placer « %s » en haut du fichier, avant la première [section]", name)
	}
	if len(elsewhere) == 1 {
		return fmt.Sprintf("placer « %s » sous [%s]", name, elsewhere[0])
	}
	return "supprimer cette ligne : elle n'a aucun effet"
}

var (
	tomlTable = regexp.MustCompile(`^\s*\[{1,2}\s*([^\[\]]+?)\s*\]{1,2}`)
	tomlKey   = regexp.MustCompile(`^\s*([\w-]+(?:\s*\.\s*[\w-]+)*)\s*=`)
)

// tomlLine returns the line of a key or of a table, 0 if it is not found. nth
// chooses between those that have the same name, from 0.
func tomlLine(source, key string, nth int) int {
	prefix := ""
	for i, line := range strings.Split(source, "\n") {
		found := ""
		if m := tomlTable.FindStringSubmatch(line); m != nil {
			found, prefix = m[1], m[1]+"."
		} else if m := tomlKey.FindStringSubmatch(line); m != nil {
			found = prefix + m[1]
		}
		if found == key {
			if nth == 0 {
				return i + 1
			}
			nth--
		}
	}
	return 0
}

// closest returns the candidate that looks most like a word, empty if none does.
func closest(word string, candidates []string) string {
	best, limit := "", max(1, len([]rune(word))/3)+1
	for _, candidate := range slices.Sorted(slices.Values(candidates)) {
		if d := distance(strings.ToLower(word), strings.ToLower(candidate)); d < limit {
			best, limit = candidate, d
		}
	}
	return best
}

// closestPath is closest for the content: a page that moved keeps its name.
func (c *checker) closestPath(wanted string) string {
	var published, sameName []string
	for candidate := range maps.Keys(c.content) {
		if candidate == "" || c.content[candidate] {
			continue
		}
		published = append(published, candidate)
		if path.Base(candidate) == path.Base(wanted) {
			sameName = append(sameName, candidate)
		}
	}
	if len(sameName) == 1 {
		return sameName[0]
	}
	return closest(wanted, published)
}

// distance is the number of letters to add, remove or replace to change a into b.
func distance(a, b string) int {
	x, y := []rune(a), []rune(b)
	row := make([]int, len(y)+1)
	for j := range row {
		row[j] = j
	}
	for i := range x {
		previous := row[0]
		row[0] = i + 1
		for j := range y {
			cost := previous
			if x[i] != y[j] {
				cost++
			}
			previous = row[j+1]
			row[j+1] = min(cost, row[j]+1, row[j+1]+1)
		}
	}
	return row[len(y)]
}
