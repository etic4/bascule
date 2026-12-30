# Présentation du contenu

Le contenu d'un site Bascule est organisé en **sections** et **pages**, écrites en Markdown avec un front matter TOML.

## Modèle de contenu

Le répertoire `content/` contient toute la matière éditoriale du site :

```
content/
├── _index.md              # Page d'accueil
├── blog/                  # Section
│   ├── _index.md          # Métadonnées + intro de la section
│   ├── premier-article.md # Page
│   └── second-article.md  # Page
└── a-propos/              # Section
    └── _index.md
```

- Un **dossier** dans `content/` est une **section**
- Un **fichier `.md`** dans une section est une **page**
- Le fichier `_index.md` contient les métadonnées d'une section (titre, ordre, contenu d'introduction)

## Front matter TOML

Chaque fichier Markdown commence par un bloc de métadonnées entre `+++` :

```markdown
+++
title = "Mon article"
weight = 1
draft = false
+++

Le contenu en Markdown commence ici.
```

Le front matter utilise la syntaxe TOML. Tous les champs sont au même niveau — il n'y a pas de section `[extra]` comme dans d'autres SSG.

## Champs standards

Trois champs ont un comportement spécial dans Bascule :

| Champ | Type | Description |
|-------|------|-------------|
| `title` | string | Titre affiché dans la navigation et les templates |
| `weight` | number | Ordre de tri (croissant : 1 avant 2, 10 avant 20) |
| `draft` | boolean | Si `true`, la page est exclue du build mais reste modifiable dans l'admin |

La référence complète des champs reconnus (`paginate_by`, `content_source`, `tags`, …) est décrite dans [Front matter](frontmatter.md).

## Champs personnalisés

Tout autre champ TOML est automatiquement détecté et disponible dans les templates :

```markdown
+++
title = "Mon article"
weight = 1
author = "Alice"
date = "2025-03-15"
tags = ["go", "web"]
+++
```

Ces champs sont accessibles dans les templates via `page.author`, `page.date`, `page.tags`, etc. Le système de schémas permet de configurer comment ils apparaissent dans l'éditeur.

## Tri et navigation

Les sections et pages sont triées par `weight` croissant. Les sections apparaissent dans la navigation de gauche à droite selon leur poids. Les pages sont listées de haut en bas.

Si le `weight` n'est pas défini, il vaut `0`. Une section peut aussi [trier ses pages par date](sections.md#tri-par-date).
