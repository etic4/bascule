package ui

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"
	"time"
	_ "time/tzdata" // the server may not have the time zones
)

// Language is a language of the admin; its texts are in i18n/<Code>.json.
type Language struct {
	Code string
	Name string
}

// Languages lists the languages, the default one first.
var Languages = []Language{{"fr", "Français"}, {"en", "English"}}

const languageCookie = "bascule_lang"

// texts holds the texts of a language. The names of the front matter fields,
// grouped under "fields" in the file, have keys such as "fields.title".
type texts map[string]string

func loadTexts(fsys fs.FS, code string) (texts, error) {
	data, err := fs.ReadFile(fsys, "i18n/"+code+".json")
	if err != nil {
		return nil, err
	}
	var file map[string]any
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("i18n/%s.json : %w", code, err)
	}
	list := texts{}
	for key, value := range file {
		switch value := value.(type) {
		case string:
			list[key] = value
		case map[string]any:
			for sub, text := range value {
				list[key+"."+sub] = fmt.Sprint(text)
			}
		}
	}
	return list, nil
}

// t returns the text of a key, its {name} parameters replaced:
//
//	t("snapshot_last", "when", "il y a 5 min")
func (l texts) t(key string, params ...any) string {
	text, ok := l[key]
	if !ok {
		return key
	}
	for i := 0; i+1 < len(params); i += 2 {
		text = strings.ReplaceAll(text, fmt.Sprintf("{%v}", params[i]), fmt.Sprint(params[i+1]))
	}
	return text
}

// fieldName returns the name of a front matter field, as it is if it is unknown.
func (l texts) fieldName(name string) string {
	if text, ok := l["fields."+name]; ok {
		return text
	}
	return name
}

// value writes the value of a front matter field.
func (l texts) value(value any) string {
	switch value := value.(type) {
	case string:
		return value
	case bool:
		if value {
			return l.t("yes")
		}
		return l.t("no")
	case []any:
		items := make([]string, len(value))
		for i, item := range value {
			items[i] = l.value(item)
		}
		return strings.Join(items, ", ")
	default:
		data, err := json.Marshal(value)
		if err != nil {
			return fmt.Sprint(value)
		}
		return strings.Trim(string(data), `"`) // date
	}
}

// ago tells how long ago something happened: "il y a 5 min".
func (l texts) ago(then, now time.Time) string {
	switch d := max(0, now.Sub(then)); {
	case d < 10*time.Second:
		return l.t("time_just_now")
	case d < time.Minute:
		return l.t("time_seconds", "n", int(d.Seconds()))
	case d < time.Hour:
		return l.t("time_minutes", "n", int(d.Minutes()))
	case d < 24*time.Hour:
		return l.t("time_hours", "n", int(d.Hours()))
	default:
		return l.t("time_days", "n", int(d.Hours()/24))
	}
}

// shortAgo is a shorter ago, used in the activity log. Beyond 30 days, it
// returns the date.
func (l texts) shortAgo(then, now time.Time) string {
	switch d := now.Sub(then); {
	case d < time.Minute:
		return "< 1 min"
	case d < time.Hour:
		return fmt.Sprintf("%d min", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	case d < 30*24*time.Hour:
		return l.t("time_short_days", "n", int(d.Hours()/24))
	default:
		return then.Format("02/01/2006")
	}
}
