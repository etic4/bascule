# Régler le site

Les réglages sont dans `site.toml`. La liste complète est dans la [référence](../reference/site-toml.md) ; voici ce qui mérite réflexion au départ.

## À remplir tout de suite

```toml
title = "Atelier du Pignon"
base_url = "https://atelier-du-pignon.example"
description = "Réparation de vélos et journal d'atelier"
language = "fr"
```

`base_url` sert à produire les adresses complètes de `sitemap.xml` et de `feed.xml`. Si l'adresse définitive n'est pas connue, laissez `https://example.com` : le reste du site fonctionne sans elle. Un sous-dossier, comme dans `https://moi.github.io/atelier`, compte en revanche : le build l'ajoute à tous les liens.

Ces liens ont une conséquence : le site doit se trouver à la racine d'un domaine ou d'un sous-domaine. `https://blog.example.com/` convient, pas `https://example.com/blog/`.

## À décider avec les templates

**Le nombre de sections du menu.** Un menu horizontal finit par déborder. Si l'administration est confiée à quelqu'un d'autre, fixez la limite que votre CSS supporte :

```toml
[menu]
max_sections = 6
```

Au-delà, l'administration ne propose plus de créer de section, et `validate` signale une erreur.

**La taille des images.** Les miniatures sont des carrés de 150 pixels. Si vos templates les affichent en plus grand, augmentez cette valeur plutôt que d'étirer l'image :

```toml
[medias]
thumbnail_width = 480
```

**Les blocs du texte.** Ce que l'éditeur pourra insérer en plus du Markdown ordinaire : voir [Le style](../templates/style.md).

## À savoir

- Les liens vers d'autres sites s'ouvrent dans un nouvel onglet. Pour l'éviter : `external_links_target_blank = false`, dans `[build]`.
- `language` ne traduit rien. La valeur est mise à la disposition des templates, pour `<html lang="…">`.
- Un réglage mal orthographié n'a pas d'effet, mais `bascule validate` le signale et propose le nom correct.
- Un champ inventé dans `site.toml` n'est pas transmis aux templates. Pour un numéro de téléphone affiché partout, utilisez un champ de l'accueil ou écrivez-le dans `base.html`.
