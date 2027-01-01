package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"
)

// commandHelp is what `bascule help <command>` prints, besides the options, which
// come from the flag set of the command.
type commandHelp struct {
	summary  string
	usage    []string
	details  string
	examples []example
}

type example struct{ purpose, command string }

// commandNames gives the order of the general help.
var commandNames = []string{"init", "build", "validate", "serve", "create-admin", "snapshot", "snapshot list", "restore", "backup", "licenses"}

var helps = map[string]commandHelp{
	"init": {
		summary: "Créer un nouveau site à partir d'un modèle",
		usage:   []string{"bascule init [--template <nom>] <dossier>"},
		details: `Le dossier est créé s'il n'existe pas. S'il existe, il doit être vide, fichiers
cachés compris : init n'écrit jamais dans un dossier qui contient déjà quelque
chose.

Modèles :
  minimal   un accueil, deux sections, des templates courts
  blog      articles datés, images, thèmes, galerie, flux Atom
  doc       menu latéral, sommaire, pages précédente et suivante`,
		examples: []example{
			{"Créer un site minimal dans mon-site/", "bascule init mon-site"},
			{"Créer un blog dans mon-blog/", "bascule init --template blog mon-blog"},
			{"Créer une documentation dans le dossier courant, s'il est vide", "bascule init --template doc ."},
		},
	},
	"build": {
		summary: "Construire le site, dans public/",
		usage:   []string{"bascule build [--root <dossier>]"},
		details: `Affiche les problèmes du site, comme validate, puis le construit. Les problèmes
n'arrêtent pas la construction, sauf ceux qui empêchent d'écrire une page. Le
site déjà construit n'est remplacé que si tout a réussi.`,
		examples: []example{
			{"Construire le site du dossier courant", "bascule build"},
			{"Construire un site qui est ailleurs", "bascule build --root mon-site"},
			{"Construire seulement s'il n'y a pas d'erreur", "bascule validate && bascule build"},
		},
	},
	"validate": {
		summary: "Chercher les erreurs dans les fichiers du site",
		usage:   []string{"bascule validate [--root <dossier>]"},
		details: `Ne modifie rien. Chaque problème est affiché avec son fichier, sa ligne et la
correction à faire. Le code de sortie est 1 s'il y a au moins une erreur, et 0
s'il n'y a que des avertissements.`,
		examples: []example{
			{"Vérifier le site du dossier courant", "bascule validate"},
			{"Vérifier un site qui est ailleurs", "bascule validate --root mon-site"},
		},
	},
	"serve": {
		summary: "Démarrer l'administration, dans le navigateur",
		usage:   []string{"bascule serve [--root <dossier>] [--port <numéro>] [--ui <dossier>]"},
		details: `L'administration est sur http://localhost:8090, et n'est accessible que depuis
cette machine. Ctrl+C l'arrête. Tant qu'il n'y a pas de compte, un code affiché
au démarrage permet de créer le premier.

Le serveur prend aussi des snapshots pendant qu'on travaille. Il n'affiche pas
le site publié.`,
		examples: []example{
			{"Modifier le site du dossier courant", "bascule serve"},
			{"Ouvrir un deuxième site en même temps, sur un autre port", "bascule serve --root autre-site --port 8091"},
		},
	},
	"create-admin": {
		summary: "Créer un compte administrateur",
		usage:   []string{"bascule create-admin [--root <dossier>]"},
		details: `Demande un nom et un mot de passe, qui est visible pendant la saisie. Si le
serveur tourne, redémarrez-le ensuite.`,
		examples: []example{
			{"Créer un compte pour le site du dossier courant", "bascule create-admin"},
			{"Créer un compte pour un site qui est ailleurs", "bascule create-admin --root mon-site"},
		},
	},
	"snapshot": {
		summary: "Enregistrer l'état du site",
		usage: []string{
			"bascule snapshot [--root <dossier>] [--name <nom>]",
			"bascule snapshot list [options]    (voir : bascule help snapshot list)",
		},
		details: `Un snapshot contient les contenus, les images, les templates, les styles et les
réglages, mais ni public/ ni les comptes. Si rien n'a changé depuis le dernier,
aucun n'est créé, sauf si un nom est donné.`,
		examples: []example{
			{"Enregistrer l'état actuel", "bascule snapshot"},
			{"Enregistrer un état à toujours conserver", `bascule snapshot --name "avant refonte"`},
		},
	},
	"snapshot list": {
		summary: "Lister les snapshots, avec leur numéro",
		usage:   []string{"bascule snapshot list [--root <dossier>] [--limit <nombre>] [--file <chemin>]"},
		details: `Les plus récents viennent en premier. Le numéro est celui que demande restore.`,
		examples: []example{
			{"Voir les 20 derniers snapshots", "bascule snapshot list"},
			{"Voir seulement les 5 derniers", "bascule snapshot list --limit 5"},
			{"Trouver les versions d'une page", "bascule snapshot list --file content/blog/article.md"},
		},
	},
	"restore": {
		summary: "Remettre le site, ou un fichier, dans l'état d'un snapshot",
		usage:   []string{"bascule restore [--root <dossier>] [--file <chemin>] <numéro>"},
		details: `Le numéro est donné par « bascule snapshot list ». Sans --file, tout le site est
remis dans cet état : les fichiers ajoutés depuis sont supprimés.

L'état actuel est enregistré avant, donc une restauration peut s'annuler de la
même façon. Lancez ensuite build pour mettre à jour le site publié.`,
		examples: []example{
			{"Remettre une seule page comme dans le snapshot 12", "bascule restore --file content/blog/article.md 12"},
			{"Remettre tout le site comme dans le snapshot 12", "bascule restore 12"},
		},
	},
	"backup": {
		summary: "Copier l'historique du site dans un fichier",
		usage:   []string{"bascule backup [--root <dossier>] <fichier>"},
		details: `Prend un snapshot si quelque chose a changé, puis copie tous les snapshots. Le
fichier ne doit pas exister. Le serveur peut continuer de tourner. Les comptes
n'y sont pas : copiez aussi .bascule/users.json.`,
		examples: []example{
			{"Sauvegarder le site du dossier courant", "bascule backup ../sauvegarde.db"},
			{"Mettre la date dans le nom", "bascule backup --root mon-site mon-site-$(date +%F).db"},
		},
	},
	"licenses": {
		summary: "Afficher la licence de Bascule et celles de ce qu'il contient",
		usage:   []string{"bascule licenses"},
		examples: []example{
			{"Lire les licences page par page", "bascule licenses | less"},
		},
	},
}

// newFlags creates the flag set of a command, which must be in helps.
func newFlags(command string) *flag.FlagSet {
	fs := flag.NewFlagSet(command, flag.ContinueOnError)
	fs.SetOutput(io.Discard) // parse prints the help and the errors
	fs.Usage = func() {}
	return fs
}

func rootFlag(fs *flag.FlagSet) *string {
	return fs.String("root", ".", "`dossier` du site ; sans cette option, le dossier courant")
}

// parse reads the options and returns the arguments. It stops the program if the
// help is requested or an option is wrong.
func parse(fs *flag.FlagSet, args []string) []string {
	arguments, err := parseArgs(fs, args)
	if errors.Is(err, flag.ErrHelp) {
		printHelp(os.Stdout, fs)
		os.Exit(0)
	}
	exitOnError(err)
	return arguments
}

// parseOptions is parse for a command without arguments.
func parseOptions(fs *flag.FlagSet, args []string) {
	exitOnError(noArguments(fs, parse(fs, args)))
}

// parseArgs accepts options after the arguments too. FlagSet.Parse stops at the
// first argument: in `init site --template blog`, it would ignore the template.
func parseArgs(fs *flag.FlagSet, args []string) (arguments []string, err error) {
	for {
		if err := fs.Parse(args); errors.Is(err, flag.ErrHelp) {
			return nil, err
		} else if err != nil {
			return nil, usageError(fs, flagErrors.Replace(err.Error()))
		}
		rest := fs.Args()
		if len(rest) == 0 {
			return arguments, nil
		}
		if read := len(args) - len(rest); read > 0 && args[read-1] == "--" {
			return append(arguments, rest...), nil
		}
		arguments = append(arguments, rest[0])
		args = rest[1:]
	}
}

// flagErrors translates the errors of the flag package, which writes the options
// with a single dash.
var flagErrors = strings.NewReplacer(
	"flag provided but not defined: -", "option inconnue : --",
	"flag needs an argument: -", "il manque une valeur à l'option --",
	"invalid value ", "valeur incorrecte ",
	" for flag -", " pour l'option --",
	": parse error", "",
	": value out of range", "",
)

func noArguments(fs *flag.FlagSet, arguments []string) error {
	if len(arguments) == 0 {
		return nil
	}
	message := fmt.Sprintf("argument inattendu : %s", arguments[0])
	if fs.Lookup("root") != nil {
		message += "\nLe dossier du site se donne avec l'option --root."
	}
	return usageError(fs, message)
}

func usageError(fs *flag.FlagSet, message string) error {
	return fmt.Errorf("%s\n\nUsage :\n  %s\n\nAide et exemples : bascule help %s",
		message, strings.Join(helps[fs.Name()].usage, "\n  "), fs.Name())
}

func printHelp(out io.Writer, fs *flag.FlagSet) {
	help := helps[fs.Name()]
	fmt.Fprintf(out, "%s.\n\nUsage :\n  %s\n", help.summary, strings.Join(help.usage, "\n  "))
	if help.details != "" {
		fmt.Fprintf(out, "\n%s\n", help.details)
	}
	options := tabwriter.NewWriter(out, 0, 0, 3, ' ', 0)
	title := "\nOptions :\n"
	fs.VisitAll(func(f *flag.Flag) {
		value, usage := flag.UnquoteUsage(f)
		fmt.Fprintf(options, "%s  --%s <%s>\t%s\n", title, f.Name, value, usage)
		title = ""
	})
	options.Flush()
	fmt.Fprint(out, "\nExemples :\n")
	for i, e := range help.examples {
		if i > 0 {
			fmt.Fprintln(out)
		}
		fmt.Fprintf(out, "  # %s\n  %s\n", e.purpose, e.command)
	}
}

func printUsage(out io.Writer) {
	fmt.Fprint(out, "Bascule construit des sites statiques, et permet de les modifier dans un navigateur.\n\n")
	fmt.Fprint(out, "Usage :\n  bascule <commande> [options] [argument]\n\nCommandes :\n")
	commands := tabwriter.NewWriter(out, 0, 0, 3, ' ', 0)
	for _, name := range commandNames {
		fmt.Fprintf(commands, "  %s\t%s\n", name, helps[name].summary)
	}
	fmt.Fprint(commands, "  help\tAfficher cette aide, ou celle d'une commande\n")
	commands.Flush()
	fmt.Fprint(out, `
Les commandes agissent sur le site du dossier courant. Pour un autre site,
ajoutez --root <dossier>. Les options se placent avant ou après l'argument.

Pour commencer :
  bascule init mon-site              # crée le site dans un nouveau dossier
  bascule build --root mon-site      # le construit dans mon-site/public/
  bascule serve --root mon-site      # ouvre l'administration

Options et exemples d'une commande :
  bascule help <commande>            # par exemple : bascule help init
`)
}
