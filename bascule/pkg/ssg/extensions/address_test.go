package extensions

import (
	"bytes"
	"testing"

	"github.com/yuin/goldmark"
)

func TestAddresses(t *testing.T) {
	md := goldmark.New(goldmark.WithExtensions(NewImageAttrsExtension(), NewExternalLinkExtension()))
	const blank = ` target="_blank" rel="noopener"`

	for _, tt := range []struct{ name, input, want string }{
		// Dangerous
		{"javascript", `[a](javascript:alert)`, `<a href="">a</a>`},
		{"upper case", `[a](JavaScript:alert)`, `<a href="">a</a>`},
		{"named entity", `[a](javascript&colon;alert)`, `<a href="">a</a>`},
		{"numeric entity", `[a](javascript&#58;alert)`, `<a href="">a</a>`},
		{"hexadecimal entity", `[a](&#x6A;avascript:alert)`, `<a href="">a</a>`},
		{"escaped colon", `[a](javascript\:alert)`, `<a href="">a</a>`},
		{"tab ignored by browsers", `[a](java&Tab;script:alert)`, `<a href="java%09script:alert">a</a>`},
		{"reference", "[a]\n\n[a]: javascript&colon;alert", `<a href="">a</a>`},
		{"vbscript", `[a](vbscript:x)`, `<a href="">a</a>`},
		{"file", `[a](file:///etc/passwd)`, `<a href="">a</a>`},
		{"data", `[a](data:text/html,x)`, `<a href="">a</a>`},
		{"autolink", `<javascript:alert>`, `<a href="">javascript:alert</a>`},
		{"image", `![a](javascript:alert)`, `<img src="" alt="a" />`},
		{"image, entity", `![a](data&colon;text/html,x)`, `<img src="" alt="a" />`},

		// Kept
		{"embedded image", `![a](data:image/png;base64,AA==)`, `<img src="data:image/png;base64,AA==" alt="a" />`},
		{"mail", `[a](mailto:a@b.fr)`, `<a href="mailto:a@b.fr">a</a>`},
		{"phone", `[a](tel:+33123456789)`, `<a href="tel:+33123456789">a</a>`},
		{"title of the page", `[a](#titre)`, `<a href="#titre">a</a>`},
		{"word in the path", `[a](/javascript:x)`, `<a href="/javascript:x">a</a>`},

		// Encoded once
		{"ampersand", `[a](https://e.fr?b=1&c=2)`, `<a href="https://e.fr?b=1&amp;c=2"` + blank + `>a</a>`},
		{"ampersand entity", `[a](https://e.fr?b=1&amp;c=2)`, `<a href="https://e.fr?b=1&amp;c=2"` + blank + `>a</a>`},
		{"escape", `[a](/b\_c)`, `<a href="/b_c">a</a>`},
		{"quote", `[a](/b"c)`, `<a href="/b%22c">a</a>`},
		{"accent and space", `![a](</medias/été 1.jpg>)`, `<img src="/medias/%C3%A9t%C3%A9%201.jpg" alt="a" />`},
		{"already encoded", `![a](/medias/%C3%A9t%C3%A9.jpg)`, `<img src="/medias/%C3%A9t%C3%A9.jpg" alt="a" />`},
		{"external, entity", `[a](https&colon;//e.fr)`, `<a href="https://e.fr"` + blank + `>a</a>`},
		{"link title", `[a](/b "c &amp; \"d\" <e>")`, `<a href="/b" title="c &amp; &quot;d&quot; &lt;e&gt;">a</a>`},
		{"image title and text", `![c &amp; \*d\*](/b "c &amp; d")`, `<img src="/b" alt="c &amp; *d*" title="c &amp; d" />`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := md.Convert([]byte(tt.input), &buf); err != nil {
				t.Fatal(err)
			}
			if want := "<p>" + tt.want + "</p>\n"; buf.String() != want {
				t.Errorf("%s\n got %q\nwant %q", tt.input, buf.String(), want)
			}
		})
	}
}
