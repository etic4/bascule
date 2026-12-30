+++
title = "Écrire une page"
weight = 20
resume = "Titres, liens, encadrés et code."
+++

Une page s'écrit dans l'éditeur de l'administration, ou directement en Markdown. Son titre vient du champ `title` ; dans le texte, commencez au deuxième niveau de titre.

## Titres

Chaque titre reçoit un identifiant tiré de son texte. Le sommaire de droite réunit ceux de niveaux 2 et 3.

### Un titre de niveau 3

Il apparaît en retrait dans le sommaire.

## Liens

Un lien interne commence par `@/`, suivi du chemin du fichier sans `.md` : `[Configuration](@/reference/configuration)` donne [Configuration](@/reference/configuration). La publication signale ceux dont la cible n'existe pas.

## Encadrés

:::callout bg=#e8eefb border=#2350b8
**Note.** Une précision utile, qu'on peut sauter à la première lecture.
:::

:::callout bg=#e6f4ec border=#17693c
**Astuce.** Un raccourci ou une meilleure façon de faire.
:::

:::callout bg=#fdf0d9 border=#b86e00
**Attention.** Ce qu'il faut savoir avant de lancer une commande.
:::

L'éditeur les ajoute et règle leurs couleurs. Le premier s'écrit ainsi :

```
:::callout bg=#e8eefb border=#2350b8
**Note.** Une précision utile, qu'on peut sauter à la première lecture.
:::
```

## Texte et code

- `**gras**` donne **gras** ;
- `*italique*` donne *italique* ;
- `==surligné==` donne ==surligné== ;
- `++souligné++` donne ++souligné++.

Le code placé entre deux lignes de trois accents graves garde sa mise en page :

```
bascule build --root mon-site
```
