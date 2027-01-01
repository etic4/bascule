package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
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
		exitOnError(cmdBuild(args))
	case "validate":
		os.Exit(cmdValidate(args, os.Stdout))
	case "serve":
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		context.AfterFunc(ctx, stop) // a second signal stops immediately
		exitOnError(cmdServe(ctx, args, os.Stdout))
	case "init":
		exitOnError(cmdInit(args, os.Stdout))
	case "create-admin":
		exitOnError(cmdCreateAdmin(args, os.Stdin, os.Stdout))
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

// checkSite returns an error if root is not a site: a command would create its
// files there.
func checkSite(root string) error {
	if _, err := os.Stat(filepath.Join(root, "site.toml")); err != nil {
		if !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, syscall.ENOTDIR) {
			return err
		}
		return fmt.Errorf("%s n'est pas un site Bascule : il n'y a pas de site.toml.\nIndiquer la racine du site avec --root, ou créer un site avec « bascule init »", root)
	}
	return nil
}

func cmdBuild(args []string) error {
	flags := newFlags("build")
	root := rootFlag(flags)
	parseOptions(flags, args)
	if err := checkSite(*root); err != nil {
		return err
	}

	// They do not prevent the publication, unless the build itself fails.
	printProblems(os.Stderr, validate.Site(*root))
	return ssg.Build(*root)
}

// cmdServe runs until ctx is done.
func cmdServe(ctx context.Context, args []string, out io.Writer) error {
	flags := newFlags("serve")
	root := rootFlag(flags)
	port := flags.String("port", "8090", "`numéro` du port ; sans cette option, 8090")
	uiDir := flags.String("ui", "", "relire les pages de l'administration dans ce `dossier`, pour développer Bascule")
	parseOptions(flags, args)
	if _, err := strconv.ParseUint(*port, 10, 16); err != nil {
		return usageError(flags, "--port doit être un nombre entre 0 et 65535, reçu : "+*port)
	}
	if err := checkSite(*root); err != nil {
		return err
	}
	// Before anything is written or announced.
	listener, err := net.Listen("tcp", "localhost:"+*port)
	if errors.Is(err, syscall.EADDRINUSE) {
		return fmt.Errorf("le port %s est déjà utilisé, peut-être par un autre « bascule serve ».\nEn choisir un autre avec --port", *port)
	}
	if err != nil {
		return fmt.Errorf("impossible d'écouter sur le port %s : %w", *port, err)
	}
	defer listener.Close()

	if err := migrate.FromMargo(*root); err != nil {
		return err
	}
	srv, err := server.NewServer(*root)
	if err != nil {
		return err
	}
	if *uiDir != "" {
		if srv.UI, err = ui.FromDir(*uiDir); err != nil {
			return err
		}
	}
	if err := srv.InitSchema(); err != nil {
		return fmt.Errorf("lecture du site : %w", err)
	}

	e := srv.NewEcho()
	e.Listener, e.HidePort = listener, true
	fmt.Fprintf(out, "Bascule serve sur http://localhost:%d/\n", listener.Addr().(*net.TCPAddr).Port)
	if srv.SetupCode != "" {
		fmt.Fprintf(out, "Aucun compte n'existe. Code pour créer le premier : %s\n", srv.SetupCode)
	}
	// The site stays editable without its history.
	if err := srv.StartSnapshots(); err != nil {
		fmt.Fprintf(os.Stderr, "Attention : snapshots désactivés : %v\n", err)
	}
	defer srv.StopSnapshots()

	failed := make(chan error, 1)
	go func() { failed <- e.Start("") }()
	select {
	case err := <-failed:
		return fmt.Errorf("serveur arrêté : %w", err)
	case <-ctx.Done():
		timeout, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		e.Shutdown(timeout)
		return nil
	}
}

func cmdInit(args []string, out io.Writer) error {
	flags := newFlags("init")
	template := flags.String("template", "minimal", "`nom` du modèle : "+strings.Join(starter.AvailableTemplates(), ", ")+" ; sans cette option, minimal")
	arguments := parse(flags, args)
	if len(arguments) == 0 {
		return usageError(flags, "il manque le dossier à créer")
	}
	if len(arguments) > 1 {
		return usageError(flags, "un seul dossier est attendu, reçu : "+strings.Join(arguments, ", "))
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

func cmdCreateAdmin(args []string, in io.Reader, out io.Writer) error {
	flags := newFlags("create-admin")
	root := rootFlag(flags)
	parseOptions(flags, args)
	if err := checkSite(*root); err != nil {
		return err
	}

	reader := bufio.NewReader(in)
	fmt.Fprint(out, "Nom d'utilisateur : ")
	username, _ := reader.ReadString('\n')
	username = strings.TrimSpace(username)

	fmt.Fprint(out, "Mot de passe : ")
	password, _ := reader.ReadString('\n')
	// Its spaces count, as on the login page.
	password = strings.TrimRight(password, "\r\n")

	if username == "" || password == "" {
		return errors.New("nom d'utilisateur et mot de passe requis")
	}

	if err := migrate.FromMargo(*root); err != nil {
		return err
	}
	store := auth.NewUserStore(*root)
	if err := store.Load(); err != nil {
		return err
	}
	if err := store.CreateUser(username, password, "admin"); err != nil {
		return err
	}
	fmt.Fprintf(out, "Admin '%s' créé.\n", username)
	return nil
}
