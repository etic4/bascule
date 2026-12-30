# Variables de template

Référence complète des variables disponibles dans les templates pongo2.

## `site`

Informations globales du site, issues de `site.toml`.

| Variable | Type | Description |
|----------|------|-------------|
| `site.title` | string | Titre du site |
| `site.base_url` | string | URL de base |
| `site.description` | string | Description du site |
| `site.language` | string | Langue du site |
| `site.tags` | []string | Liste de tous les tags collectés dans le contenu |

## `page`

Données de la page courante. Disponible dans `page.html` et `index.html`.

| Variable | Type | Description |
|----------|------|-------------|
| `page.name` | string | Nom du fichier sans `.md` |
| `page.title` | string | Titre (du front matter) |
| `page.content` | string | Contenu HTML rendu (utiliser `| safe`) |
| `page.url` | string | URL relative à la racine (`/blog/article/`) |
| `page.weight` | int | Poids pour le tri |
| `page.draft` | bool | Brouillon ou non |
| `page.section` | object | Section parente (voir ci-dessous) |
| `page.<champ>` | any | Tout champ personnalisé du front matter |

### `page.section` (référence vers la section parente)

| Variable | Type | Description |
|----------|------|-------------|
| `page.section.name` | string | Nom du dossier |
| `page.section.title` | string | Titre de la section |
| `page.section.url` | string | URL de la section |

## `section`

Données de la section courante. Disponible dans `section.html`.

| Variable | Type | Description |
|----------|------|-------------|
| `section.name` | string | Nom du dossier |
| `section.title` | string | Titre (du front matter) |
| `section.content` | string | Contenu HTML du `_index.md` (utiliser `| safe`) |
| `section.url` | string | URL relative (`/blog/`) |
| `section.weight` | int | Poids pour le tri |
| `section.pages` | []page | Liste des pages, triées par `weight`, ou par date avec `sort_by = "date"` |
| `section.subsections` | []section | Sous-sections (récursif) |
| `section.<champ>` | any | Tout champ personnalisé du front matter |

### Itérer sur les pages d'une section

```html
{% for page in section.pages %}
  <article>
    <h2><a href="{{ page.url }}">{{ page.title }}</a></h2>
    <p>{{ page.content | excerpt:150 }}</p>
  </article>
{% endfor %}
```

### Itérer sur les sous-sections

```html
{% for sub in section.subsections %}
  <h3><a href="{{ sub.url }}">{{ sub.title }}</a></h3>
  <ul>
    {% for page in sub.pages %}
      <li><a href="{{ page.url }}">{{ page.title }}</a></li>
    {% endfor %}
  </ul>
{% endfor %}
```

## `nav`

Arbre de navigation complet du site.

| Variable | Type | Description |
|----------|------|-------------|
| `nav.sections` | []section | Toutes les sections du site (avec pages et sous-sections) |

### Navigation récursive

```html
<nav>
  {% for section in nav.sections %}
    <div class="nav-section">
      <a href="{{ section.url }}">{{ section.title }}</a>
      <ul>
        {% for page in section.pages %}
          <li><a href="{{ page.url }}">{{ page.title }}</a></li>
        {% endfor %}
      </ul>
      {% for sub in section.subsections %}
        <div class="nav-subsection">
          <a href="{{ sub.url }}">{{ sub.title }}</a>
          <ul>
            {% for page in sub.pages %}
              <li><a href="{{ page.url }}">{{ page.title }}</a></li>
            {% endfor %}
          </ul>
        </div>
      {% endfor %}
    </div>
  {% endfor %}
</nav>
```

## `paginator`

Disponible dans les templates de section quand `paginate_by` est défini dans le front matter de la section.

| Variable | Type | Description |
|----------|------|-------------|
| `paginator.pages` | []page | Pages de la page courante |
| `paginator.current_index` | int | Numéro de la page courante (commence à 1) |
| `paginator.total_pages` | int | Nombre total de pages |
| `paginator.previous` | string | URL de la page précédente (vide si première) |
| `paginator.next` | string | URL de la page suivante (vide si dernière) |
| `paginator.total_items` | int | Nombre total d'éléments |

### Exemple de pagination

```html
{% for page in paginator.pages %}
  <article>
    <h2><a href="{{ page.url }}">{{ page.title }}</a></h2>
  </article>
{% endfor %}

<div class="pagination">
  {% if paginator.previous %}
    <a href="{{ paginator.previous }}">Précédent</a>
  {% endif %}
  <span>Page {{ paginator.current_index }} / {{ paginator.total_pages }}</span>
  {% if paginator.next %}
    <a href="{{ paginator.next }}">Suivant</a>
  {% endif %}
</div>
```
