+++
title = "Configuration"
weight = 1
+++

## site.toml

Le fichier `site.toml` à la racine du projet contient la configuration principale :

```
title = "Mon Site"
base_url = "https://example.com"
description = "Description du site"
language = "fr"

[build]
output_dir = "public"
```

## Options principales

- `title` — Titre du site, affiché dans la barre de navigation
- `base_url` — URL de base pour la génération des liens absolus
- `description` — Description du site pour les métadonnées
- `language` — Langue du contenu (ex : `fr`, `en`)

## Block styles

Les block styles permettent de définir des blocs de contenu stylisés :

```
[[block_styles]]
name = "note"
label = "Note"
class = "bloc-note"
```
