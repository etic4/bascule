# `site.toml`

Exemple avec tous les réglages :

```toml
title = "Atelier du Pignon"
base_url = "https://atelier-du-pignon.example"
description = "Réparation de vélos et journal d'atelier"
language = "fr"

[build]
output_dir = "public"
external_links_target_blank = true
generate_feed = false
feed_limit = 20

[menu]
max_sections = 0

[medias]
widths = [320, 640, 1024]
thumbnail_width = 150
max_original_width = 0
jpeg_quality = 85

[snapshots]
keep_days = 30

[[block_styles]]
name = "astuce"
label = "Astuce d'atelier"
class = "bloc-astuce"
```

En TOML, les réglages sans table (`title`, `base_url`…) doivent venir avant la première ligne entre crochets.

## Premier niveau

| Réglage | Défaut | Rôle |
|---------|--------|------|
| `title` | | nom du site |
| `base_url` | | adresse publique, avec `https://`, pour le sitemap et le flux. Si elle contient un sous-dossier, il est ajouté aux liens du site : voir [Héberger les fichiers](../mise-en-ligne/hebergement-statique.md#dans-un-sous-dossier-du-domaine). Un domaine accentué s'écrit sous sa forme technique, `xn--…` |
| `description` | | description du site |
| `language` | `"fr"` | langue du contenu, transmise aux templates |

## `[build]`

| Réglage | Défaut | Rôle |
|---------|--------|------|
| `output_dir` | `"public"` | dossier du site construit. Refusé s'il contient les sources ou s'y trouve |
| `external_links_target_blank` | `true` | ouvre les liens `http://` et `https://` des textes dans un nouvel onglet |
| `generate_feed` | `false` | produit `feed.xml` |
| `feed_limit` | `20` | nombre de pages dans le flux |

## `[menu]`

| Réglage | Défaut | Rôle |
|---------|--------|------|
| `max_sections` | `0` | nombre de sections de premier niveau que le menu supporte ; `0` pour ne pas limiter |

## `[medias]`

| Réglage | Défaut | Rôle |
|---------|--------|------|
| `widths` | `[320, 640, 1024]` | largeurs des copies réduites, en pixels |
| `thumbnail_width` | `150` | côté de la miniature carrée |
| `max_original_width` | `0` | largeur au-delà de laquelle une image importée est réduite ; `0` pour ne pas réduire |
| `jpeg_quality` | `85` | qualité des JPEG produits, de 1 à 100 |

## `[snapshots]`

| Réglage | Défaut | Rôle |
|---------|--------|------|
| `keep_days` | `30` | durée de conservation, en jours ; `0` pour tout garder |

## `[[block_styles]]`

Une table par bloc, avec doubles crochets.

| Réglage | Rôle |
|---------|------|
| `name` | nom dans les textes, sans espace. `callout` est réservé |
| `label` | nom affiché dans l'éditeur |
| `class` | classe CSS du `<div>` produit |
