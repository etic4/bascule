# Bascule

Générateur de sites statiques avec interface d'administration, en un seul binaire Go. Issu du projet `margo` (`~/dev/PROJETS/margocms`).

## Règles

- **Git : seuls les commits sont autorisés**, atomiques, en français, sous l'identité git de l'utilisateur et sans mention de Claude. **Toujours présenter les changements et attendre la confirmation de l'utilisateur avant de commiter.** Tout le reste (branches, push, merge, rebase, stash, réécriture d'historique) est géré par l'utilisateur.

## Organisation

- `bascule/` : code Go (module `bascule`, binaire `bascule/bascule`)
- `bascule/ui/` : pages de l'administration générées par le serveur (templates, style, scripts, textes), embarquées dans le binaire ; `serve --ui bascule/ui` les relit à chaque page
- `admin/` : interface d'administration actuelle (Svelte 5, ProseMirror), en cours de remplacement ; tests e2e dans `admin/e2e/`
- `tools/vendor/` : produit `bascule/ui/static/vendor/` (ProseMirror figé) ; `npm ci && npm run build`, seulement pour le mettre à jour
- `doc/` : documentation utilisateur
- `make build`, `make test` ; e2e : `cd admin && npm run test:e2e`

## Feuille de route

Remplacer la SPA Svelte de `admin/` par des pages générées par le serveur (`html/template`), pour que `go build` suffise, sans Node ni npm. ProseMirror est gardé, figé dans le dépôt ; Echo est gardé. Écran par écran, Bascule restant utilisable à chaque commit.

1. Compléter les tests e2e et prendre des captures de référence de l'interface actuelle.
2. Session par cookie.
3. Socle : templates, traductions, thèmes, barre latérale.
4. Écrans simples : connexion, comptes, préférences, activité, historique. L'administration n'est plus ouverte à tous tant qu'aucun compte n'existe.
5. Contenu et médias.
6. Éditeur.
7. Supprimer la SPA et les routes de l'API devenues inutiles (seule la SPA s'en sert).

L'apparence générale et les comportements actuels sont conservés, défauts compris : noter les défauts dans `admin/DEFAUTS.md`, ne pas les corriger. Exception : ceux qui abîment le contenu du site (ordre des sections et des pages, retrait des tags) sont corrigés en réécrivant l'écran. La migration des sites margo vient après.
