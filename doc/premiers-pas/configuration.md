# Configuration

La configuration d'un site Bascule se fait dans le fichier `site.toml` à la racine du projet.

## Exemple complet

```toml
title = "Mon Site"
base_url = "https://example.com"
description = "Description du site"
language = "fr"

[build]
output_dir = "public"
external_links_target_blank = true
generate_feed = false
feed_limit = 20

[[block_styles]]
name = "highlight"
label = "Mise en avant"
class = "bloc-highlight"

[[block_styles]]
name = "alerte"
label = "Alerte"
class = "bloc-alerte"

[menu]
max_sections = 6

[medias]
widths = [320, 640, 1024]
max_original_width = 0
thumbnail_width = 150
jpeg_quality = 85
```

## Champs principaux

| Champ | Type | Description |
|-------|------|-------------|
| `title` | string | Titre du site, disponible dans les templates via `site.title` |
| `base_url` | string | URL de base absolue du site (ex : `https://example.com`). Utilisée pour le sitemap et le flux, et disponible via `site.base_url` |
| `description` | string | Description du site, disponible via `site.description` |
| `language` | string | Langue du site (ex : `"fr"`), disponible via `site.language` |

## Section `[build]`

Options de génération du site statique.

| Champ | Type | Défaut | Description |
|-------|------|--------|-------------|
| `output_dir` | string | `"public"` | Répertoire de sortie du build |
| `external_links_target_blank` | bool | `true` | Ajouter `target="_blank" rel="noopener"` aux liens externes |
| `generate_feed` | bool | `false` | Générer un flux Atom (`feed.xml`) |
| `feed_limit` | int | `20` | Nombre maximum d'articles dans le flux |

## Section `[[block_styles]]`

Définit les styles de blocs disponibles dans l'éditeur. Chaque entrée associe un nom (utilisé dans le Markdown) à une classe CSS.

| Champ | Type | Description |
|-------|------|-------------|
| `name` | string | Identifiant utilisé dans le Markdown (`::: name`) |
| `label` | string | Libellé affiché dans l'éditeur |
| `class` | string | Classe CSS appliquée au bloc HTML |

Dans le contenu Markdown, un bloc stylé s'écrit :

```markdown
::: highlight
Texte mis en avant
:::
```

Ce qui produit :

```html
<div class="bloc-highlight">
  <p>Texte mis en avant</p>
</div>
```

La classe CSS correspondante doit être définie dans `css/style.css`.

## Section `[menu]`

| Champ | Type | Défaut | Description |
|-------|------|--------|-------------|
| `max_sections` | int | `0` | Nombre de sections à la racine de `content/` que le menu du site peut afficher (`0` = pas de limite) |

La limite dépend des templates et du CSS du site : c'est à leur auteur de la fixer. L'administration ne propose plus de nouvelle section quand elle est atteinte, et `bascule validate` signale son dépassement. Les sous-sections ne comptent pas.

## Section `[medias]`

Configuration du traitement des images.

| Champ | Type | Défaut | Description |
|-------|------|--------|-------------|
| `widths` | []int | `[320, 640, 1024]` | Largeurs des variantes générées (en pixels) |
| `max_original_width` | int | `0` | Largeur maximale de l'original à l'upload (`0` = pas de limite) |
| `thumbnail_width` | int | `150` | Largeur des miniatures (recadrage carré) |
| `jpeg_quality` | int | `85` | Qualité de compression JPEG (1-100) |

Les variantes sont générées uniquement si l'image originale est plus large que la largeur cible (pas d'agrandissement).

## Section `[snapshots]`

Conservation de l'historique du site.

| Champ | Type | Défaut | Description |
|-------|------|--------|-------------|
| `keep_days` | int | `30` | Durée de conservation des snapshots, en jours (`0` = tout garder) |

Au-delà de cette durée, les snapshots nommés sont conservés, ainsi que le plus récent des anciens : on peut donc toujours retrouver ce qui a été remplacé pendant la période.
