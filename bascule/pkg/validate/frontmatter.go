package validate

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/BurntSushi/toml"

	"bascule/pkg/schema"
	"bascule/pkg/ssg"
)

// contentFile is a page, or the _index.md of a section or of the home page.
type contentFile struct {
	path   string // in content/
	source string
	fields map[string]any // front matter
	body   int            // where the text starts in source
}

func (f *contentFile) isIndex() bool { return path.Base(f.path) == "_index.md" }

// key is how the links and content_source name this content: "blog/article", or
// "blog" for a section. It is empty for the home page.
func (f *contentFile) key() string {
	if f.isIndex() {
		return strings.TrimPrefix(path.Dir(f.path), ".")
	}
	return strings.TrimSuffix(f.path, ".md")
}

func (f *contentFile) isDraft() bool { return !f.isIndex() && f.fields["draft"] == true }

// problem returns a problem at an offset of the source.
func (f *contentFile) problem(offset int, message, fix string) Problem {
	return Problem{File: "content/" + f.path, Line: 1 + strings.Count(f.source[:offset], "\n"), Message: message, Fix: fix}
}

// fieldProblem returns a problem about a field of the front matter.
func (f *contentFile) fieldProblem(name, message, fix string) Problem {
	return Problem{File: "content/" + f.path, Line: tomlLine(f.source[:f.body], name, 0), Message: message, Fix: fix}
}

func (c *checker) readContent(rel string) {
	file := &contentFile{path: rel}
	c.content[file.key()] = false // a link to an unreadable page is not another mistake
	data, err := os.ReadFile(filepath.Join(c.root, "content", filepath.FromSlash(rel)))
	if err != nil {
		c.add(Problem{File: "content/" + rel, Message: "fichier illisible : " + err.Error(), Fix: "vérifier ses droits d'accès"})
		return
	}
	file.source = string(data)
	if !utf8.Valid(data) {
		c.add(Problem{File: "content/" + rel, Message: "ce fichier n'est pas en UTF-8", Fix: "l'enregistrer en UTF-8 depuis un éditeur de texte"})
	}
	fields, body, err := ssg.ParseFrontMatter(file.source)
	if err != nil {
		start := strings.Index(file.source, "+++")
		p := file.problem(start, "page ignorée : le front matter n'est pas fermé", "ajouter une ligne +++ après le dernier champ")
		if errors.As(err, new(toml.ParseError)) {
			p = tomlProblem(p.File, p.Line, err)
			p.Message = "page ignorée : " + p.Message
		}
		c.add(p)
		return
	}
	file.fields, file.body = fields, len(file.source)-len(body)
	c.content[file.key()] = file.isDraft()
	c.files = append(c.files, file)
	if first, _, _ := strings.Cut(strings.TrimSpace(file.source), "\n"); strings.TrimSpace(first) == "---" {
		c.add(file.problem(0, "front matter en YAML : il sera affiché comme du texte",
			`l'écrire en TOML, entre deux lignes +++ : title = "Titre"`))
	}
}

func (c *checker) checkFrontMatter(f *contentFile) {
	add := func(p Problem) { c.add(p) }
	warn := func(p Problem) { p.Warning = true; c.add(p) }

	switch title, ok := f.fields["title"].(string); {
	case f.fields["title"] != nil && !ok:
		add(f.fieldProblem("title", "title n'est pas un texte : il est ignoré", `le mettre entre guillemets : title = "Titre"`))
	case title == "" && f.key() != "": // the home page may do without
		warn(f.fieldProblem("title", "pas de titre", `ajouter title = "Titre" dans le front matter`))
	}

	// wrongType reports a field that the build would ignore.
	wrongType := func(name string, valid bool, expected, example string) {
		if f.fields[name] != nil && !valid {
			add(f.fieldProblem(name, fmt.Sprintf("%s n'est pas %s : il est ignoré", name, expected), "écrire "+example))
		}
	}
	_, isInt := f.fields["weight"].(int64)
	wrongType("weight", isInt, "un nombre entier", "weight = 10, sans guillemets")
	_, isBool := f.fields["draft"].(bool)
	wrongType("draft", isBool, "un booléen", "draft = true ou draft = false, sans guillemets")
	wrongType("date", !ssg.PageDate(f.fields).IsZero(), "une date", `date = "2026-01-31"`)
	wrongType("tags", isTags(f.fields["tags"]), "une liste de textes", `tags = ["un", "deux"]`)
	_, isText := f.fields["content_source"].(string)
	wrongType("content_source", isText, "un texte", `content_source = "section/page"`)

	if f.isIndex() {
		if f.fields["draft"] == true {
			warn(f.fieldProblem("draft", "draft est sans effet sur une section : elle est publiée",
				"mettre draft = true dans chacune de ses pages, ou sortir le dossier de content/"))
		}
		count, isInt := f.fields["paginate_by"].(int64)
		wrongType("paginate_by", isInt && count > 0, "un nombre positif", "paginate_by = 10")
		if order := f.fields["sort_by"]; order != nil && order != "date" && order != "weight" {
			warn(f.fieldProblem("sort_by", fmt.Sprintf("sort_by = %q n'existe pas : les pages suivent leur champ weight", fmt.Sprint(order)),
				`écrire sort_by = "date", ou supprimer cette ligne`))
		}
		return
	}
	if f.fields["date"] == nil && c.sortsByDate(path.Dir(f.path)) {
		warn(f.fieldProblem("date", "pas de date, dans une section triée par date : la page sera la dernière", `ajouter date = "2026-01-31"`))
	}
	c.checkSchemaFields(f)
}

func (c *checker) sortsByDate(section string) bool {
	return slices.ContainsFunc(c.files, func(f *contentFile) bool {
		return f.path == section+"/_index.md" && ssg.SortsByDate(f.fields)
	})
}

func isTags(value any) bool {
	list, ok := value.([]any)
	return ok && !slices.ContainsFunc(list, func(item any) bool { _, isText := item.(string); return !isText })
}

// --- content_source ---

func (c *checker) checkContentSources() {
	next := map[string]string{}
	for _, f := range c.files {
		if source, ok := f.fields["content_source"].(string); ok {
			next[sourceName(f.key())] = source
		}
	}
	for _, f := range c.files {
		source, ok := f.fields["content_source"].(string)
		if !ok {
			continue
		}
		key := strings.TrimPrefix(source, "_index")
		if draft, found := c.content[key]; !found || source == "" {
			fix := "indiquer une section ou une page par son chemin dans content/, sans .md"
			if near := c.closestPath(source); near != "" {
				fix = fmt.Sprintf("écrire content_source = %q", near)
			}
			c.add(f.fieldProblem("content_source", fmt.Sprintf("content_source : %q est introuvable", source), fix))
			continue
		} else if draft {
			c.add(f.fieldProblem("content_source", fmt.Sprintf("content_source : %q est un brouillon, son texte n'est pas repris", source),
				fmt.Sprintf("retirer draft = true de content/%s.md", source)))
			continue
		}
		self := sourceName(f.key())
		visited := map[string]bool{}
		for current := self; current != "" && !visited[current]; current = next[current] {
			visited[current] = true
			if next[current] == self {
				c.add(f.fieldProblem("content_source", "content_source : le contenu renvoie à lui-même",
					"retirer content_source de la page qui contient le texte"))
				break
			}
		}
	}
}

func sourceName(key string) string {
	if key == "" {
		return "_index"
	}
	return key
}

// --- _schema.toml ---

var fieldTypes = []string{"text", "number", "date", "boolean", "image", "select", "tags"}
var fieldKeys = []string{"type", "label", "required", "default", "placeholder", "help", "hidden", "options"}

func (c *checker) readSchema(section string) {
	file := path.Join("content", section, "_schema.toml")
	if section == "" || strings.Contains(section, "/") {
		root, _, _ := strings.Cut(section, "/")
		fix := "le déplacer dans le dossier d'une section"
		if root != "" {
			fix = fmt.Sprintf("décrire ces champs dans content/%s/_schema.toml, qui vaut aussi pour les sous-sections", root)
		}
		c.add(Problem{File: file, Warning: true, Message: "fichier ignoré : seules les sections à la racine de content/ ont un schéma", Fix: fix})
		return
	}
	dir := filepath.Join(c.root, "content", section)
	override, err := schema.ReadSchemaOverride(dir)
	if err != nil {
		c.add(tomlProblem(file, 1, err))
		return
	}
	c.schemas[section] = override
	data, _ := os.ReadFile(filepath.Join(dir, "_schema.toml"))
	line := func(key string) int { return tomlLine(string(data), key, 0) }

	for _, key := range override.Unknown {
		fix := "supprimer cette ligne : elle n'a aucun effet"
		if near := closest(key[strings.LastIndex(key, ".")+1:], fieldKeys); near != "" {
			fix = fmt.Sprintf("écrire « %s »", near)
		} else if !strings.Contains(key, ".") {
			fix = fmt.Sprintf("décrire un champ sous [fields.%s]", key)
		}
		c.add(Problem{File: file, Line: line(key), Warning: true, Message: "propriété inconnue : " + key, Fix: fix})
	}
	for name, field := range override.Fields {
		key := "fields." + name
		if field.Type == nil {
			continue
		}
		if !slices.Contains(fieldTypes, *field.Type) {
			fix := "choisir parmi " + strings.Join(fieldTypes, ", ")
			if near := closest(*field.Type, fieldTypes); near != "" {
				fix = fmt.Sprintf("écrire type = %q", near)
			}
			c.add(Problem{File: file, Line: line(key + ".type"), Message: fmt.Sprintf("type inconnu : %q", *field.Type), Fix: fix})
		}
		if *field.Type == "select" && len(field.Options) == 0 && name != "content_source" {
			c.add(Problem{File: file, Line: line(key), Message: fmt.Sprintf("le champ « %s » n'a aucun choix", name),
				Fix: `ajouter options = [{ value = "un", label = "Un" }]`})
		}
		if message, fix := c.checkValue(name, *field.Type, field.Options, field.Default); message != "" {
			c.add(Problem{File: file, Line: line(key + ".default"), Message: "valeur par défaut : " + message, Fix: fix})
		}
	}
}

// checkSchemaFields applies the _schema.toml of the section to a page, as the
// editor does when it saves.
func (c *checker) checkSchemaFields(f *contentFile) {
	section, _, _ := strings.Cut(f.path, "/")
	override := c.schemas[section]
	if override == nil {
		return
	}
	for name, field := range override.Fields {
		value := f.fields[name]
		fieldType := ""
		if field.Type != nil {
			fieldType = *field.Type
		}
		hidden := field.Hidden != nil && *field.Hidden
		if isEmpty(value) {
			if field.Required != nil && *field.Required && !hidden && fieldType != "boolean" && name != "title" {
				p := f.fieldProblem(name, fmt.Sprintf("le champ « %s » est obligatoire dans cette section", name),
					fmt.Sprintf("ajouter %s = … dans le front matter", name))
				p.Warning = f.isDraft()
				c.add(p)
			}
			continue
		}
		if message, fix := c.checkValue(name, fieldType, field.Options, value); message != "" {
			// The dates and the tags are already checked under their usual names.
			if name != "date" && name != "tags" && name != "content_source" {
				c.add(f.fieldProblem(name, message, fix))
			}
		}
	}
}

func isEmpty(value any) bool {
	if list, ok := value.([]any); ok {
		return len(list) == 0
	}
	return value == nil || value == ""
}

// checkValue tells why a value does not suit a field, and how to correct it.
func (c *checker) checkValue(name, fieldType string, options []schema.SelectOption, value any) (message, fix string) {
	if isEmpty(value) {
		return "", ""
	}
	wrong := func(expected, example string) (string, string) {
		return fmt.Sprintf("« %s » n'est pas %s", name, expected), "écrire " + example
	}
	text, isText := value.(string)
	switch fieldType {
	case "number":
		switch value.(type) {
		case int64, float64:
		default:
			return wrong("un nombre", name+" = 10, sans guillemets")
		}
	case "boolean":
		if _, ok := value.(bool); !ok {
			return wrong("un booléen", name+" = true ou "+name+" = false, sans guillemets")
		}
	case "date":
		if _, ok := value.(time.Time); !ok && ssg.PageDate(map[string]any{"date": value}).IsZero() {
			return wrong("une date", name+` = "2026-01-31"`)
		}
	case "tags":
		if !isTags(value) {
			return wrong("une liste de textes", name+` = ["un", "deux"]`)
		}
	case "select":
		if len(options) == 0 || name == "content_source" {
			break
		}
		var values []string
		for _, option := range options {
			values = append(values, option.Value)
		}
		if !slices.Contains(values, text) {
			fix := "choisir parmi " + strings.Join(values, ", ")
			if near := closest(text, values); near != "" {
				fix = fmt.Sprintf("écrire %s = %q", name, near)
			}
			return fmt.Sprintf("« %s » : %q n'est pas un des choix", name, fmt.Sprint(value)), fix
		}
	case "image":
		if !isText {
			return wrong("un nom d'image", name+` = "photo.jpg"`)
		}
		if strings.Contains(text, "://") {
			break
		}
		if image := strings.TrimPrefix(text, "/medias/"); strings.HasPrefix(image, "/") {
			if !c.publishes(image) {
				return fmt.Sprintf("« %s » : l'image %s est introuvable", name, text), "la choisir dans medias/"
			}
		} else if !c.publishes("/medias/" + image) {
			fix := "ajouter l'image dans medias/"
			if near := c.closestMedia(image); near != "" {
				fix = fmt.Sprintf("écrire %s = %q", name, near)
			}
			return fmt.Sprintf("« %s » : l'image %s est introuvable dans medias/", name, image), fix
		}
	}
	return "", ""
}
