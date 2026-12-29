package ssg

import (
	"bytes"
	"fmt"
	"math"
	"strings"

	"github.com/BurntSushi/toml"
)

// ParseFrontMatter separates TOML front matter (between +++) from markdown body.
// Returns the front matter as a flat map (no [extra] section) and the body.
func ParseFrontMatter(content string) (map[string]any, string, error) {
	trimmed := strings.TrimLeft(content, " \t\n\r")
	if !strings.HasPrefix(trimmed, "+++") {
		return make(map[string]any), content, nil
	}
	after := trimmed[3:]
	end := strings.Index(after, "+++")
	if end < 0 {
		return nil, "", fmt.Errorf("front matter non terminé (manque le +++ fermant)")
	}
	tomlStr := after[:end]
	body := strings.TrimLeft(after[end+3:], "\n")

	var raw map[string]any
	if _, err := toml.Decode(tomlStr, &raw); err != nil {
		return nil, "", fmt.Errorf("erreur parsing front matter : %w", err)
	}
	// No [extra] flattening — everything is flat in Bascule
	return wholeNumbers(raw).(map[string]any), body, nil
}

// SerializeFrontMatter produces a markdown file with TOML front matter.
func SerializeFrontMatter(fm map[string]any, body string) (string, error) {
	var buf bytes.Buffer
	enc := toml.NewEncoder(&buf)
	if err := enc.Encode(wholeNumbers(fm)); err != nil {
		return "", fmt.Errorf("erreur sérialisation TOML : %w", err)
	}
	result := fmt.Sprintf("+++\n%s+++\n", buf.String())
	if body != "" {
		result += "\n" + body + "\n"
	}
	return result, nil
}

// maxExactInt is the largest integer range a float64 represents exactly.
const maxExactInt = 1 << 53

// wholeNumbers returns a copy of a front matter value where floats without a
// decimal part are int64. JSON has a single number type, so values coming from
// the admin arrive as floats; written as is, "weight = 5" would become
// "weight = 5.0" and no longer be recognized. Also repairs files already saved
// that way.
func wholeNumbers(value any) any {
	switch v := value.(type) {
	case float64:
		if v == math.Trunc(v) && math.Abs(v) <= maxExactInt {
			return int64(v)
		}
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, item := range v {
			out[key] = wholeNumbers(item)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = wholeNumbers(item)
		}
		return out
	case []map[string]any:
		out := make([]map[string]any, len(v))
		for i, item := range v {
			out[i] = wholeNumbers(item).(map[string]any)
		}
		return out
	}
	return value
}
