# Bascule

Générateur de sites statiques avec interface d'administration, en un seul binaire Go. Issu du projet `margo` (`~/dev/PROJETS/margocms`).

## Règles

- **Git : ne lancer aucune commande git sur ce dépôt.** L'utilisateur s'en occupe pour toute la durée du projet. En fin d'étape, signaler que c'est un bon moment pour commiter. (Les tests qui créent des dépôts temporaires ne sont pas concernés.)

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

Reporté à un projet ultérieur : remplacer la SPA par du HTML généré par le serveur.
