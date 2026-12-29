// Package migrate adapte au lancement les sites créés avec Margo, l'ancien
// nom de Bascule. Il pourra être supprimé une fois tous les sites migrés.
package migrate

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
)

const (
	oldDataDir  = ".margo"
	newDataDir  = ".bascule"
	oldDefaults = "margo.defaults.toml"
	newDefaults = "bascule.defaults.toml"
)

// FromMargo renomme les données internes d'un site Margo. Sans effet sur un
// site déjà migré. Aucun fichier existant de .bascule/ n'est écrasé.
//
// L'appelant doit s'arrêter en cas d'erreur : démarrer sans users.json
// donnerait un accès administrateur anonyme.
func FromMargo(root string) error {
	if err := migrateDataDir(root); err != nil {
		return fmt.Errorf("migration de %s : %w", oldDataDir, err)
	}
	// Fichier régénéré à chaque démarrage : l'écraser est sans conséquence.
	err := os.Rename(filepath.Join(root, oldDefaults), filepath.Join(root, newDefaults))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("migration de %s : %w", oldDefaults, err)
	}
	return nil
}

func migrateDataDir(root string) error {
	oldDir := filepath.Join(root, oldDataDir)
	newDir := filepath.Join(root, newDataDir)

	entries, err := os.ReadDir(oldDir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}

	if _, err := os.Lstat(newDir); errors.Is(err, fs.ErrNotExist) {
		if err := os.Rename(oldDir, newDir); err != nil {
			return err
		}
		log.Printf("migration : %s/ renommé en %s/", oldDataDir, newDataDir)
		return nil
	} else if err != nil {
		return err
	}

	// Les deux dossiers existent : ne déplacer que ce qui manque.
	kept := false
	for _, entry := range entries {
		dst := filepath.Join(newDir, entry.Name())
		if _, err := os.Lstat(dst); err == nil {
			kept = true
			log.Printf("migration : %s/%s conservé, %s/%s existe déjà", oldDataDir, entry.Name(), newDataDir, entry.Name())
			continue
		} else if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if err := os.Rename(filepath.Join(oldDir, entry.Name()), dst); err != nil {
			return err
		}
		log.Printf("migration : %s/%s déplacé vers %s/", oldDataDir, entry.Name(), newDataDir)
	}
	if kept {
		return nil
	}
	return os.Remove(oldDir)
}
