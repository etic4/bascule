# Écrire des pages

## Deux articles

Un fichier Markdown dans le dossier d'une section est une page de cette section. Fichier `content/journal/regler-ses-freins.md` :

```markdown
+++
title = "Régler ses freins"
date = "2026-03-14"
+++

Un frein qui couine n'est pas forcément usé. Avant de tout démonter :

1. regarder si les patins touchent la jante **bien à plat** ;
2. nettoyer la jante à l'alcool ;
3. retendre le câble d'un quart de tour.

## Quand changer les patins

Quand les rainures ont disparu.
```

Fichier `content/journal/reparer-une-crevaison.md` :

```markdown
+++
title = "Réparer une crevaison"
date = "2026-04-02"
+++

Il faut deux démonte-pneus, une rustine et dix minutes. Profitez-en pour [régler vos freins](@/journal/regler-ses-freins).
```

Le nom du fichier devient l'adresse : `/journal/reparer-une-crevaison/`. On le choisit donc court, sans accent ni espace, et on évite de le changer ensuite, parce que des liens pointeront dessus.

`@/` désigne le dossier `content/`. Écrire un lien interne ainsi, plutôt que `/journal/regler-ses-freins/`, ressemble à un détail. L'intérêt est que `bascule validate` en vérifie la cible.

## Leur template

Les pages d'une section utilisent `page.html`, qui n'existe pas encore. Fichier `templates/page.html` :

```html
<!DOCTYPE html>
<html lang="fr">
<head>
    <meta charset="utf-8">
    <title>{{ page.title }} — {{ site.title }}</title>
</head>
<body>
    <article>
        <h1>{{ page.title }}</h1>
        <p>{{ page.date }}</p>
        {{ page.content|safe }}
    </article>
    <p><a href="{{ section.url }}">{{ section.title }}</a></p>
</body>
</html>
```

Dans une page, `section` est la section qui la contient. Et `page.date` existe parce que nous avons écrit `date` dans les champs : tout champ est disponible sous son nom, qu'il soit connu de Bascule ou inventé pour ce site.

## La liste

La section n'affiche pas encore ses pages. Il faut une boucle. Fichier `templates/section.html` :

```html
<!DOCTYPE html>
<html lang="fr">
<head>
    <meta charset="utf-8">
    <title>{{ section.title }} — {{ site.title }}</title>
</head>
<body>
    <h1>{{ section.title }}</h1>
    {{ section.content|safe }}
    <ul>
        {% for p in section.pages %}
        <li><a href="{{ p.url }}">{{ p.title }}</a></li>
        {% endfor %}
    </ul>
</body>
</html>
```

`{% … %}` est une instruction, là où `{{ … }}` affiche. `p` est un nom que nous choisissons : à chaque tour, il désigne une page de la section.

## L'ordre

Par défaut, les pages sont triées par `weight`, du plus petit au plus grand. Pour un journal, on préfère les plus récentes en premier. Cela se règle dans la section, `content/journal/_index.md` :

```markdown
+++
title = "Journal"
weight = 10
sort_by = "date"
+++

Ce qui passe sur le pied d'atelier.
```

```bash
bascule build
```

Le journal liste la crevaison, puis les freins.

## Un brouillon

Ajoutez `draft = true` dans les champs d'un article et reconstruisez : il disparaît du site et des listes, sans être supprimé. Si c'est l'article sur les freins, Bascule prévient aussi que le lien de l'autre article ne mène plus à rien. Retirez la ligne avant de continuer.

Suite : [Mettre les templates en commun](templates-communs.md).
