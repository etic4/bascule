package extensions

import "strings"

// parseContainerHeader parses a `name key=value key2="value 2" key3=rgb(r, g, b)` line.
// It respects parenthesis depth and double-quoted strings, so values containing
// spaces (like `rgb(226, 232, 240)`) are kept as a single token.
//
// Pendant of parseContainerHeader() in margadmin/src/lib/editor/attrTokenizer.js.
func parseContainerHeader(rest string) (name string, attrs map[string]string) {
	attrs = make(map[string]string)
	i, n := 0, len(rest)

	skipSpaces := func() {
		for i < n && (rest[i] == ' ' || rest[i] == '\t') {
			i++
		}
	}

	skipSpaces()
	start := i
	for i < n && rest[i] != ' ' && rest[i] != '\t' {
		i++
	}
	name = rest[start:i]

	for i < n {
		skipSpaces()
		if i >= n {
			break
		}

		keyStart := i
		for i < n && rest[i] != '=' && rest[i] != ' ' && rest[i] != '\t' {
			i++
		}
		if i >= n || rest[i] != '=' {
			continue
		}
		key := rest[keyStart:i]
		i++ // skip '='

		valStart := i
		paren := 0
		inQuote := false
		for i < n {
			c := rest[i]
			if c == '"' {
				inQuote = !inQuote
				i++
				continue
			}
			if inQuote {
				i++
				continue
			}
			if c == '(' {
				paren++
				i++
				continue
			}
			if c == ')' {
				if paren > 0 {
					paren--
				}
				i++
				continue
			}
			if (c == ' ' || c == '\t') && paren == 0 {
				break
			}
			i++
		}
		val := rest[valStart:i]
		if len(val) >= 2 && val[0] == '"' && val[len(val)-1] == '"' {
			val = val[1 : len(val)-1]
		}
		if key != "" {
			attrs[key] = val
		}
	}
	return
}

// splitRespectingParens splits s on sep while ignoring separators nested inside
// parentheses. Used to split a gradient `dir,color1,color2` where colors may be
// `rgb(r, g, b)` with internal commas.
//
// Pendant of splitGradientParts() in margadmin/src/lib/editor/attrTokenizer.js.
func splitRespectingParens(s string, sep byte) []string {
	var result []string
	var current strings.Builder
	paren := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '(' {
			paren++
			current.WriteByte(c)
			continue
		}
		if c == ')' {
			if paren > 0 {
				paren--
			}
			current.WriteByte(c)
			continue
		}
		if c == sep && paren == 0 {
			result = append(result, current.String())
			current.Reset()
			continue
		}
		current.WriteByte(c)
	}
	result = append(result, current.String())
	return result
}
