package ssg

import (
	"bytes"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
)

// ParseFrontMatter separates TOML front matter (between +++) from markdown body.
// Returns the front matter as a flat map (no [extra] section) and the body.
func ParseFrontMatter(content string) (map[string]any, string, error) {
	content = strings.TrimPrefix(content, "\ufeff") // written by some Windows editors
	trimmed := strings.TrimLeft(content, " \t\n\r")
	if !strings.HasPrefix(trimmed, "+++") {
		return make(map[string]any), content, nil
	}
	after := trimmed[3:]
	end := closingDelimiter(after)
	if end < 0 {
		return nil, "", fmt.Errorf("front matter non terminé (manque le +++ fermant)")
	}
	tomlStr := after[:end]
	body := strings.TrimLeft(after[end+3:], " \t")
	if trimmed := strings.TrimLeft(body, "\r\n"); trimmed != body {
		body = trimmed
	} else {
		body = after[end+3:]
	}

	var raw map[string]any
	if _, err := toml.Decode(tomlStr, &raw); err != nil {
		return nil, "", fmt.Errorf("erreur parsing front matter : %w", err)
	}
	// No [extra] flattening — everything is flat in Bascule
	return wholeNumbers(raw), body, nil
}

// closingDelimiter returns the position of the +++ that ends a front matter: the
// first one that starts a line, since a field can contain one. Without any, it is
// the first one: the whole front matter may be on a line.
func closingDelimiter(text string) int {
	for start := 0; ; {
		line := strings.IndexByte(text[start:], '\n')
		if line < 0 {
			return strings.Index(text, "+++")
		}
		start += line + 1
		rest := strings.TrimLeft(text[start:], " \t")
		if strings.HasPrefix(rest, "+++") {
			return len(text) - len(rest)
		}
	}
}

// SerializeFrontMatter produces a markdown file with TOML front matter.
func SerializeFrontMatter(fm map[string]any, body string) (string, error) {
	var buf bytes.Buffer
	enc := toml.NewEncoder(&buf)
	if err := enc.Encode(localDates(wholeNumbers(fm))); err != nil {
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

// wholeNumbers returns a copy of a front matter where floats without a decimal
// part are int64. JSON has a single number type, so values coming from the admin
// arrive as floats; written as is, "weight = 5" would become "weight = 5.0" and
// no longer be recognized. Also repairs files already saved that way.
func wholeNumbers(fm map[string]any) map[string]any {
	return convertValues(fm, func(value any) any {
		if v, ok := value.(float64); ok && v == math.Trunc(v) && math.Abs(v) <= maxExactInt {
			return int64(v)
		}
		return value
	}).(map[string]any)
}

// localDates returns a copy of a front matter where the dates without a time
// zone are ready to be written. The toml package reads them in the time zone of
// the computer but writes them in UTC: east of Greenwich, 2026-04-02 would
// become 2026-04-01.
func localDates(fm map[string]any) map[string]any {
	return convertValues(fm, func(value any) any {
		if v, ok := value.(time.Time); ok && strings.HasSuffix(v.Location().String(), "-local") {
			_, offset := v.Zone()
			return v.Add(time.Duration(offset) * time.Second)
		}
		return value
	}).(map[string]any)
}

// convertValues returns a copy of a front matter value, with convert applied to
// everything that is not a list or a table.
func convertValues(value any, convert func(any) any) any {
	switch v := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, item := range v {
			out[key] = convertValues(item, convert)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = convertValues(item, convert)
		}
		return out
	case []map[string]any:
		out := make([]map[string]any, len(v))
		for i, item := range v {
			out[i] = convertValues(item, convert).(map[string]any)
		}
		return out
	}
	return convert(value)
}
