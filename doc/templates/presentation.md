# Présentation des templates

Les templates Bascule utilisent le moteur pongo2, compatible avec la syntaxe Jinja2/Django. Ils définissent la structure HTML du site généré.

## Moteur de templates

pongo2 offre une syntaxe familière :

- `{{ variable }}` — Afficher une valeur
- `{% tag %}` — Exécuter une instruction (boucle, condition, héritage)
- `{# commentaire #}` — Commentaire ignoré

## Répertoire des templates

Les templates sont dans le dossier `templates/` à la racine du projet :

```
templates/
├── base.html       # Layout principal
├── index.html      # Page d'accueil
├── section.html    # Page de section (liste de pages)
├── page.html       # Page individuelle
└── partials/       # Fragments réutilisables (optionnel)
    ├── nav.html
    └── footer.html
```

Quatre templates sont attendus par Bascule :

| Template | Rôle |
|----------|------|
| `base.html` | Layout de base, définit les blocs à surcharger |
| `index.html` | Page d'accueil du site |
| `section.html` | Affichage d'une section et liste de ses pages |
| `page.html` | Affichage d'une page individuelle |

## Syntaxe de base

### Affichage de variables

```html
<h1>{{ site.title }}</h1>
<p>{{ page.content | safe }}</p>
```

Le filtre `safe` est nécessaire pour afficher du HTML rendu (le contenu Markdown converti).

### Conditions

```html
{% if page.draft %}
  <span class="badge">Brouillon</span>
{% endif %}
```

### Boucles

```html
{% for page in section.pages %}
  <article>
    <h2><a href="{{ page.url }}">{{ page.title }}</a></h2>
  </article>
{% endfor %}
```

### Includes

```html
{% include "partials/nav.html" %}
```

Le fichier inclus a accès aux mêmes variables que le template parent.
