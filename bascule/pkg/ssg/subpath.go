package ssg

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

// A site can be published in a directory of a domain, such as
// https://example.org/project/. Its content and its templates still write their
// links from the root of the site ("/blog/"), which is also what the admin
// serves: the build adds the directory to the files it writes.

// Subpath returns the directory of the domain where the site is published,
// "/project", or "" if it is the root.
func (c *SiteConfig) Subpath() string {
	u, err := url.Parse(c.BaseURL)
	if err != nil {
		return ""
	}
	return strings.TrimRight(u.EscapedPath(), "/")
}

var (
	// An attribute and its value, which can be written without quotes.
	attribute = regexp.MustCompile(`(\s)([^\s=>"'/]+)(\s*=\s*)("[^"]*"|'[^']*'|[^\s"'>]+)`)
	cssURL    = regexp.MustCompile(`(?i)(url\(\s*(?:["']|&quot;|&#34;|&#39;)?|@import\s+["'])(/[^/])`)
)

// addSubpath adds subpath to the links of an HTML page that start from the root
// of the site. The rest of the page does not change by a single byte.
func addSubpath(page, subpath string) string {
	if subpath == "" {
		return page
	}
	var out bytes.Buffer
	tokens := html.NewTokenizer(strings.NewReader(page))
	inStyle := false
	for {
		kind := tokens.Next()
		raw := string(tokens.Raw())
		switch kind {
		case html.StartTagToken, html.SelfClosingTagToken:
			name, _ := tokens.TagName()
			inStyle = string(name) == "style"
			raw = attribute.ReplaceAllStringFunc(raw, func(text string) string {
				m := attribute.FindStringSubmatch(text)
				quote, value := unquote(m[4])
				switch strings.ToLower(m[2]) {
				case "href", "src", "poster", "action", "formaction", "xlink:href", "data-href", "data-src":
					value = addToURL(value, subpath)
				case "srcset", "imagesrcset", "data-srcset":
					value = addToSrcset(value, subpath)
				case "data":
					if string(name) == "object" {
						value = addToURL(value, subpath)
					}
				case "style":
					value = addSubpathCSS(value, subpath)
				}
				return m[1] + m[2] + m[3] + quote + value + quote
			})
		case html.TextToken:
			if inStyle {
				raw = addSubpathCSS(raw, subpath)
			}
		case html.EndTagToken:
			inStyle = false
		}
		out.WriteString(raw)
		if kind == html.ErrorToken {
			if tokens.Err() != io.EOF {
				return page
			}
			return out.String()
		}
	}
}

func unquote(value string) (quote, content string) {
	if value[0] == '"' || value[0] == '\'' {
		return value[:1], value[1 : len(value)-1]
	}
	return "", value
}

// addToURL leaves the addresses of other sites, "//example.org/" included.
func addToURL(address, subpath string) string {
	trimmed := strings.TrimLeft(address, " \t\r\n")
	if !strings.HasPrefix(trimmed, "/") || strings.HasPrefix(trimmed, "//") {
		return address
	}
	return subpath + trimmed
}

// addToSrcset handles a list such as "/medias/a-320w.jpg 320w, /medias/a.jpg 640w".
func addToSrcset(list, subpath string) string {
	candidates := strings.Split(list, ",")
	for i, candidate := range candidates {
		trimmed := strings.TrimLeft(candidate, " \t\r\n")
		space := candidate[:len(candidate)-len(trimmed)]
		// A comma can be part of an address: "/a,/b.jpg" is a single one.
		if i > 0 && space == "" && !strings.ContainsAny(strings.TrimSpace(candidates[i-1]), " \t\r\n") {
			continue
		}
		candidates[i] = space + addToURL(trimmed, subpath)
	}
	return strings.Join(candidates, ",")
}

func addSubpathCSS(css, subpath string) string {
	if subpath == "" {
		return css
	}
	return cssURL.ReplaceAllString(css, "${1}"+strings.ReplaceAll(subpath, "$", "$$")+"${2}")
}

// addSubpathToStylesheets rewrites the CSS files copied to a directory.
func addSubpathToStylesheets(dir, subpath string) error {
	if subpath == "" {
		return nil
	}
	return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) {
			return nil // the site has no such directory
		}
		if err != nil || d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".css") {
			return err
		}
		css, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(path, []byte(addSubpathCSS(string(css), subpath)), 0644)
	})
}
