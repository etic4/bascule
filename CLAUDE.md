# Bascule

Générateur de sites statiques avec interface d'administration, en un seul binaire Go. Issu du projet `margo` (`~/dev/PROJETS/margocms`).

## Règles

- **Git : seuls les commits sont autorisés**, atomiques, en français, sous l'identité git de l'utilisateur et sans mention de Claude. **Toujours présenter les changements et attendre la confirmation de l'utilisateur avant de commiter.** Tout le reste (branches, push, merge, rebase, stash, réécriture d'historique) est géré par l'utilisateur.

## Organisation

- `bascule/` : code Go (module `bascule`, binaire `bascule/bascule`)
- `bascule/ui/` : pages de l'administration générées par le serveur (templates, style, scripts, textes), embarquées dans le binaire ; `serve --ui bascule/ui` les relit à chaque page
- `e2e/` : tests e2e et captures d'écran (Playwright, seule dépendance npm)
- `tools/vendor/` : produit `bascule/ui/static/vendor/` (ProseMirror figé) ; `npm ci && npm run build`, seulement pour le mettre à jour
- `deploiement/` : `installer.sh`, joint à chaque version, prépare un site sur un serveur sans `sudo` et affiche les étapes restantes (systemd, Caddy) ; `README.md` est son mode d'emploi ; à essayer sur une machine jetable après une modification
- `bascule/licenses/` : licences affichées par `bascule licenses` ; relancer `tools/licenses.sh` quand une dépendance ou les icônes changent
- `doc/` : documentation utilisateur, de dev à dev ; un dossier par section, dont `_meta.toml` donne le titre et l'ordre des pages. Une information n'est donnée qu'à un endroit : les listes complètes sont dans `doc/reference/`
- `site/` : réglages, templates et styles du site de la documentation ; `make site` (`bascule/cmd/docsite`) le construit à partir de `doc/`, dans `build/site/public/`
- `make build` (Go seul), `make test` ; e2e : `make test-e2e`

## Licences

Code en AGPL-3.0-or-later, modèles de `bascule init` en CC0, `doc/` en CC BY-SA 4.0. N'ajouter que des dépendances compatibles avec l'AGPL (MIT, BSD, ISC, Apache 2.0…).

## Contenu des sites

Un site s'édite aussi à la main. Les règles que suit son contenu (structure, front matter, Markdown) se trouvent donc hors de l'administration, dans `pkg/ssg`, et `bascule validate` (`pkg/validate`) signale les erreurs avec leur correction. L'administration applique les mêmes règles, sans en avoir d'autres.

## Principes de l'administration

- Peu de dépendances : `go build` suffit, sans Node ni npm. Pages en `html/template`, scripts en modules natifs du navigateur, ProseMirror figé dans le dépôt, Echo.
- Formulaires : POST, redirection, GET. Les messages passent par une clé dans l'adresse (`?ok=`), jamais par du texte.

## Publication

- **Version :** `make executables`, puis `gh release create vX.Y.Z --target main build/telechargements/*`, une fois `main` poussé.
- **Site de la documentation :** la branche `pages`, dans le worktree `../bascule-pages`, ne contient que le résultat : `make site`, `rsync -a --delete --exclude=/.git build/site/public/ ../bascule-pages/`, commit et push. Si le dépôt change d'adresse, corriger `site/site.toml`, `site/templates/base.html`, `sourceURL` dans `bascule/ui/ui.go`, `deploiement/installer.sh` et les liens de la documentation.

## Feuille de route

1. Retirer la migration depuis margo (`pkg/migrate`, ses appels dans `cmd/bascule` et `doc/maintenance/mettre-a-jour.md`). Pas avant février 2027 : `www-nllp` et `www-MdC` sont sous bascule depuis le 2 janvier, et les anciens dossiers margo servent encore de secours.
