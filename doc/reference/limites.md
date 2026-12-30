# Limites

Ce que Bascule ne fait pas, et ce qu'on peut faire à la place. Mieux vaut le savoir avant de commencer.

## Construction

| Absent | À la place |
|--------|------------|
| Rechargement automatique du navigateur | l'aperçu de l'administration, ou un outil comme `entr` : voir [Le style](../templates/style.md) |
| Construction partielle | tout est refait à chaque fois, ce qui convient à quelques centaines de pages |
| Sass, minification, empreintes | un outil lancé avant `bascule build` |
| Fichiers à la racine (`robots.txt`, `404.html`) | les copier après le build, ou régler le serveur web |
| Redirections, `aliases` | le serveur web : voir [Déplacer du contenu](../faire-evoluer/deplacer.md) |
| Publication programmée | `draft`, puis une publication à la main |

## Contenu

| Absent | À la place |
|--------|------------|
| Taxonomies | `tags`, et une page qui les regroupe |
| Plusieurs langues | un site par langue |
| Shortcodes | un bloc stylé, ou un champ lu par le template |
| HTML dans les textes | un template |
| Fichiers de données (`data/`) | des champs |
| Notes de bas de page, coloration du code | un script dans le template pour la seconde |
| Recherche | un outil comme [Pagefind](https://pagefind.app), lancé sur `public/` |

## Templates

| Absent | À la place |
|--------|------------|
| Thèmes installables | les [exemples](../demarrer/point-de-depart.md), à copier et modifier |
| Choix du template dans une page | une section, ou une condition sur un champ |
| Filtres personnels | modifier le code de Bascule |

## Administration

| Absent | À la place |
|--------|------------|
| Être servie dans un sous-dossier du domaine | un domaine ou un sous-domaine ; le site publié, lui, peut l'être |
| Plusieurs personnes en même temps | une session à la fois |
| Déplacer ou renommer une page | le faire dans les fichiers |
| Sous-sections au-delà du deuxième niveau | les modifier dans les fichiers |
| Modifier les templates et les réglages | le faire dans les fichiers |
| Relecture avant publication | `draft`, et une convention entre vous |
| Récupération du mot de passe | un autre administrateur, ou `create-admin` |

Si plusieurs de ces points sont des besoins, regardez Hugo ou Zola pour la construction, Decap CMS pour l'édition au-dessus de Git, ou un CMS classique pour une équipe.
