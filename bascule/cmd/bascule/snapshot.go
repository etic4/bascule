package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"text/tabwriter"

	"bascule/pkg/migrate"
	"bascule/pkg/snapshot"
)

var kindLabels = map[snapshot.Kind]string{
	snapshot.KindAuto:          "automatique",
	snapshot.KindManual:        "manuel",
	snapshot.KindPublish:       "publication",
	snapshot.KindBeforeRestore: "avant restauration",
	snapshot.KindRestore:       "restauration",
}

func exitOnError(err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erreur : %v\n", err)
		os.Exit(1)
	}
}

// openHistory opens the history of a site. The site itself may be missing: a
// backup can be restored in an empty directory.
func openHistory(root string) (*snapshot.Store, error) {
	if err := migrate.FromMargo(root); err != nil {
		return nil, err
	}
	_, siteErr := os.Stat(filepath.Join(root, "site.toml"))
	_, dbErr := os.Stat(filepath.Join(root, ".bascule", "snapshots.db"))
	if siteErr != nil && dbErr != nil {
		return nil, fmt.Errorf("%s n'est pas un site Bascule", root)
	}
	return snapshot.Open(root)
}

// sitePath returns a typed path as the history writes it: ./content//a.md is
// content/a.md.
func sitePath(path string) string {
	return filepath.ToSlash(filepath.Clean(path))
}

func cmdSnapshot(args []string, out io.Writer) error {
	if len(args) > 0 && args[0] == "list" {
		return cmdSnapshotList(args[1:], out)
	}
	fs := newFlags("snapshot")
	root := rootFlag(fs)
	name := fs.String("name", "", "`nom` du snapshot, qui ne sera alors jamais effacé")
	if err := noArguments(fs, parse(fs, args)); err != nil {
		return err
	}

	store, err := openHistory(*root)
	if err != nil {
		return err
	}
	defer store.Close()
	snap, created, err := store.Create(snapshot.KindManual, *name, "")
	if err != nil {
		return err
	}
	if created {
		fmt.Fprintf(out, "Snapshot %d créé.\n", snap.ID)
	} else {
		fmt.Fprintf(out, "Rien n'a changé depuis le snapshot %d.\n", snap.ID)
	}
	return nil
}

func cmdSnapshotList(args []string, out io.Writer) error {
	fs := newFlags("snapshot list")
	root := rootFlag(fs)
	limit := fs.Int("limit", 20, "`nombre` de snapshots affichés ; sans cette option, 20")
	file := fs.String("file", "", "`chemin` d'un fichier, depuis la racine du site : seulement les snapshots où il a changé")
	if err := noArguments(fs, parse(fs, args)); err != nil {
		return err
	}
	if *limit < 1 {
		return usageError(fs, "--limit doit valoir au moins 1")
	}

	store, err := openHistory(*root)
	if err != nil {
		return err
	}
	defer store.Close()
	var list []snapshot.Snapshot
	if *file != "" {
		list, err = store.FileHistory(sitePath(*file))
		list = list[:min(*limit, len(list))]
	} else {
		list, err = store.List(*limit)
	}
	if err != nil {
		return err
	}
	if len(list) == 0 {
		fmt.Fprintln(out, "Aucun snapshot.")
		return nil
	}
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "N°\tDATE\tTYPE\tAUTEUR\tNOM")
	for _, snap := range list {
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\n", snap.ID, snap.CreatedAt.Format("2006-01-02 15:04"), kindLabels[snap.Kind], snap.Author, snap.Name)
	}
	return w.Flush()
}

func cmdRestore(args []string, out io.Writer) error {
	fs := newFlags("restore")
	root := rootFlag(fs)
	file := fs.String("file", "", "`chemin` du seul fichier à restaurer, depuis la racine du site")
	arguments := parse(fs, args)
	if len(arguments) != 1 {
		return usageError(fs, "un numéro de snapshot est attendu, et un seul")
	}
	id, err := strconv.ParseInt(arguments[0], 10, 64)
	if err != nil {
		return fmt.Errorf("numéro de snapshot invalide : %s", arguments[0])
	}
	fileGiven := false
	fs.Visit(func(f *flag.Flag) { fileGiven = fileGiven || f.Name == "file" })
	if fileGiven && *file == "" {
		return errors.New("--file est vide")
	}

	store, err := openHistory(*root)
	if err != nil {
		return err
	}
	defer store.Close()
	if fileGiven {
		_, err = store.RestoreFile(id, sitePath(*file), "")
	} else {
		_, err = store.RestoreSite(id, "")
	}
	if err != nil {
		return err
	}
	if fileGiven {
		fmt.Fprintf(out, "%s restauré depuis le snapshot %d.\n", *file, id)
	} else {
		fmt.Fprintf(out, "Site restauré depuis le snapshot %d.\n", id)
	}
	fmt.Fprintln(out, "L'état précédent reste disponible : bascule snapshot list")
	return nil
}

func cmdBackup(args []string, out io.Writer) error {
	fs := newFlags("backup")
	root := rootFlag(fs)
	arguments := parse(fs, args)
	if len(arguments) != 1 {
		return usageError(fs, "un fichier de destination est attendu, et un seul")
	}

	store, err := openHistory(*root)
	if err != nil {
		return err
	}
	defer store.Close()
	if _, _, err := store.Create(snapshot.KindAuto, "", ""); err != nil {
		return err
	}
	if err := store.Backup(arguments[0]); err != nil {
		return err
	}
	fmt.Fprintf(out, "Historique copié dans %s.\n", arguments[0])
	return nil
}
