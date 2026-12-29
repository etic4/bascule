# Médias

Bascule gère les images du site : upload, redimensionnement automatique, génération de miniatures et de variantes pour le responsive.

## Upload

Les images sont uploadées via l'interface d'administration et stockées dans le répertoire `medias/` du projet. Les formats supportés sont JPEG et PNG.

L'upload écrit également l'original, ses variantes et sa miniature dans `public/medias/`. Le build copie le contenu de `medias/` dans `public/medias/` et y génère les variantes et miniatures ; celles déjà publiées sont réutilisées tant que l'image et `site.toml` n'ont pas changé.

## Traitement automatique

À l'upload, après chaque édition d'image et au build, Bascule génère automatiquement :

- **Des variantes redimensionnées** — par défaut aux largeurs 320, 640 et 1024 pixels
- **Une miniature carrée** — par défaut 150×150 pixels, recadrée au centre

Les variantes ne sont créées que si l'image originale est plus large que la largeur cible (pas d'agrandissement). Seules les images placées directement dans `medias/` sont traitées, pas celles de ses sous-dossiers.

Un fichier de `medias/` qui porte déjà le nom d'une variante est conservé tel quel.

### Nommage des fichiers

Pour une image `photo.jpg` :

| Fichier | Description |
|---------|-------------|
| `photo.jpg` | Original |
| `photo-320w.jpg` | Variante 320px |
| `photo-640w.jpg` | Variante 640px |
| `photo-1024w.jpg` | Variante 1024px |
| `photo-thumb.jpg` | Miniature 150×150px |

## Configuration

Les paramètres de traitement sont définis dans `site.toml` :

```toml
[medias]
widths = [320, 640, 1024]
max_original_width = 0
thumbnail_width = 150
jpeg_quality = 85
```

| Champ | Défaut | Description |
|-------|--------|-------------|
| `widths` | `[320, 640, 1024]` | Largeurs des variantes (en pixels) |
| `max_original_width` | `0` | Réduire l'original à cette largeur à l'upload (`0` = pas de limite) |
| `thumbnail_width` | `150` | Largeur et hauteur de la miniature carrée |
| `jpeg_quality` | `85` | Qualité de compression JPEG (1-100) |

## Utilisation dans les templates

Trois filtres pongo2 sont disponibles pour les médias :

### `media_url`

Retourne l'URL d'un fichier média :

```html
<img src="{{ "photo.jpg" | media_url }}" alt="Ma photo">
```

Produit : `<img src="/medias/photo.jpg" alt="Ma photo">`

### `thumb_url`

Retourne l'URL de la miniature :

```html
<img src="{{ "photo.jpg" | thumb_url }}" alt="Miniature">
```

Produit : `<img src="/medias/photo-thumb.jpg" alt="Miniature">`

### Images responsive avec srcset

Pour servir la bonne taille d'image selon l'écran, utiliser les variantes dans un attribut `srcset` :

```html
<img src="{{ "photo.jpg" | media_url }}"
     srcset="/medias/photo-320w.jpg 320w,
             /medias/photo-640w.jpg 640w,
             /medias/photo-1024w.jpg 1024w"
     sizes="(max-width: 640px) 100vw, 640px"
     alt="Photo responsive">
```

## Édition d'images

L'interface d'administration permet de modifier les images après upload :

- **Recadrage** — Sélection d'une zone de l'image
- **Redimensionnement** — Changement de dimensions
- **Rotation** — 90°, 180° ou 270°
- **Retournement** — Horizontal ou vertical
- **Ajustements** — Luminosité, contraste, saturation

Après édition, les variantes et la miniature sont regénérées automatiquement.
