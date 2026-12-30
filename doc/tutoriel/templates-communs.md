# Mettre les templates en commun

Nos trois templates répètent le même squelette. Ajouter un menu demanderait de le copier trois fois, et de penser aux trois à chaque changement.

## Un squelette avec des trous

Fichier `templates/base.html` :

```html
<!DOCTYPE html>
<html lang="{{ site.language }}">
<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>{% block title %}{{ site.title }}{% endblock %}</title>
    <meta name="description" content="{{ site.description }}">
    <link rel="stylesheet" href="/css/style.css">
</head>
<body>
    <header>
        <a href="/">{{ site.title }}</a>
        <nav>
            {% for s in nav.sections %}
            <a href="{{ s.url }}"{% if s.url == section.url %} aria-current="true"{% endif %}>{{ s.title }}</a>
            {% endfor %}
        </nav>
    </header>
    <main>
        {% block content %}{% endblock %}
    </main>
    <footer>{{ site.description }}</footer>
</body>
</html>
```

Un `block` est un emplacement que les autres templates peuvent remplir. `title` a un contenu par défaut, `content` est vide.

Le menu parcourt `nav.sections`, les sections du site triées par `weight`. Une nouvelle section y entrera d'elle-même. La condition repère celle où l'on se trouve : le CSS pourra la souligner, et les lecteurs d'écran l'annoncer. Sur l'accueil, `section` n'existe pas ; un nom inconnu vaut simplement « vide », sans erreur.

## Trois templates allégés

`extends` indique le squelette, et les blocs ce qu'on y met. Fichier `templates/index.html` :

```html
{% extends "base.html" %}

{% block content %}
<h1>{{ site.title }}</h1>
{{ page.content|safe }}
{% endblock %}
```

Fichier `templates/section.html` :

```html
{% extends "base.html" %}

{% block title %}{{ section.title }} — {{ site.title }}{% endblock %}

{% block content %}
<h1>{{ section.title }}</h1>
{{ section.content|safe }}
<ul>
    {% for p in section.pages %}
    <li><a href="{{ p.url }}">{{ p.title }}</a></li>
    {% endfor %}
</ul>
{% endblock %}
```

Fichier `templates/page.html` :

```html
{% extends "base.html" %}

{% block title %}{{ page.title }} — {{ site.title }}{% endblock %}

{% block content %}
<article>
    <h1>{{ page.title }}</h1>
    <p>{{ page.date }}</p>
    {{ page.content|safe }}
</article>
<p><a href="{{ section.url }}">{{ section.title }}</a></p>
{% endblock %}
```

Attention à un piège : dans un template qui commence par `extends`, ce qui est écrit hors d'un `block` n'est pas affiché.

## Le style

Le squelette appelle `/css/style.css`. Tout le dossier `css/` est copié dans `public/`. Fichier `css/style.css` :

```css
body {
    max-width: 42rem;
    margin: 0 auto;
    padding: 1.5rem;
    font: 1.0625rem/1.6 system-ui, sans-serif;
}

header { display: flex; justify-content: space-between; }
nav a[aria-current] { font-weight: bold; }
a { color: #a3340b; }
.infos { color: #666; font-size: 0.9rem; }
```

## Une page « À propos »

Une page doit se trouver dans une section : `content/a-propos.md` serait ignoré. Pour une page seule, on crée une section sans page. Fichier `content/a-propos/_index.md` :

```markdown
+++
title = "À propos"
weight = 30
+++

L'atelier est ouvert le samedi de 14 h à 18 h.
```

```bash
bascule build
```

Elle est dans le menu, à droite du journal, et utilise `section.html` : la liste de ses pages est vide.

Suite : [Des champs, des listes, des thèmes](champs-et-listes.md).
