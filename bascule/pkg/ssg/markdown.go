package ssg

import (
	"bytes"
	"fmt"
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
	return raw, body, nil
}

// SerializeFrontMatter produces a markdown file with TOML front matter.
func SerializeFrontMatter(fm map[string]any, body string) (string, error) {
	var buf bytes.Buffer
	enc := toml.NewEncoder(&buf)
	if err := enc.Encode(fm); err != nil {
		return "", fmt.Errorf("erreur sérialisation TOML : %w", err)
	}
	result := fmt.Sprintf("+++\n%s+++\n", buf.String())
	if body != "" {
		result += "\n" + body + "\n"
	}
	return result, nil
}
