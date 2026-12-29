# Sections

Une section correspond à un dossier dans `content/`. Elle regroupe des pages liées par un thème commun et apparaît dans la navigation du site.

## Créer une section

Créer un dossier dans `content/` avec un fichier `_index.md` :

```
content/
└── blog/
    └── _index.md
```

Le fichier `_index.md` contient le front matter de la section :

```markdown
+++
title = "Blog"
weight = 1
+++

Bienvenue sur notre blog. Retrouvez ici nos derniers articles.
```

Le contenu Markdown après le front matter est le texte d'introduction de la section. Il est rendu en HTML et disponible dans les templates via `section.content`.

## Front matter de section

| Champ | Type | Description |
|-------|------|-------------|
| `title` | string | Titre de la section |
| `weight` | number | Ordre dans la navigation (croissant) |
| `paginate_by` | number | Nombre de pages par page paginée (optionnel) |

D'autres champs personnalisés peuvent être ajoutés librement. Voir [Front matter](frontmatter.md) pour la référence complète des champs.

## URL des sections

L'URL d'une section est dérivée du nom de son dossier :

| Dossier | URL |
|---------|-----|
| `content/blog/` | `/blog/` |
| `content/a-propos/` | `/a-propos/` |
| `content/nos-services/` | `/nos-services/` |

## Sous-sections

Les sections peuvent contenir des sous-sections (dossiers imbriqués) :

```
content/
└── docs/
    ├── _index.md
    ├── guide/
    │   ├── _index.md
    │   └── installation.md
    └── reference/
        ├── _index.md
        └── configuration.md
```

Les sous-sections sont accessibles dans les templates via `section.subsections` et apparaissent dans la navigation avec leurs pages.

L'URL est construite par concaténation : `content/docs/guide/installation.md` donne `/docs/guide/installation/`.

## Pagination

Pour paginer les pages d'une section, ajouter `paginate_by` dans le front matter :

```markdown
+++
title = "Blog"
weight = 1
paginate_by = 10
+++
```

Bascule génère alors des pages numérotées :

- `/blog/` — première page (10 premiers articles)
- `/blog/page/2/` — deuxième page
- `/blog/page/3/` — etc.

Le template de section reçoit un objet `paginator` avec les données de pagination (voir la documentation des templates).
