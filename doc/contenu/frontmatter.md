# Front matter

Le **front matter** est le bloc de métadonnées TOML placé en tête d'un fichier Markdown,
entre deux lignes `+++`. Il décrit un contenu : son titre, son ordre, son état, ainsi que
les champs personnalisés propres au site.

```markdown
+++
title = "Mon article"
weight = 1
draft = false
author = "Alice"
date = "2026-01-01"
tags = ["go", "web"]
+++

Le contenu Markdown commence ici.
```

Le front matter s'applique aux **pages** (`.md`), aux **sections** (`_index.md`) et à la
**page d'accueil** (`content/_index.md`). Il est **optionnel** : sans bloc `+++`, le fichier
est entièrement traité comme du corps Markdown.

Tous les champs sont au même niveau, il n'y a pas de section `[extra]` comme dans d'autres
générateurs. Une table TOML imbriquée est acceptée syntaxiquement mais est traitée comme un
champ texte.

## Champs reconnus par Bascule

Ces champs ont un comportement spécial dans le moteur :

| Champ | Type TOML | S'applique à | Description |
|-------|-----------|--------------|-------------|
| `title` | string | pages, sections, accueil | Titre affiché dans la navigation et les templates. Défaut : nom du fichier (sans `.md`) ou nom du dossier |
| `weight` | nombre entier | pages, sections | Ordre de tri croissant (`1` avant `2`, `10` avant `20`). Défaut : `0` |
| `draft` | booléen | pages | Si `true`, la page est exclue du build statique et du flux, mais reste éditable dans l'administration. Défaut : `false` |
| `paginate_by` | nombre entier | sections | Active la pagination de la section : nombre de pages par page de liste |
| `sort_by` | string | sections | `"date"` range les pages de la plus récente à la plus ancienne, au lieu de suivre `weight` |
| `date` | string ou date | pages | Date de la page (`"2026-06-15"`), utilisée par `sort_by` et par le flux |
| `content_source` | string | pages, sections, accueil | Réutilise le contenu d'une autre page/section (voir ci-dessous) |
| `tags` | tableau de chaînes | pages | Liste de mots-clés, collectée globalement et proposée en auto-complétion dans l'éditeur |

Les autres champs sont des **champs personnalisés** (voir plus bas).

## Champs personnalisés

Tout autre champ TOML à plat est conservé, exposé dans les templates via
`page.<champ>` (ou `section.<champ>`), et affiché dans le formulaire d'administration
selon le type détecté.

```markdown
+++
title = "Recette de cookies"
weight = 3
author = "Alice"
date = "2026-06-15"
tags = ["dessert", "facile"]
image = "cookies.jpg"
+++
```

Dans `page.html` :

```html
<p>Par {{ page.author }}, le {{ page.date }}</p>
{% for tag in page.tags %}
  <span class="tag">{{ tag }}</span>
{% endfor %}
```

Le type de chaque champ est inféré depuis sa valeur (voir [Schémas](schemas.md)) :

| Valeur TOML | Type détecté |
|-------------|--------------|
| `"texte"` | `text` |
| `42` ou `3.14` | `number` |
| `true` / `false` | `boolean` |
| `["a", "b", "c"]` | `tags` |
| clé contenant « date » avec une string | `date` |

Les types `image` (galerie) et `select` (menu déroulant) ne sont pas déduits automatiquement :
il faut les déclarer dans `_schema.toml`. Le rendu (champ texte, sélecteur de date, case à
cocher, galerie d'images, menu déroulant…) et la mise en forme (label, obligatoire, caché,
aide…) se configurent dans un `_schema.toml` — voir [Schémas](schemas.md).

## `paginate_by`

Défini dans le front matter d'une **section**, il découpe la liste des pages en plusieurs
pages numérotées :

```markdown
+++
title = "Blog"
weight = 1
paginate_by = 10
+++
```

Bascule génère alors `/blog/` (10 premiers articles), `/blog/page/2/`, `/blog/page/3/`, etc.
Le template de section reçoit un objet `paginator` (voir [Variables de template](../templates/variables.md)).

## `content_source`

Permet de réutiliser le contenu d'un autre contenu sans le dupliquer. La valeur est un
chemin de contenu :

| Valeur | Cible |
|--------|-------|
| `_index` | page d'accueil (`content/_index.md`) |
| `blog` | section `content/blog/` |
| `blog/mon-article` | page `content/blog/mon-article.md` |

```markdown
+++
title = "Mentions légales"
content_source = "a-propos"
+++
```

Le corps de la page devient alors le contenu HTML de la cible. Dans l'administration, un
contenu lié est affiché en lecture seule avec un avis renvoyant vers sa source. Les chaînes
de `content_source` sont suivies avec détection de cycle ; une cible introuvable produit un
erreur dans `bascule validate` et au build.

## `tags`

Tout champ TOML dont la valeur est un tableau **entièrement composé de chaînes** est inféré
comme de type `tags`. Bascule collecte l'ensemble des valeurs rencontrées dans le contenu pour
les proposer en auto-complétion ; la liste globale est également disponible dans les
templates via `site.tags`.

## Page d'accueil

`content/_index.md` suit les mêmes règles : `title`, les champs personnalisés et
`content_source` y sont reconnus. Son ordre n'est pas régi par `weight` (la page d'accueil
est toujours servie à la racine).
