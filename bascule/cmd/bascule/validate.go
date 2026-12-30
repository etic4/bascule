package main

import (
	"flag"
	"fmt"
	"io"

	"bascule/pkg/validate"
)

// cmdValidate prints the problems of a site and returns the exit code: 1 if there
// is an error, 0 if there are only warnings.
func cmdValidate(args []string, out io.Writer) int {
	fs := flag.NewFlagSet("validate", flag.ExitOnError)
	root := fs.String("root", ".", "racine du projet")
	fs.Parse(args)

	errors, warnings := 0, 0
	for _, p := range validate.Site(*root) {
		place, kind := p.File, "erreur"
		if p.Line > 0 {
			place = fmt.Sprintf("%s:%d", p.File, p.Line)
		}
		if p.Warning {
			kind = "attention"
			warnings++
		} else {
			errors++
		}
		fmt.Fprintf(out, "%s : %s : %s\n    → %s\n", place, kind, p.Message, p.Fix)
	}
	if errors+warnings == 0 {
		fmt.Fprintln(out, "Aucun problème trouvé.")
		return 0
	}
	fmt.Fprintf(out, "\n%d erreur%s, %d avertissement%s\n", errors, plural(errors), warnings, plural(warnings))
	if errors > 0 {
		return 1
	}
	return 0
}

func plural(n int) string {
	if n > 1 {
		return "s"
	}
	return ""
}
