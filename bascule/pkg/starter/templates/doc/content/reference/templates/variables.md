+++
title = "Variables"
weight = 10
resume = "Ce que chaque template reçoit."
+++

- `site` (partout) : `title`, `description`, `language`, `base_url`, `tags`
- `nav.sections` (partout) : toutes les sections, avec leurs pages
- `section` (sections et pages) : la section courante
- `page` (pages et accueil) : la page courante
- `paginator` (sections) : la page de liste, si la section définit `paginate_by`

## Pages et sections

Une page a un `title`, une `url` et un `content`. Une section a aussi `pages` et `subsections`.

```
{% for p in section.pages %}
<a href="{{ p.url }}">{{ p.title }}</a>
{% endfor %}
```

## Champs ajoutés

Tout champ écrit en tête d'un fichier est disponible sous son nom. Ce site ajoute `resume`, que les listes affichent avec `{{ p.resume }}`. Le fichier `_schema.toml` d'une section décrit comment l'administration présente ses champs.
