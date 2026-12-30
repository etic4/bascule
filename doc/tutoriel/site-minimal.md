# Le plus petit site possible

Un site Bascule est un dossier. Créez-le, avec les deux sous-dossiers indispensables :

```bash
mkdir atelier
cd atelier
mkdir -p content/journal templates
```

## Les réglages

Fichier `site.toml` :

```toml
title = "Atelier du Pignon"
base_url = "https://example.com"
description = "Réparation de vélos et journal d'atelier"
language = "fr"
```

`base_url` est l'adresse publique du site. Elle ne sert qu'à quelques fichiers destinés aux robots : on la corrigera à la fin.

## Le contenu

Il faut un accueil et au moins une section. Fichier `content/_index.md` :

```markdown
+++
title = "Accueil"
+++

On répare, on explique, on prête les outils.
```

Fichier `content/journal/_index.md` :

```markdown
+++
title = "Journal"
weight = 10
+++

Ce qui passe sur le pied d'atelier.
```

Au-dessus du deuxième `+++` se trouvent les champs, en [TOML](https://toml.io/fr/). En dessous, le texte, en Markdown. `weight` donne la place de la section dans le menu : on numérote de dix en dix pour pouvoir en intercaler une sans tout renuméroter.

## Demander ce qui manque

```bash
bascule validate
```

```
templates/index.html : erreur : template introuvable, nécessaire pour la page d'accueil
    → créer ce fichier ; « bascule init » en donne des exemples
templates/section.html : erreur : template introuvable, nécessaire pour la section journal
    → créer ce fichier ; « bascule init » en donne des exemples

2 erreurs, 0 avertissement
```

Bascule n'a pas de HTML par défaut. Il sait quoi afficher, mais pas comment : c'est le rôle des templates.

## Deux templates

Fichier `templates/index.html` :

```html
<!DOCTYPE html>
<html lang="fr">
<head>
    <meta charset="utf-8">
    <title>{{ site.title }}</title>
</head>
<body>
    <h1>{{ site.title }}</h1>
    {{ page.content|safe }}
    <a href="/journal/">Journal</a>
</body>
</html>
```

Fichier `templates/section.html` :

```html
<!DOCTYPE html>
<html lang="fr">
<head>
    <meta charset="utf-8">
    <title>{{ section.title }}</title>
</head>
<body>
    <h1>{{ section.title }}</h1>
    {{ section.content|safe }}
</body>
</html>
```

`{{ … }}` affiche une valeur. `site` contient les réglages, `page` la page affichée, `section` la section affichée.

`safe` mérite une explication. Par précaution, un template échappe tout ce qu'il affiche : `<b>` devient `&lt;b&gt;` et s'affiche tel quel, au lieu de mettre en gras. C'est ce qu'on veut pour un titre. Mais `page.content` est déjà du HTML, produit à partir du Markdown : `safe` indique de le laisser intact. En pratique, on ne l'utilise que sur `content`.

## Construire

```bash
bascule build
```

```
Build terminé : 1 sections, 0 pages → public/
```

Regardez ce qui a été écrit dans `public/` : `index.html`, `journal/index.html` et `sitemap.xml`. Pour voir le site, lancez dans un autre terminal, depuis `atelier` :

```bash
python3 -m http.server --directory public
```

Il est sur <http://localhost:8000>, sans mise en forme, mais complet. Ce serveur peut rester ouvert jusqu'à la fin du tutoriel : après chaque `bascule build`, il suffit de recharger la page.

Suite : [Écrire des pages](pages.md).
