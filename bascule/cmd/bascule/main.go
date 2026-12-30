package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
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
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "build":
		cmdBuild(os.Args[2:])
	case "validate":
		os.Exit(cmdValidate(os.Args[2:], os.Stdout))
	case "serve":
		cmdServe(os.Args[2:])
	case "init":
		cmdInit(os.Args[2:])
	case "create-admin":
		cmdCreateAdmin(os.Args[2:])
	case "snapshot":
		exitOnError(cmdSnapshot(os.Args[2:], os.Stdout))
	case "restore":
		exitOnError(cmdRestore(os.Args[2:], os.Stdout))
	case "backup":
		exitOnError(cmdBackup(os.Args[2:], os.Stdout))
	case "licenses":
		fmt.Printf("%s\n%s", licenses.AGPL, licenses.ThirdParty)
	case "help", "--help", "-h":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "commande inconnue : %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func cmdBuild(args []string) {
	fs := flag.NewFlagSet("build", flag.ExitOnError)
	root := fs.String("root", ".", "racine du projet")
	fs.Parse(args)

	// They do not prevent the publication, unless the build itself fails.
	printProblems(os.Stderr, validate.Site(*root))
	if err := ssg.Build(*root); err != nil {
		fmt.Fprintf(os.Stderr, "Erreur : %v\n", err)
		os.Exit(1)
	}
}

func cmdServe(args []string) {
	fset := flag.NewFlagSet("serve", flag.ExitOnError)
	root := fset.String("root", ".", "racine du projet")
	port := fset.String("port", "8090", "port d'écoute")
	uiDir := fset.String("ui", "", "relire l'interface d'administration depuis ce dossier (développement)")
	fset.Parse(args)

	migrateSite(*root)
	srv := server.NewServer(*root)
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

func cmdInit(args []string) {
	fs := flag.NewFlagSet("init", flag.ExitOnError)
	template := fs.String("template", "minimal", "template de démarrage (minimal, blog, doc)")
	fs.Parse(args)

	if fs.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "Usage : bascule init [--template <nom>] <dossier>")
		fmt.Fprintf(os.Stderr, "Templates disponibles : %s\n", strings.Join(starter.AvailableTemplates(), ", "))
		os.Exit(1)
	}
	targetDir := fs.Arg(0)

	if err := starter.InitProject(*template, targetDir); err != nil {
		fmt.Fprintf(os.Stderr, "Erreur : %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Projet créé dans %s/ (template : %s)\n", targetDir, *template)
	fmt.Println("Prochaines étapes :")
	fmt.Printf("  bascule build --root %s\n", targetDir)
	fmt.Printf("  bascule serve --root %s\n", targetDir)
}

func cmdCreateAdmin(args []string) {
	fs := flag.NewFlagSet("create-admin", flag.ExitOnError)
	root := fs.String("root", ".", "racine du projet")
	fs.Parse(args)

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
	store.Load()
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

func printUsage() {
	fmt.Println("Usage : bascule <commande> [options]")
	fmt.Println()
	fmt.Println("Commandes :")
	fmt.Println("  build          Générer le site statique")
	fmt.Println("  validate       Chercher les erreurs dans les fichiers du site")
	fmt.Println("  serve          Démarrer le serveur d'administration")
	fmt.Println("  init           Créer un nouveau site depuis un template")
	fmt.Println("  create-admin   Créer un compte administrateur")
	fmt.Println("  snapshot       Enregistrer l'état du site, ou lister les snapshots (snapshot list)")
	fmt.Println("  restore        Remettre le site, ou un fichier, dans l'état d'un snapshot")
	fmt.Println("  backup         Copier l'historique du site dans un fichier")
	fmt.Println("  licenses       Afficher la licence de Bascule et celles de ce qu'il contient")
}
