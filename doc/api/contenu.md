# API Contenu

Endpoints pour lire, écrire et organiser le contenu du site.

## Lister le contenu

```
GET /api/content
```

Retourne l'arbre complet du contenu : sections, sous-sections et pages. La réponse est un tableau de nœuds ; si `content/_index.md` existe, un nœud de page d'accueil (`name: "_index"`) est ajouté en tête.

**Réponse :**

```json
[
  {
    "name": "blog",
    "path": "blog/",
    "is_section": true,
    "title": "Blog",
    "weight": 1,
    "draft": false,
    "children": [
      {
        "name": "article-1",
        "path": "blog/article-1.md",
        "is_section": false,
        "title": "Premier article",
        "weight": 1,
        "draft": false,
        "children": []
      }
    ]
  }
]
```

## Lire un fichier

```
GET /api/content/read?path=blog/article-1.md
```

| Paramètre | Description |
|-----------|-------------|
| `path` | Chemin relatif dans `content/` |

**Réponse :**

```json
{
  "front_matter": {
    "title": "Premier article",
    "weight": 1,
    "author": "Alice"
  },
  "body": "Contenu en **Markdown**.",
  "hash": "e3b0c44298fc1c149afbf4c8996fb924..."
}
```

## Écrire un fichier

```
POST /api/content/write
```

**Corps :**

```json
{
  "path": "blog/article-1.md",
  "front_matter": {
    "title": "Premier article (modifié)",
    "weight": 1
  },
  "body": "Nouveau contenu.",
  "expected_hash": "e3b0c44298fc1c149afbf4c8996fb924..."
}
```

Le champ `expected_hash` est optionnel : s'il est fourni et diffère du hash courant du fichier, l'écriture est refusée avec un `409 Conflict` (protection contre les modifications concurrentes).

**Réponse :**

```json
{
  "status": "ok",
  "hash": "9f86d081884c7d659a2feaa0c55ad015..."
}
```

Si le projet est un dépôt Git, la modification est automatiquement commitée et poussée.

## Créer une section

```
POST /api/content/section
```

**Corps :**

```json
{
  "slug": "projets",
  "title": "Nos projets",
  "weight": 1,
  "parent": ""
}
```

| Champ | Description |
|-------|-------------|
| `slug` | Slug du dossier (utilisé dans l'URL) |
| `title` | Titre de la section |
| `weight` | Ordre de tri |
| `parent` | Section parente (vide pour une section racine ; non vide pour une sous-section) |

Crée le dossier et un `_index.md` avec le titre.

## Créer une page

```
POST /api/content/page
```

**Corps :**

```json
{
  "section": "blog",
  "slug": "nouvel-article",
  "title": "Nouvel article",
  "weight": 1
}
```

Crée le fichier Markdown avec un front matter minimal (title, weight).

## Vérifier un slug

```
GET /api/content/check-slug?section=blog&slug=nouvel-article
```

Vérifie si le slug est déjà utilisé (page ou sous-section existante dans la section).

**Réponse :**

```json
{
  "exists": false
}
```

## Supprimer du contenu

```
DELETE /api/content/blog/article-1
```

Supprime le fichier ou le dossier correspondant dans `content/`.
