# Menus et listes

Des recettes à copier et à adapter. Elles reposent toutes sur une boucle dans `nav.sections` ou `section.pages`.

## Le menu principal

```html
<nav>
    {% for s in nav.sections %}
    <a href="{{ s.url }}"{% if s.url == section.url %} aria-current="true"{% endif %}>{{ s.title }}</a>
    {% endfor %}
</nav>
```

`section` désigne aussi la section d'une page : l'entrée reste donc marquée quand on lit un article.

Pour garder une section hors du menu, inventez un champ, `menu = false`, dans son `_index.md` :

```html
{% for s in nav.sections %}
{% if s.menu != false %}<a href="{{ s.url }}">{{ s.title }}</a>{% endif %}
{% endfor %}
```

## Un menu à deux niveaux

```html
{% for s in nav.sections %}
<a href="{{ s.url }}">{{ s.title }}</a>
<ul>
    {% for p in s.pages %}<li><a href="{{ p.url }}">{{ p.title }}</a></li>{% endfor %}
    {% for sous in s.subsections %}<li><a href="{{ sous.url }}">{{ sous.title }}</a></li>{% endfor %}
</ul>
{% endfor %}
```

Une sous-section a elle aussi `pages` et `subsections`. L'exemple `doc` de `bascule init` en tire un menu latéral complet.

## Les derniers articles

```html
{% for s in nav.sections %}
{% if s.name == "journal" %}
{% for p in s.pages|slice:":3" %}
<h2><a href="{{ p.url }}">{{ p.title }}</a></h2>
{% endfor %}
{% endif %}
{% endfor %}
```

`slice:":3"` garde les trois premiers, dans l'ordre de la section.

## La pagination

Avec `paginate_by = 10` dans `_index.md`, le template reçoit `paginator` :

```html
{% for p in paginator.pages %}
<h2><a href="{{ p.url }}">{{ p.title }}</a></h2>
{% endfor %}

{% if paginator.total_pages > 1 %}
<nav aria-label="Pagination">
    {% if paginator.previous %}<a href="{{ paginator.previous }}">Plus récents</a>{% endif %}
    Page {{ paginator.current_index }} sur {{ paginator.total_pages }}
    {% if paginator.next %}<a href="{{ paginator.next }}">Plus anciens</a>{% endif %}
</nav>
{% endif %}
```

Si le même template sert à des sections paginées et à d'autres qui ne le sont pas, testez `{% if paginator %}`.

## Page précédente, page suivante

Bascule ne fournit pas les voisines d'une page. On la cherche dans sa section, puis on prend celles d'à côté :

```html
{% for p in section.pages %}
{% if p.url == page.url %}
{% if not forloop.First %}{% with v=section.pages[forloop.Counter0-1] %}<a href="{{ v.url }}">← {{ v.title }}</a>{% endwith %}{% endif %}
{% if not forloop.Last %}{% with v=section.pages[forloop.Counter] %}<a href="{{ v.url }}">{{ v.title }} →</a>{% endwith %}{% endif %}
{% endif %}
{% endfor %}
```

`Counter0` compte à partir de 0, `Counter` à partir de 1 : le second est donc la position de la page suivante.

## Une date lisible

Une date entre guillemets est un texte, qu'on découpe :

```html
<time datetime="{{ page.date }}">{{ page.date|slice:"8:10" }}/{{ page.date|slice:"5:7" }}/{{ page.date|slice:":4" }}</time>
```

Le filtre `date` de pongo2 existe, mais il n'accepte que les dates TOML sans guillemets, et arrête le build devant un texte. L'exemple `blog` contient un fragment, `partials/infos.html`, qui accepte les deux.

## Un fil d'Ariane

```html
<a href="/">Accueil</a>
{% for s in nav.sections %}{% for sous in s.subsections %}
{% if sous.url == section.url %}/ <a href="{{ s.url }}">{{ s.title }}</a>{% endif %}
{% endfor %}{% endfor %}
/ <a href="{{ section.url }}">{{ section.title }}</a>
```

Une section ne connaît pas sa parente : c'est pourquoi on la cherche depuis le haut.
