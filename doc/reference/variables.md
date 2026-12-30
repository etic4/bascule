# Variables des templates

## `site`

| Variable | Contenu |
|----------|---------|
| `site.title`, `site.description`, `site.language`, `site.base_url` | réglages de `site.toml` |
| `site.tags` | toutes les étiquettes du site, par ordre alphabétique |

Les autres réglages ne sont pas transmis.

## `nav`

| Variable | Contenu |
|----------|---------|
| `nav.sections` | les sections de premier niveau, triées par `weight`, avec leurs pages et leurs sous-sections |

## `section`

Dans le template d'une section : la section affichée. Dans celui d'une page : la section qui la contient. Absente de l'accueil.

| Variable | Contenu |
|----------|---------|
| `section.name` | nom du dossier |
| `section.title` | titre |
| `section.url` | adresse, `/journal/` |
| `section.content` | texte en HTML, à afficher avec `safe` |
| `section.weight` | place |
| `section.pages` | pages publiées, dans l'ordre de la section |
| `section.subsections` | sous-sections. Absente s'il n'y en a pas |
| `section.<champ>` | tout champ de `_index.md` |

## `page`

Dans le template d'une page, et dans `index.html`, où elle désigne `content/_index.md`. Absente d'une section.

| Variable | Contenu |
|----------|---------|
| `page.name` | nom du fichier, sans `.md` |
| `page.title` | titre |
| `page.url` | adresse, `/journal/freins/` |
| `page.content` | texte en HTML, à afficher avec `safe` |
| `page.weight` | place |
| `page.draft` | vrai pour un brouillon, visible seulement dans l'aperçu |
| `page.section` | section parente, réduite à `name`, `title` et `url` |
| `page.<champ>` | tout champ de la page |

Les pages de `section.pages` et de `paginator.pages` ont les mêmes variables.

## `paginator`

Dans le template d'une section dont `_index.md` contient `paginate_by`.

| Variable | Contenu |
|----------|---------|
| `paginator.pages` | pages à afficher ici |
| `paginator.current_index` | numéro de la page de liste, à partir de 1 |
| `paginator.total_pages` | nombre de pages de liste |
| `paginator.total_items` | nombre total de pages de la section |
| `paginator.previous`, `paginator.next` | adresses voisines, vides aux extrémités |
