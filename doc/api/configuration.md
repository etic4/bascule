# API Configuration

Endpoint pour consulter le schéma du site.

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
