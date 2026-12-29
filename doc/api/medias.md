# API Médias

Endpoints pour gérer les images du site.

## Lister les médias

```
GET /api/medias
```

Retourne la liste de toutes les images dans `medias/`.

**Réponse :**

```json
[
  {
    "name": "photo.jpg",
    "path": "medias/photo.jpg",
    "url": "/medias/photo.jpg",
    "width": 2000,
    "height": 1500
  }
]
```

## Uploader une image

```
POST /api/medias
Content-Type: multipart/form-data
```

| Champ | Description |
|-------|-------------|
| `file` | Fichier image (JPEG ou PNG) |

L'image est sauvegardée dans `medias/`, réduite si `max_original_width` est configuré, puis les variantes et la miniature sont générées.

**Réponse :**

```json
{
  "name": "photo.jpg",
  "path": "medias/photo.jpg",
  "url": "/medias/photo.jpg",
  "width": 2000,
  "height": 1500,
  "variants": {
    "320": "/medias/photo-320w.jpg",
    "640": "/medias/photo-640w.jpg",
    "1024": "/medias/photo-1024w.jpg"
  },
  "thumbnail": "/medias/photo-thumb.jpg"
}
```

## Éditer une image

```
POST /api/medias/:filename/edit
```

Applique des transformations à une image existante.

**Corps :**

```json
{
  "crop": { "x": 100, "y": 50, "width": 800, "height": 600 },
  "resize": { "width": 1200, "height": 0 },
  "rotate": 90,
  "flip_h": false,
  "flip_v": false,
  "brightness": 10,
  "contrast": 5,
  "saturation": 0,
  "save_as": "photo-editee.jpg"
}
```

Tous les champs sont optionnels. Les opérations sont appliquées dans l'ordre : recadrage, redimensionnement, rotation, retournement, ajustements.

Si `save_as` est spécifié, le résultat est enregistré sous un nouveau nom. Sinon, l'original est remplacé.

Les variantes et la miniature sont regénérées automatiquement.

## Supprimer une image

```
DELETE /api/medias/:filename
```

Supprime l'image originale dans `medias/`.
