# Héritage et fragments

Deux mécanismes évitent de se répéter. L'héritage sert à la structure de la page, les fragments aux morceaux qu'on retrouve à plusieurs endroits.

## L'héritage

`base.html` contient la structure et des emplacements nommés :

```html
<title>{% block title %}{{ site.title }}{% endblock %}</title>
…
<main>{% block content %}{% endblock %}</main>
```

Les autres templates le désignent et remplissent les emplacements :

```html
{% extends "base.html" %}

{% block title %}{{ page.title }} — {{ site.title }}{% endblock %}

{% block content %}
<h1>{{ page.title }}</h1>
{{ page.content|safe }}
{% endblock %}
```

- Un bloc qu'on ne remplit pas garde le contenu de `base.html`.
- `extends` vient en premier, et ce qui est écrit hors d'un bloc est ignoré.
- `base.html` est un nom d'usage. Un site peut avoir plusieurs structures, par exemple une avec colonne latérale.

Prévoyez dès le départ des blocs `title` et `description`, pour les moteurs de recherche, et `content`. Le reste s'ajoute au besoin.

## Les fragments

```html
{% for p in section.pages %}
{% include "partials/carte.html" %}
{% endfor %}
```

Un fragment voit les variables de l'endroit qui l'appelle, ici `p`. On peut lui en donner d'autres, ou lui donner le nom qu'il attend :

```html
{% include "partials/carte.html" with p=page grande=1 %}
```

Le chemin part de `templates/`, où que se trouve le fichier qui inclut. `partials/` n'est qu'une habitude, mais elle évite une confusion : un fichier `templates/carte.html` serait aussi le template d'une section nommée `carte`.

Notez en commentaire, en tête du fragment, les variables qu'il attend. La personne suivante, peut-être vous, n'aura pas à chercher qui l'appelle.

## Lequel choisir

Si vous vous demandez « que change cette page dans la structure ? », c'est un bloc. Si c'est « où ai-je déjà écrit ce morceau ? », c'est un fragment. Un fragment utilisé une seule fois n'apporte rien : laissez-le dans le template.
