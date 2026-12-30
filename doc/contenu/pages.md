# Écrire une page

Une page est un fichier `.md` dans le dossier d'une section.

```markdown
+++
title = "Régler ses freins"
date = "2026-03-14"
weight = 20
niveau = "facile"
+++

Le texte commence ici.
```

## Les champs

Entre les lignes `+++`, chaque ligne est un champ en TOML. Cinq formes suffisent presque toujours :

```toml
title = "Un texte, entre guillemets"
duree = 20
draft = true
tags = ["une", "liste"]
date = "2026-03-14"
```

Bascule en connaît [quelques-uns](../reference/champs.md), comme `title`, `weight` ou `draft`. Les autres sont à vous : un template lit `niveau` avec `page.niveau`.

Les erreurs courantes sont des erreurs de type. `weight = "20"`, avec des guillemets, est un texte : l'ordre serait ignoré. `validate` le signale.

Écrivez les dates entre guillemets, `"2026-03-14"`. TOML a aussi un type pour les dates, sans guillemets, que Bascule accepte, mais l'administration écrit des textes, et mélanger les deux complique les templates.

## Le titre

`title` est affiché par le template, en général dans un `<h1>`. Dans le texte, commencez donc au deuxième niveau, `##`. Sans `title`, c'est le nom du fichier qui s'affiche.

## Le texte d'une section

`_index.md` s'écrit de la même façon et donne le titre et l'introduction de la section. L'accueil est `content/_index.md`.

## Ne pas publier tout de suite

Avec `draft = true`, une page n'est ni publiée, ni listée, ni mise dans le flux. L'administration continue de l'afficher, aperçu compris.

Une section n'a pas de brouillon : pour la préparer en silence, mettez `draft` dans chacune de ses pages, ou gardez son dossier hors de `content/`.

Il n'y a pas de publication programmée. Une date future ne retarde rien, contrairement à Hugo.

## Afficher un même texte à deux endroits

`content_source` remplace le texte d'une page par celui d'une autre :

```markdown
+++
title = "Contact"
content_source = "a-propos"
+++
```

La valeur est le chemin dans `content/`, sans extension : `a-propos` pour une section, `journal/freins` pour une page, `_index` pour l'accueil. Seul le texte est repris, pas les champs.
