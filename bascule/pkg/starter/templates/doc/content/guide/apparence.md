+++
title = "Changer l'apparence"
weight = 30
resume = "Les fichiers à modifier pour les couleurs et la structure."
+++

## Couleurs et polices

Elles sont définies une seule fois, en tête de `css/style.css` :

```
:root {
    --encre: #1a2233;
    --accent: #2350b8;
}
```

## Structure des pages

- `templates/base.html` : l'en-tête, le menu et la zone de contenu
- `templates/partials/menu.html` : le menu
- `templates/index.html` : l'accueil
- `templates/section.html` : une section et la liste de ses pages
- `templates/page.html` : une page, son sommaire et ses voisines
- `static/sommaire.js` : la construction du sommaire

Un fichier `templates/guide.html` remplacerait `section.html` pour la seule section `guide`, et `templates/guide-page.html` remplacerait `page.html` pour ses pages.
