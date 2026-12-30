# Ordre, listes et thèmes

## Trier

Les pages d'une section suivent leur champ `weight`, du plus petit au plus grand. Sans `weight`, il vaut 0 : la page passe devant. Numérotez de dix en dix, comme le fait l'administration quand on déplace une page à la souris.

Pour un journal, triez par date dans `_index.md` :

```toml
title = "Journal"
sort_by = "date"
```

Les pages vont de la plus récente à la plus ancienne, et celles sans date viennent à la fin. `weight` départage celles du même jour.

Les sections suivent toujours `weight`. C'est l'ordre du menu.

## Découper une longue liste

```toml
title = "Journal"
sort_by = "date"
paginate_by = 10
```

Bascule produit alors `/journal/`, `/journal/page/2/`, et ainsi de suite. Le champ ne suffit pas : le template de la section doit parcourir `paginator.pages` au lieu de `section.pages`. Voir [Menus et listes](../templates/menus-et-listes.md).

En dessous d'une cinquantaine de titres, une seule page se parcourt et se cherche mieux.

## Étiqueter

```toml
tags = ["freins", "entretien"]
```

Bascule réunit les valeurs de toutes les pages dans `site.tags`, par ordre alphabétique. Il ne crée pas de page par étiquette. On construit une page qui les regroupe, avec une section et un template à son nom : l'étape 4 du [tutoriel](../tutoriel/champs-et-listes.md) le fait.

Écrivez toujours une étiquette de la même manière : `Freins` et `freins` en font deux. L'administration propose celles qui existent déjà.

## Produire un flux

```toml
[build]
generate_feed = true
feed_limit = 20
```

`feed.xml`, au format Atom, contient les vingt pages les plus récentes du site d'après leur champ `date`, toutes sections confondues. Les pages sans date complètent la liste s'il reste de la place. Il n'y a pas de flux par section.

Pour que les lecteurs le trouvent, ajoutez dans le `<head>` :

```html
<link rel="alternate" type="application/atom+xml" title="{{ site.title }}" href="/feed.xml">
```

`sitemap.xml` est produit dans tous les cas.
