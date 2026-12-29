# Pages

Une page est un fichier Markdown (`.md`) dans un dossier de section. C'est l'unité de contenu de base d'un site Bascule.

## Créer une page

Ajouter un fichier `.md` dans un dossier de section :

```
content/
└── blog/
    ├── _index.md
    └── mon-article.md
```

```markdown
+++
title = "Mon premier article"
weight = 1
+++

Ceci est le contenu de mon article en **Markdown**.
```

## Front matter de page

Les champs standards :

| Champ | Type | Défaut | Description |
|-------|------|--------|-------------|
| `title` | string | _(nom du fichier)_ | Titre de la page |
| `weight` | number | `0` | Ordre de tri dans la section |
| `draft` | boolean | `false` | Exclure du build si `true` |

Voir [Front matter](frontmatter.md) pour la référence complète des champs.

## Champs personnalisés

Tout champ TOML supplémentaire est automatiquement détecté et rendu disponible dans les templates :

```markdown
+++
title = "Recette de cookies"
weight = 3
author = "Alice"
date = "2025-06-15"
tags = ["dessert", "facile"]
image = "cookies.jpg"
+++
```

Dans le template `page.html` :

```html
<p>Par {{ page.author }}, le {{ page.date }}</p>
{% for tag in page.tags %}
  <span class="tag">{{ tag }}</span>
{% endfor %}
```

## URL des pages

L'URL est dérivée du nom de fichier (sans `.md`) :

| Fichier | URL |
|---------|-----|
| `content/blog/mon-article.md` | `/blog/mon-article/` |
| `content/docs/guide/installation.md` | `/docs/guide/installation/` |

Les URLs se terminent toujours par `/`. Le build génère un dossier avec un `index.html` à l'intérieur (pretty URLs).

## Brouillons

Une page avec `draft = true` est exclue du build statique. Elle n'apparaît pas dans le site généré ni dans le flux RSS.

En revanche, elle reste visible et modifiable dans l'interface d'administration. C'est utile pour préparer du contenu sans le publier immédiatement.

```markdown
+++
title = "Article en cours de rédaction"
draft = true
+++

Ce contenu n'est pas encore publié.
```

## Contenu Markdown

Le corps de la page (après le front matter) est du Markdown standard enrichi par les extensions Bascule : blocs stylés, surlignage, soulignement, attributs d'image, liens internes. Voir la page [Markdown](markdown.md) pour le détail des extensions.
