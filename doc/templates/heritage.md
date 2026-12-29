# Héritage de templates

L'héritage permet de définir un layout de base et de le spécialiser pour chaque type de page.

## Principe

Le template `base.html` définit la structure HTML commune et des **blocs** que les templates enfants peuvent surcharger :

### base.html

```html
<!DOCTYPE html>
<html lang="{{ site.language }}">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{% block title %}{{ site.title }}{% endblock %}</title>
    <link rel="stylesheet" href="{{ "css/style.css" | static_url }}">
</head>
<body>
    {% include "partials/nav.html" %}
    <main>
        {% block content %}{% endblock %}
    </main>
    <footer>
        <p>{{ site.title }} — Propulsé par Bascule</p>
    </footer>
</body>
</html>
```

### page.html

```html
{% extends "base.html" %}

{% block title %}{{ page.title }} — {{ site.title }}{% endblock %}

{% block content %}
<article>
    <h1>{{ page.title }}</h1>
    <div class="content">
        {{ page.content | safe }}
    </div>
</article>
{% endblock %}
```

## Résolution des templates

Bascule choisit automatiquement le bon template pour chaque contenu, avec un mécanisme de fallback.

### Templates de section

Pour rendre la section `blog/`, Bascule cherche dans cet ordre :

1. `templates/blog.html` — template spécifique à la section
2. `templates/section.html` — template par défaut

### Templates de page

Pour rendre une page dans `blog/`, Bascule cherche :

1. `templates/blog-page.html` — template de page spécifique à la section
2. `templates/page.html` — template par défaut

### Exemple

Avec cette structure de templates :

```
templates/
├── base.html
├── index.html
├── section.html       # Utilisé pour toutes les sections par défaut
├── page.html          # Utilisé pour toutes les pages par défaut
├── blog.html          # Utilisé uniquement pour la section blog
└── blog-page.html     # Utilisé pour les pages dans blog/
```

- La section `a-propos/` utilise `section.html`
- La section `blog/` utilise `blog.html`
- Les pages dans `a-propos/` utilisent `page.html`
- Les pages dans `blog/` utilisent `blog-page.html`

## Variables disponibles par template

| Template | Variables |
|----------|-----------|
| `index.html` | `site`, `nav`, `page` (contenu de `content/_index.md`) |
| `section.html` | `site`, `nav`, `section` |
| `page.html` | `site`, `nav`, `page`, `section` |

Avec pagination, le template de section reçoit aussi `paginator`.
