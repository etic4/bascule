# Préparer la mise en ligne

## Les réglages publics

Remplacez `base_url` par la vraie adresse et activez le flux, pour les personnes qui suivent le journal dans un lecteur RSS. Fichier `site.toml` :

```toml
title = "Atelier du Pignon"
base_url = "https://atelier-du-pignon.example"
description = "Réparation de vélos et journal d'atelier"
language = "fr"

[build]
generate_feed = true

[[block_styles]]
name = "astuce"
label = "Astuce d'atelier"
class = "astuce"
```

Les lecteurs trouvent le flux grâce à une ligne à ajouter dans le `<head>` de `templates/base.html`, sous la feuille de style :

```html
<link rel="alternate" type="application/atom+xml" title="{{ site.title }}" href="/feed.xml">
```

## Vérifier, construire

```bash
bascule validate
bascule build
```

`validate` répond « Aucun problème trouvé. ». S'il trouve une erreur, la commande se termine avec le code 1 : elle peut donc bloquer un script de déploiement.

## Copier

`public/` est le site. Le mettre en ligne revient à copier ce dossier chez un hébergeur. Avec un serveur accessible en SSH :

```
rsync -av --delete public/ moi@serveur:/var/www/atelier/
```

Pour les autres cas, voyez [Héberger les fichiers](../mise-en-ligne/hebergement-statique.md), ou [Installer l'administration sur un serveur](../mise-en-ligne/serveur.md) si les articles doivent s'écrire en ligne.

## Garder une trace

Avant de poursuivre, enregistrez l'état du site :

```bash
bascule snapshot --name "première version"
bascule snapshot list
```

Un snapshot contient tout sauf `public/` et les comptes. `bascule serve` en prend aussi de lui-même pendant qu'on travaille.

## Où aller ensuite

- Ajouter des photos : [Images](../contenu/images.md).
- Aller plus loin dans les templates : [Comment un template est choisi](../templates/fonctionnement.md), puis [Menus et listes](../templates/menus-et-listes.md).
- Organiser un site plus grand : [Organiser le contenu](../demarrer/organiser.md).
- Retrouver un nom de variable ou de réglage : la [référence](../reference/README.md).
