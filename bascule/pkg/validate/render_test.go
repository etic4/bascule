package validate

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the expected results of testdata/")

// TestProblems compares the problems found in the texts of
// pkg/ssg/testdata/render, and their lines, with testdata/problems.txt. The
// texts without a problem are not in it. See TestRender in pkg/ssg.
func TestProblems(t *testing.T) {
	files, _ := filepath.Glob("../ssg/testdata/render/*.txt")
	if len(files) == 0 {
		t.Fatal("no file in pkg/ssg/testdata/render")
	}
	const frontMatter = "+++\ntitle = \"Un\"\n+++\n"
	var result strings.Builder
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range strings.Split("\n"+strings.TrimSuffix(string(data), "\n"), "\n@@@ ")[1:] {
			name, source, _ := strings.Cut(c, "\n")
			if name == "html" || strings.HasPrefix(name, "html, ") {
				continue
			}
			problems := Site(newSite(t, map[string]string{"content/blog/un.md": frontMatter + source + "\n"}))
			if len(problems) == 0 {
				continue
			}
			fmt.Fprintf(&result, "@@@ %s : %s\n", strings.TrimSuffix(filepath.Base(file), ".txt"), name)
			for _, p := range problems {
				p.Line -= strings.Count(frontMatter, "\n")
				result.WriteString(strings.Replace(describe(p), "content/blog/un.md:", "ligne ", 1) + "\n")
			}
		}
	}

	const file = "testdata/problems.txt"
	if *update {
		if err := os.MkdirAll("testdata", 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(result.String()), 0644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	got, expected := strings.Split(result.String(), "\n"), strings.Split(string(want), "\n")
	for i := range max(len(got), len(expected)) {
		if i >= len(got) || i >= len(expected) || got[i] != expected[i] {
			t.Fatalf("another result than in %s, from line %d:\n%s", file, i+1, strings.Join(got[min(i, len(got)):min(i+10, len(got))], "\n"))
		}
	}
}
