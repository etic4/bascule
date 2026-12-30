+++
title = "Filtres"
weight = 20
resume = "Ceux que Bascule ajoute à pongo2."
+++

- `excerpt:150` : les 150 premiers caractères du texte, sans mise en forme
- `reading_time` : la durée de lecture, par exemple « 3 min »
- `static_url` : l'adresse d'un fichier du site
- `media_url` : l'adresse d'une image de la page Médias
- `thumb_url` : l'adresse de sa miniature carrée

Un filtre s'applique avec une barre verticale :

```
{{ page.content|excerpt:150 }}
```

:::callout bg=#fdf0d9 border=#b86e00
**Attention.** `content` contient du HTML. Affichez-le avec le filtre `safe`, sinon ses balises apparaissent dans la page.
:::
