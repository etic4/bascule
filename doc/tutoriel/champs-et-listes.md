# Des champs, des listes, des thèmes

## Inventer des champs

Pour chaque réparation, on voudrait un temps, une difficulté et des thèmes. Il suffit de les écrire. Fichier `content/journal/regler-ses-freins.md` :

```markdown
+++
title = "Régler ses freins"
date = "2026-03-14"
duree = 20
niveau = "facile"
tags = ["freins", "entretien"]
+++

Un frein qui couine n'est pas forcément usé. Avant de tout démonter :

1. regarder si les patins touchent la jante **bien à plat** ;
2. nettoyer la jante à l'alcool ;
3. retendre le câble d'un quart de tour.

:::astuce
Un quart de tour à la fois, puis on essaie.
:::

## Quand changer les patins

Quand les rainures ont disparu.
```

Fichier `content/journal/reparer-une-crevaison.md` :

```markdown
+++
title = "Réparer une crevaison"
date = "2026-04-02"
duree = 10
niveau = "facile"
tags = ["roues"]
+++

Il faut deux démonte-pneus, une rustine et dix minutes. Profitez-en pour [régler vos freins](@/journal/regler-ses-freins).
```

`duree` et `niveau` n'ont de sens que pour nos templates. `tags` est un peu à part : Bascule en rassemble toutes les valeurs dans `site.tags`.

## Un bloc à soi

Les lignes `:::astuce` et `:::` entourent un bloc. Le nom est lié à une classe CSS, à déclarer dans `site.toml` :

```toml
title = "Atelier du Pignon"
base_url = "https://example.com"
description = "Réparation de vélos et journal d'atelier"
language = "fr"

[[block_styles]]
name = "astuce"
label = "Astuce d'atelier"
class = "astuce"
```

Le bloc devient `<div class="astuce">`. Il reste à lui donner une apparence. Ajoutez à la fin du CSS :

```css
.astuce { padding: 0.5rem 1rem; border-left: 4px solid #a3340b; background: #fbf1ec; }
```

Pourquoi ne pas écrire le `<div>` dans le Markdown ? Parce que Bascule retire le HTML des textes. Le contenu reste ainsi indépendant de l'apparence, et l'éditeur de l'administration peut proposer le bloc par son nom.

## Un fragment réutilisable

La date, la durée et le niveau doivent apparaître sur la page, dans la liste et sur l'accueil. Un fragment évite de l'écrire trois fois. Fichier `templates/partials/infos.html` :

```html
<p class="infos">
    {{ p.date|slice:"8:10" }}/{{ p.date|slice:"5:7" }}/{{ p.date|slice:":4" }}
    {% if p.duree %}· {{ p.duree }} min{% endif %}
    {% if p.niveau %}· {{ p.niveau }}{% endif %}
</p>
```

Une valeur suivie de `|` passe dans un filtre. `slice` découpe : `2026-03-14` devient ici `14/03/2026`.

Le fragment lit une page nommée `p`. Fichier `templates/section.html` :

```html
{% extends "base.html" %}

{% block title %}{{ section.title }} — {{ site.title }}{% endblock %}

{% block content %}
<h1>{{ section.title }}</h1>
{{ section.content|safe }}
{% for p in section.pages %}
<h2><a href="{{ p.url }}">{{ p.title }}</a></h2>
{% include "partials/infos.html" %}
{% endfor %}
{% endblock %}
```

Dans une page, `p` n'existe pas : on le donne avec `with`. Fichier `templates/page.html` :

```html
{% extends "base.html" %}

{% block title %}{{ page.title }} — {{ site.title }}{% endblock %}

{% block content %}
<article>
    <h1>{{ page.title }}</h1>
    {% include "partials/infos.html" with p=page %}
    {{ page.content|safe }}
    {% if page.tags %}
    <p>Thèmes : {% for t in page.tags %}<a href="/themes/#{{ t }}">{{ t }}</a> {% endfor %}</p>
    {% endif %}
</article>
<p><a href="{{ section.url }}">{{ section.title }}</a></p>
{% endblock %}
```

## Les derniers articles sur l'accueil

Depuis l'accueil, on atteint les articles par `nav.sections`. Fichier `templates/index.html` :

```html
{% extends "base.html" %}

{% block content %}
<h1>{{ site.title }}</h1>
{{ page.content|safe }}

{% for s in nav.sections %}
{% if s.name == "journal" %}
{% for p in s.pages|slice:":3" %}
<h2><a href="{{ p.url }}">{{ p.title }}</a></h2>
{% include "partials/infos.html" %}
<p>{{ p.content|excerpt:120 }}</p>
{% endfor %}
{% endif %}
{% endfor %}
{% endblock %}
```

`s.name` est le nom du dossier. On le préfère au titre, que quelqu'un pourra changer sans savoir qu'un template en dépend.

## La page des thèmes

Hugo ou Zola créeraient une page par thème. Bascule n'a pas ce mécanisme, mais une section avec son propre template fait l'affaire. Fichier `content/themes/_index.md` :

```markdown
+++
title = "Thèmes"
weight = 20
+++
```

Bascule cherche d'abord un template au nom de la section, et prend `section.html` à défaut. Fichier `templates/themes.html` :

```html
{% extends "base.html" %}

{% block title %}{{ section.title }} — {{ site.title }}{% endblock %}

{% block content %}
<h1>{{ section.title }}</h1>
{% for t in site.tags %}
<h2 id="{{ t }}">{{ t }}</h2>
<ul>
    {% for s in nav.sections %}
    {% for p in s.pages %}
    {% if p.tags and t in p.tags %}<li><a href="{{ p.url }}">{{ p.title }}</a></li>{% endif %}
    {% endfor %}
    {% endfor %}
</ul>
{% endfor %}
{% endblock %}
```

```bash
bascule build
```

Le site est complet. Tout ce qui suit consiste à le confier et à le publier.

Suite : [Ouvrir l'administration](administration.md).
