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
	migrateSite(root)
	_, siteErr := os.Stat(filepath.Join(root, "site.toml"))
	_, dbErr := os.Stat(filepath.Join(root, ".bascule", "snapshots.db"))
	if siteErr != nil && dbErr != nil {
		return nil, fmt.Errorf("%s n'est pas un site Bascule", root)
	}
	return snapshot.Open(root)
}

func cmdSnapshot(args []string, out io.Writer) error {
	if len(args) > 0 && args[0] == "list" {
		return cmdSnapshotList(args[1:], out)
	}
	fs := flag.NewFlagSet("snapshot", flag.ExitOnError)
	root := fs.String("root", ".", "racine du projet")
	name := fs.String("name", "", "nom du snapshot, qui sera alors toujours conservé")
	fs.Parse(args)
	if fs.NArg() > 0 {
		return errors.New("usage : bascule snapshot [--root <dossier>] [--name <nom>]\n         bascule snapshot list [--root <dossier>] [--limit <n>] [--file <chemin>]")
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
	fs := flag.NewFlagSet("snapshot list", flag.ExitOnError)
	root := fs.String("root", ".", "racine du projet")
	limit := fs.Int("limit", 20, "nombre de snapshots affichés")
	file := fs.String("file", "", "seulement ceux où ce fichier a changé (ex. content/blog/article.md)")
	fs.Parse(args)
	if fs.NArg() > 0 || *limit < 1 {
		return errors.New("usage : bascule snapshot list [--root <dossier>] [--limit <n>] [--file <chemin>]")
	}

	store, err := openHistory(*root)
	if err != nil {
		return err
	}
	defer store.Close()
	var list []snapshot.Snapshot
	if *file != "" {
		list, err = store.FileHistory(*file)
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
	fs := flag.NewFlagSet("restore", flag.ExitOnError)
	root := fs.String("root", ".", "racine du projet")
	file := fs.String("file", "", "restaurer seulement ce fichier (ex. content/blog/article.md)")
	fs.Parse(args)
	// Options after the number are not parsed: ignoring a --file placed there
	// would restore the whole site.
	if fs.NArg() != 1 {
		return errors.New("usage : bascule restore [--root <dossier>] [--file <chemin>] <n° de snapshot>")
	}
	id, err := strconv.ParseInt(fs.Arg(0), 10, 64)
	if err != nil {
		return fmt.Errorf("numéro de snapshot invalide : %s", fs.Arg(0))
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
		_, err = store.RestoreFile(id, *file, "")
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
	fs := flag.NewFlagSet("backup", flag.ExitOnError)
	root := fs.String("root", ".", "racine du projet")
	fs.Parse(args)
	if fs.NArg() != 1 {
		return errors.New("usage : bascule backup [--root <dossier>] <fichier>")
	}

	store, err := openHistory(*root)
	if err != nil {
		return err
	}
	defer store.Close()
	if _, _, err := store.Create(snapshot.KindAuto, "", ""); err != nil {
		return err
	}
	if err := store.Backup(fs.Arg(0)); err != nil {
		return err
	}
	fmt.Fprintf(out, "Historique copié dans %s.\n", fs.Arg(0))
	return nil
}
