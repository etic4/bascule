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

	problems := validate.Site(*root)
	if len(problems) == 0 {
		fmt.Fprintln(out, "Aucun problème trouvé.")
	}
	if printProblems(out, problems) > 0 {
		return 1
	}
	return 0
}

// printProblems prints nothing if there is no problem. It returns the number of
// errors.
func printProblems(out io.Writer, problems []validate.Problem) int {
	if len(problems) == 0 {
		return 0
	}
	errors, warnings := 0, 0
	for _, p := range problems {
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
	fmt.Fprintf(out, "\n%d erreur%s, %d avertissement%s\n", errors, plural(errors), warnings, plural(warnings))
	return errors
}

func plural(n int) string {
	if n > 1 {
		return "s"
	}
	return ""
}
