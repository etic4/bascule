# Faire des liens

## Vers une page du site

```markdown
Voir [régler ses freins](@/journal/regler-ses-freins) ou [tout le journal](@/journal).
```

`@/` désigne `content/`. On écrit ensuite le chemin du fichier, sans `.md`, et sans `_index` pour une section. L'accueil est `@/`.

`bascule validate` vérifie que la cible existe et qu'elle est publiée :

```
content/journal/crevaison.md:9 : erreur : lien cassé : @/journal/regler-ses-frein
    → écrire @/journal/regler-ses-freins
```

Un lien écrit `/journal/regler-ses-freins/` fonctionne aussi. Un lien relatif vers un fichier, comme `regler-ses-freins.md`, ne fonctionne pas.

## Vers un titre

Chaque titre reçoit un identifiant tiré de son texte, en minuscules et sans accents : `## Été à la plage` donne `ete-a-la-plage`. Si deux titres sont identiques, le deuxième reçoit un numéro, `ete-a-la-plage-1`.

```markdown
[Plus bas](#ete-a-la-plage), ou [dans une autre page](/journal/vacances/#ete-a-la-plage).
```

La notation `@/` ne permet pas d'ajouter `#titre` : pour une autre page, écrivez l'adresse complète, comme ci-dessus.

Changer un titre change son identifiant, donc casse les liens qui y mènent. L'éditeur de l'administration corrige ceux de la même page ; les autres sont à reprendre.

## Vers un autre site

```markdown
[La Heureuse Cyclette](https://example.org)
```

Ces liens s'ouvrent dans un nouvel onglet, sauf avec `external_links_target_blank = false` dans [`site.toml`](../reference/site-toml.md). Bascule ne vérifie pas qu'ils répondent encore : utilisez un outil comme [lychee](https://lychee.cli.rs) sur `public/`.

Les adresses qui pourraient exécuter un script (`javascript:`, `data:`, etc.) sont vidées.
