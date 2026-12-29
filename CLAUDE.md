# Bascule

Générateur de sites statiques avec interface d'administration, en un seul binaire Go. Issu du projet `margo` (`~/dev/PROJETS/margocms`).

## Règles

- **Git : seuls les commits sont autorisés**, atomiques, en français, sous l'identité git de l'utilisateur et sans mention de Claude. **Toujours présenter les changements et attendre la confirmation de l'utilisateur avant de commiter.** Tout le reste (branches, push, merge, rebase, stash, réécriture d'historique) est géré par l'utilisateur.

## Organisation

- `bascule/` : code Go (module `bascule`, binaire `bascule/bascule`)
- `admin/` : interface d'administration (Svelte 5, ProseMirror) ; tests e2e dans `admin/e2e/`
- `doc/` : documentation utilisateur
- `make build`, `make test` ; e2e : `cd admin && npm run test:e2e`

## Feuille de route

1. Renommage margo → bascule, avec migration automatique des sites existants au lancement.
2. Compléter les tests Go de l'administration et corriger les bugs repérés.
3. Remplacer git par des snapshots dans une base SQLite (différés après modification, ou sur demande).
4. Supprimer l'aperçu du site entier ; garder et améliorer l'aperçu par page.

Reporté à un projet ultérieur : remplacer la SPA par du HTML généré par le serveur. À faire à cette occasion : ne plus laisser l'administration ouverte à tous tant qu'aucun compte n'existe.
