# Filtres et instructions

## Filtres de Bascule

| Filtre | Effet | Exemple | Résultat |
|--------|-------|---------|----------|
| `static_url` | ajoute le `/` de tête | `"css/style.css"\|static_url` | `/css/style.css` |
| `media_url` | ajoute `/medias/`, sauf si le texte commence par `/` | `"patin.jpg"\|media_url` | `/medias/patin.jpg` |
| `thumb_url` | adresse de la miniature | `"patin.jpg"\|thumb_url` | `/medias/patin-thumb.jpg` |
| `excerpt:n` | début du texte, sans balises, 200 caractères par défaut | `page.content\|excerpt:120` | `Un frein qui…` |
| `reading_time` | temps de lecture, à 200 mots par minute | `page.content\|reading_time` | `3 min` |

`thumb_url` compose un nom sans vérifier le fichier : il n'existe que pour une image JPEG, PNG ou GIF placée directement dans `medias/`. Le nom peut aussi être donné avec son adresse, `/medias/patin.jpg` ; une autre adresse commençant par `/` n'est pas modifiée.

## Filtres utiles de pongo2

| Filtre | Effet |
|--------|-------|
| `safe` | affiche le HTML sans l'échapper |
| `default:"x"` | valeur de remplacement si vide |
| `length` | nombre d'éléments ou de caractères |
| `slice:"2:5"` | partie d'une liste ou d'un texte |
| `join:", "` | réunit une liste |
| `first`, `last` | premier, dernier élément |
| `upper`, `lower`, `capfirst` | casse |
| `truncatechars:n`, `truncatewords:n` | coupe un texte |
| `striptags` | retire les balises |
| `floatformat:2` | nombre de décimales |
| `date:"02/01/2006"` | date TOML sans guillemets, au format de Go |
| `urlencode` | prépare un texte pour une adresse |

La [liste complète](https://github.com/flosch/pongo2) est dans le dépôt de pongo2. Un filtre inconnu est une erreur ; le filtre `replace` de Jinja2, par exemple, n'existe pas.

## Instructions

| Instruction | Rôle |
|-------------|------|
| `{% extends "base.html" %}` | hérite d'une structure |
| `{% block nom %}…{% endblock %}` | emplacement à remplir |
| `{% include "partials/x.html" with p=page %}` | insère un fragment. Ajouter `only` pour ne lui donner que ces variables |
| `{% if %}…{% elif %}…{% else %}…{% endif %}` | condition, avec `and`, `or`, `not`, `in`, `==`, `!=`, `<`, `>` |
| `{% for x in liste %}…{% empty %}…{% endfor %}` | boucle. `reversed` après la liste l'inverse |
| `{% with x=valeur %}…{% endwith %}` | nomme une valeur |
| `{% set x = valeur %}` | la même chose, jusqu'à la fin du bloc |
| `{% now "2006" %}` | date du build, au format de Go |
| `{% verbatim %}…{% endverbatim %}` | texte non interprété |
| `{# … #}` | commentaire |

## Dans une boucle

| Variable | Valeur |
|----------|--------|
| `forloop.Counter` | position, à partir de 1 |
| `forloop.Counter0` | position, à partir de 0 |
| `forloop.First`, `forloop.Last` | vrai au premier, au dernier tour |

## Dates au format de Go

Une date se décrit avec une date modèle, le 2 janvier 2006 à 15 h 04 : `02/01/2006` donne `14/03/2026`, `2006` donne l'année. Les noms de mois sont en anglais.
