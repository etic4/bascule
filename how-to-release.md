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

Cela enchaîne :
1. Build du frontend admin (`npm run build` dans `admin/`)
2. Copie de la SPA dans `bascule/frontend/dist/`
3. Compilation Go avec `go build -o bascule ./cmd/bascule`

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

Créer un fichier `LICENSE` à la racine. Choix courants pour ce type de projet :

- **MIT** — très permissive, simple, la plus courante pour les outils CLI
- **Apache 2.0** — comme MIT mais avec protection brevets
- **GPL v3** — copyleft, les dérivés doivent rester open source

Exemple pour MIT :

```
MIT License

Copyright (c) 2025 [Nom]

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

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

# Frontend buildé (embarqué dans le binaire, pas dans le repo)
bascule/frontend/dist/

# Dépendances
admin/node_modules/

# Données de test/dev
bascule/testsite/public/
bascule/testsite/medias/
```

