+++
title = "Organiser le contenu"
weight = 10
resume = "Comment les dossiers deviennent le menu."
+++

Le menu de gauche reproduit le dossier `content/`. Un dossier est une section, un fichier Markdown est une page.

```
content/
├── _index.md             l'accueil
├── guide/
│   ├── _index.md         la section « Guide »
│   └── organisation.md   cette page
└── reference/
    ├── _index.md
    ├── configuration.md
    └── templates/        une sous-section
```

## Ordre

Les pages d'une section sont triées par leur champ `weight`, du plus petit au plus grand. Dans l'administration, on les déplace à la souris dans la barre latérale. Les liens « Page précédente » et « Page suivante » suivent cet ordre.

## Sous-sections

Le menu affiche les sections et un niveau de sous-sections. Pour en afficher davantage, complétez `templates/partials/menu.html`.

## Brouillons

Une page dont le champ `draft` vaut `true` n'est pas publiée. Elle reste modifiable et son aperçu fonctionne.
