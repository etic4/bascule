# Choisir un point de départ

## Partir d'un exemple

```bash
bascule init --template blog mon-site
```

| Exemple | Ce qu'il contient | À choisir pour |
|---------|-------------------|----------------|
| `minimal` | un accueil, deux sections, quatre templates courts, aucune image | un site aux templates écrits sur mesure ; c'est le choix par défaut |
| `blog` | articles datés, cartes avec images, thèmes, galerie paginée, flux Atom | un blog, un portfolio, un site d'actualités |
| `doc` | menu latéral avec sous-sections, sommaire, pages précédente et suivante | une documentation, un manuel |

Ce ne sont pas des thèmes, au sens de Hugo ou de Zola : `init` copie les fichiers, et le lien avec l'exemple s'arrête là. Vous modifiez `templates/` et `css/` directement, et une nouvelle version de Bascule n'y touchera pas.

`init` crée le dossier, ou accepte un dossier existant s'il est vide. Il refuse tous les autres, même s'ils ne contiennent qu'un fichier caché ou un `.git/` : lancez `git init` après.

Pour adapter un exemple, dans l'ordre : `site.toml`, puis le contenu de `content/`, puis les couleurs en tête de `css/style.css`, puis les templates. Supprimez les sections inutiles avec le template qui porte leur nom.

## Partir de zéro

Il faut au minimum `site.toml`, `content/` avec une section, `templates/index.html` et `templates/section.html`, plus `templates/page.html` dès qu'il y a une page. Le [tutoriel](../tutoriel/README.md) construit un site ainsi.

## Venir d'un autre générateur

Il n'y a pas d'importation automatique. Le Markdown se reprend presque tel quel ; les templates sont à réécrire. Comptez surtout du travail sur les points suivants.

| Élément | À faire |
|---------|---------|
| Champs en YAML, entre `---` | les convertir en TOML, entre `+++` |
| `[extra]` (Zola), `params` (Hugo) | remonter les champs au premier niveau |
| `_posts/2026-03-14-titre.md` (Jekyll) | renommer en `titre.md` et mettre la date dans `date` |
| Pages à la racine de `content/` | les transformer en sections sans page |
| Dossier par page, avec ses images (*page bundles* de Hugo) | un fichier `.md` par page, les images dans `medias/` |
| `{{< figure >}}` et autres shortcodes | une image Markdown avec attributs, ou un [bloc](../contenu/markdown.md) |
| Taxonomies | le champ `tags` et une [page de thèmes](../contenu/listes.md) |
| HTML dans le Markdown | le remplacer par du Markdown ou des blocs : Bascule le retire |
| `@/section/page.md` (Zola) | `@/section/page`, sans l'extension |
| Notes de bas de page, listes de tâches, texte barré | à réécrire : ces extensions ne sont pas prises en charge |

Une méthode qui marche bien : partir de `init --template minimal`, copier une seule section de l'ancien site, lancer `bascule validate` et corriger jusqu'au silence. Les erreurs des sections suivantes seront les mêmes, donc faciles à traiter d'un coup. `validate` reconnaît par exemple un front matter en `---`, un lien vers un fichier `.md` et le HTML retiré.

Si les adresses changent par rapport à l'ancien site, prévoyez des redirections : voir [Déplacer du contenu](../faire-evoluer/deplacer.md).
