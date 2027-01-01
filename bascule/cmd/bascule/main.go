package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"bascule/licenses"
	"bascule/pkg/auth"
	"bascule/pkg/migrate"
	"bascule/pkg/server"
	"bascule/pkg/ssg"
	"bascule/pkg/starter"
	"bascule/pkg/validate"
	"bascule/ui"
)

func main() {
	if len(os.Args) < 2 {
		printUsage(os.Stderr)
		os.Exit(1)
	}

	name, args := os.Args[1], os.Args[2:]
	if name == "help" || name == "--help" || name == "-h" {
		if len(args) == 0 {
			printUsage(os.Stdout)
			return
		}
		// "help snapshot list" is "snapshot list --help".
		name, args = args[0], append(args[1:], "--help")
	}

	switch name {
	case "build":
		cmdBuild(args)
	case "validate":
		os.Exit(cmdValidate(args, os.Stdout))
	case "serve":
		cmdServe(args)
	case "init":
		exitOnError(cmdInit(args, os.Stdout))
	case "create-admin":
		cmdCreateAdmin(args)
	case "snapshot":
		exitOnError(cmdSnapshot(args, os.Stdout))
	case "restore":
		exitOnError(cmdRestore(args, os.Stdout))
	case "backup":
		exitOnError(cmdBackup(args, os.Stdout))
	case "licenses":
		parseOptions(newFlags("licenses"), args)
		fmt.Printf("%s\n%s", licenses.AGPL, licenses.ThirdParty)
	case "help":
		printUsage(os.Stdout)
	default:
		fmt.Fprintf(os.Stderr, "Erreur : commande inconnue : %s\n\n", name)
		printUsage(os.Stderr)
		os.Exit(1)
	}
}

func cmdBuild(args []string) {
	fs := newFlags("build")
	root := rootFlag(fs)
	parseOptions(fs, args)

	// They do not prevent the publication, unless the build itself fails.
	printProblems(os.Stderr, validate.Site(*root))
	if err := ssg.Build(*root); err != nil {
		fmt.Fprintf(os.Stderr, "Erreur : %v\n", err)
		os.Exit(1)
	}
}

func cmdServe(args []string) {
	fset := newFlags("serve")
	root := rootFlag(fset)
	port := fset.String("port", "8090", "`numéro` du port ; sans cette option, 8090")
	uiDir := fset.String("ui", "", "relire les pages de l'administration dans ce `dossier`, pour développer Bascule")
	parseOptions(fset, args)

	migrateSite(*root)
	srv, err := server.NewServer(*root)
	exitOnError(err)
	if *uiDir != "" {
		pages, err := ui.FromDir(*uiDir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Erreur : %v\n", err)
			os.Exit(1)
		}
		srv.UI = pages
	}
	if err := srv.InitSchema(); err != nil {
		fmt.Fprintf(os.Stderr, "Erreur initialisation : %v\n", err)
		os.Exit(1)
	}

	e := srv.NewEcho()
	fmt.Printf("Bascule serve sur http://localhost:%s/\n", *port)
	if srv.SetupCode != "" {
		fmt.Printf("Aucun compte n'existe. Code pour créer le premier : %s\n", srv.SetupCode)
	}
	// The site stays editable without its history.
	if err := srv.StartSnapshots(); err != nil {
		fmt.Fprintf(os.Stderr, "Attention : snapshots désactivés : %v\n", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	failed := make(chan error, 1)
	go func() { failed <- e.Start("localhost:" + *port) }()

	select {
	case err := <-failed:
		srv.StopSnapshots()
		fmt.Fprintf(os.Stderr, "Erreur serveur : %v\n", err)
		os.Exit(1)
	case <-ctx.Done():
		stop() // a second signal stops immediately
		timeout, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		e.Shutdown(timeout)
		srv.StopSnapshots()
	}
}

func cmdInit(args []string, out io.Writer) error {
	fs := newFlags("init")
	template := fs.String("template", "minimal", "`nom` du modèle : "+strings.Join(starter.AvailableTemplates(), ", ")+" ; sans cette option, minimal")
	arguments := parse(fs, args)
	if len(arguments) == 0 {
		return usageError(fs, "il manque le dossier à créer")
	}
	if len(arguments) > 1 {
		return usageError(fs, "un seul dossier est attendu, reçu : "+strings.Join(arguments, ", "))
	}
	targetDir := arguments[0]

	if err := starter.InitProject(*template, targetDir); err != nil {
		return err
	}
	fmt.Fprintf(out, "Site créé dans %s (modèle : %s)\n", targetDir, *template)
	fmt.Fprintln(out, "Prochaines étapes :")
	fmt.Fprintf(out, "  bascule build --root %s\n", targetDir)
	fmt.Fprintf(out, "  bascule serve --root %s\n", targetDir)
	return nil
}

func cmdCreateAdmin(args []string) {
	fs := newFlags("create-admin")
	root := rootFlag(fs)
	parseOptions(fs, args)

	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Nom d'utilisateur : ")
	username, _ := reader.ReadString('\n')
	username = strings.TrimSpace(username)

	fmt.Print("Mot de passe : ")
	password, _ := reader.ReadString('\n')
	password = strings.TrimSpace(password)

	if username == "" || password == "" {
		fmt.Fprintln(os.Stderr, "Nom d'utilisateur et mot de passe requis")
		os.Exit(1)
	}

	migrateSite(*root)
	store := auth.NewUserStore(*root)
	exitOnError(store.Load())
	if err := store.CreateUser(username, password, "admin"); err != nil {
		fmt.Fprintf(os.Stderr, "Erreur : %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Admin '%s' créé.\n", username)
}

// migrateSite reprend les données d'un site Margo. Un échec arrête le programme :
// sans les comptes existants, l'administration demanderait d'en créer un premier.
func migrateSite(root string) {
	if err := migrate.FromMargo(root); err != nil {
		fmt.Fprintf(os.Stderr, "Erreur : %v\n", err)
		os.Exit(1)
	}
}
