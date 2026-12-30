# Comment publier et distribuer Bascule

Ce document décrit les étapes pour rendre Bascule disponible publiquement,
du workflow local le plus simple jusqu'à une distribution complète avec
binaires pré-compilés et site dédié.

---

## Table des matières

1. [Workflow local](#1-workflow-local)
2. [Préparer le dépôt public](#2-préparer-le-dépôt-public)
3. [Releases automatiques avec GoReleaser](#3-releases-automatiques-avec-goreleaser)
4. [Script d'installation](#4-script-dinstallation)
5. [Site web dédié](#5-site-web-dédié)
6. [Gestionnaires de paquets](#6-gestionnaires-de-paquets)
7. [Feuille de route](#7-feuille-de-route)

---

## 1. Workflow local

Le workflow de base, sans rien publier. Utile pour un usage personnel ou
pour partager le binaire manuellement.

### Builder le binaire

```bash
# Depuis la racine du projet bascule/
make build
```

Cela lance `go build -o bascule ./cmd/bascule` : seul Go est nécessaire.

Le binaire résultant `bascule/bascule` est autonome : l'interface
d'administration est embarquée via `go:embed`.

### Créer un site

```bash
# Copier le binaire où on veut
cp bascule/bascule ~/mes-projets/

# Créer un site à partir d'un template
~/mes-projets/bascule init --template blog mon-site
```

Templates disponibles : `minimal`, `blog`,`doc`.

### Utiliser le site

```bash
# Lancer l'interface d'administration
~/mes-projets/bascule serve --root ~/mes-projets/mon-site --port 8090
# → http://localhost:8090

# Builder le site statique (HTML dans mon-site/public/)
~/mes-projets/bascule build --root ~/mes-projets/mon-site

```

---

## 2. Préparer le dépôt public

Avant de rendre le repo public, quelques éléments à mettre en place.

### Licence

Choisie et en place : voir la fin du [README](README.md). Avant une version, relancer `tools/licenses.sh` si une dépendance a changé ; `make test` signale un oubli.

### README.md

Le README est la vitrine du projet. Il devrait contenir :

- **Titre + description courte** — ce que fait Bascule en une phrase
- **Capture d'écran** de l'interface d'administration
- **Installation** — lien vers les binaires ou commande d'installation
- **Démarrage rapide** — `bascule init` → `bascule serve` en 3 commandes
- **Templates disponibles** — liste avec descriptions
- **Documentation** — lien vers le site de doc ou le dossier `doc/`
- **Contribution** — comment builder depuis les sources
- **Licence**

### .gitignore

Vérifier que le `.gitignore` exclut :

```gitignore
# Binaire compilé
bascule/bascule
bascule/bascule-*

# Dépendances
e2e/node_modules/

# Données de test/dev
bascule/testsite/public/
bascule/testsite/medias/
```

