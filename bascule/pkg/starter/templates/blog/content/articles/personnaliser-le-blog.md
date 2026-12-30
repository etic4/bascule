+++
title = "Personnaliser le blog"
weight = 10
date = "2026-01-05"
author = "Camille"
resume = "Quel fichier modifier pour changer le titre, les couleurs ou une page."
image = "dunes.jpg"
tags = ["réglages"]
+++

Le titre et la description du blog sont dans `site.toml`. Les couleurs et les polices sont des variables, en tête de `css/style.css` :

```
:root {
    --encre: #1b2421;
    --accent: #0b6b50;
}
```

## Les templates

Chaque type de page a son fichier dans `templates/`. Un template qui porte le nom d'une section ne sert qu'à elle :

- `index.html` : l'accueil
- `articles.html` : la liste des articles
- `articles-page.html` : un article
- `themes.html` : les articles groupés par thème
- `galerie.html` : la galerie, page par page
- `section.html`, `page.html` : tout le reste

Ces fichiers étendent `base.html` et partagent les fragments de `templates/partials/`.

## Le menu

Il liste les sections, c'est-à-dire les dossiers de `content/`. Supprimer la section « Galerie » la retire du menu ; `galerie.html` ne sert alors plus à rien.
