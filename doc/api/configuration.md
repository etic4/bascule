# API Configuration et activité

Endpoints pour consulter le schéma du site et suivre l'activité.

## Informations du site

```
GET /api/site-info
```

Retourne le schéma complet du site : sections détectées, champs par section, tags collectés.

**Réponse :**

```json
{
  "title": "Mon Site",
  "sections": {
    "blog": {
      "section_fields": [
        { "name": "title", "type": "text", "label": "Titre", "required": true },
        { "name": "weight", "type": "number", "label": "Ordre", "hidden": true }
      ],
      "page_fields": [
        { "name": "title", "type": "text", "label": "Titre", "required": true },
        { "name": "weight", "type": "number", "label": "Ordre", "hidden": true },
        { "name": "draft", "type": "boolean", "label": "Brouillon" },
        { "name": "author", "type": "text" },
        { "name": "date", "type": "date" },
        { "name": "tags", "type": "tags", "options": [
          { "value": "go", "label": "go" },
          { "value": "web", "label": "web" }
        ]}
      ]
    }
  },
  "tags": ["go", "web"]
}
```

Chaque section expose aussi un champ `content_source` (type `select`) injecté automatiquement dans `section_fields` et `page_fields`, dont les options listent les sections/pages disponibles (mécanisme de réutilisation de contenu).

## Journal d'activité

```
GET /api/activity
```

Retourne les 20 dernières modifications faites depuis l'administration, de la plus récente à la plus ancienne.

**Réponse :**

```json
[
  {
    "id": 12,
    "author": "alice",
    "date": "2025-03-15T14:30:00+01:00",
    "message": "Modification blog/article-1.md",
    "files": ["content/blog/article-1.md"]
  }
]
```

Si l'historique du site (`.bascule/snapshots.db`) n'a pas pu être ouvert au démarrage, retourne une erreur 503.
