# Bascule

Générateur de sites statiques avec interface d'administration, en un seul binaire Go. Issu du projet `margo` (`~/dev/PROJETS/margocms`).

## Règles

- **Git : seuls les commits sont autorisés**, atomiques, en français, sous l'identité git de l'utilisateur et sans mention de Claude. **Toujours présenter les changements et attendre la confirmation de l'utilisateur avant de commiter.** Tout le reste (branches, push, merge, rebase, stash, réécriture d'historique) est géré par l'utilisateur.

## Organisation

- `bascule/` : code Go (module `bascule`, binaire `bascule/bascule`)
- `bascule/ui/` : pages de l'administration générées par le serveur (templates, style, scripts, textes), embarquées dans le binaire ; `serve --ui bascule/ui` les relit à chaque page
- `e2e/` : tests e2e et captures d'écran (Playwright, seule dépendance npm)
- `tools/vendor/` : produit `bascule/ui/static/vendor/` (ProseMirror figé) ; `npm ci && npm run build`, seulement pour le mettre à jour
- `doc/` : documentation utilisateur
- `make build` (Go seul), `make test` ; e2e : `make test-e2e`

## Contenu des sites

Un site s'édite aussi à la main. Les règles que suit son contenu (structure, front matter, Markdown) se trouvent donc hors de l'administration, dans `pkg/ssg`, et `bascule validate` (`pkg/validate`) signale les erreurs avec leur correction. L'administration applique les mêmes règles, sans en avoir d'autres.

## Principes de l'administration

- Peu de dépendances : `go build` suffit, sans Node ni npm. Pages en `html/template`, scripts en modules natifs du navigateur, ProseMirror figé dans le dépôt, Echo.
- Formulaires : POST, redirection, GET. Les messages passent par une clé dans l'adresse (`?ok=`), jamais par du texte.

## Feuille de route

1. Migrer vers goldmark v2 : d'abord v1.8.8 et le filtrage des adresses dangereuses, puis des tests de référence du rendu, puis le portage des extensions. Le HTML de `www-nllp` et `www-MdC` doit rester identique.
2. Réécrire la documentation (`doc/`) dans le style d'une explication technique entre pairs, pas de la présentation d'un produit.
3. Créer avec Bascule, dans un autre dépôt, un site qui présente Bascule et contient sa documentation.
4. Migrer les sites `www-nllp` et `www-MdC`, encore sous margo.
