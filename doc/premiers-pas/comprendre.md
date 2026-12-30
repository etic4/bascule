# Comprendre

Un site WordPress fabrique chaque page au moment où un visiteur la demande : un programme interroge une base de données, assemble du HTML et l'envoie. Un générateur de site statique (SSG, *static site generator*) fait ce travail une seule fois, à l'avance. Le résultat est un dossier de fichiers HTML que n'importe quel serveur web sait distribuer.

Ce qu'on y gagne : rien à exécuter pour servir le site, donc peu de choses à surveiller, à mettre à jour ou à attaquer. Ce qu'on y perd : tout ce qui dépend du visiteur (panier, commentaires, recherche côté serveur) doit venir d'ailleurs, et une modification n'est visible qu'après une nouvelle génération.

## Ce qui entre, ce qui sort

```
content/     vos textes, en Markdown      ─┐
templates/   la structure des pages, HTML  ├─  bascule build  ─→  public/
css/, static/, medias/   copiés tels quels ─┘
```

La génération, ou *build*, fait trois choses :

1. lire les textes de `content/` et les convertir en HTML ;
2. placer chaque texte dans un template, c'est-à-dire une page HTML à trous ;
3. écrire le tout dans `public/`, avec les fichiers à copier.

On ne modifie jamais `public/` à la main : son contenu est remplacé à chaque build.

## Le vocabulaire

- **Page** : un fichier Markdown. `content/journal/freins.md` devient `/journal/freins/`.
- **Section** : un dossier de `content/`. Il regroupe des pages et a sa propre adresse, `/journal/`. Son titre et son texte viennent du fichier `_index.md` qu'il contient.
- **Champ** : une donnée sur la page plutôt que dans son texte, comme le titre, la date ou l'auteur. Les champs sont écrits en tête de fichier, entre deux lignes `+++`. Ce bloc s'appelle le *front matter*.
- **Template** : un fichier HTML avec des emplacements comme `{{ page.title }}`, remplis au build.
- **Build**, ou **publication** : la génération de `public/`. La commande s'appelle `build` et le bouton de l'administration « Publier », pour la même opération.

Une page complète ressemble à ceci :

```markdown
+++
title = "Régler ses freins"
date = "2026-03-14"
+++

Commencez par vérifier l'usure des **patins**.
```

Et le template qui l'affiche, à ceci :

```html
<h1>{{ page.title }}</h1>
{{ page.content|safe }}
```

## Une adresse par fichier

Il n'y a ni base de données ni table de routage : l'arborescence de `content/` est celle du site.

| Fichier | Adresse |
|---------|---------|
| `content/_index.md` | `/` |
| `content/journal/_index.md` | `/journal/` |
| `content/journal/freins.md` | `/journal/freins/` |

## L'administration

Bascule contient aussi un serveur, `bascule serve`, qui affiche une interface pour modifier les textes et les images dans un navigateur. Elle lit et écrit les mêmes fichiers que vous. On peut s'en passer entièrement, l'ouvrir de temps en temps en local, ou l'installer sur un serveur pour des personnes qui n'écrivent pas de Markdown. C'est ce que font Decap CMS ou CloudCannon à côté d'un générateur ; ici, les deux sont dans le même programme.

## Si vous connaissez un autre générateur

Bascule doit beaucoup à Zola et à Hugo, et les idées sont les mêmes.

| Bascule | Zola | Hugo | Jekyll | Eleventy |
|---------|------|------|--------|----------|
| `site.toml` | `config.toml` | `hugo.toml` | `_config.yml` | `eleventy.config.js` |
| `content/journal/_index.md` | identique | identique | pas d'équivalent direct | fichiers de données |
| champs en TOML, entre `+++` | TOML ou YAML | TOML, YAML ou JSON | YAML | YAML, JSON ou JS |
| `templates/` | `templates/` | `layouts/` | `_layouts/`, `_includes/` | `_includes/` |
| pongo2 (syntaxe Django) | Tera | templates Go | Liquid | Nunjucks, Liquid, etc. |
| `@/journal/freins` | `@/journal/freins.md` | `relref` | `post_url`, `link` | filtre `url` |
| `public/` | `public/` | `public/` | `_site/` | `_site/` |

Les différences qui surprennent le plus :

- le template d'une section est choisi d'après son nom : `journal.html` pour la section `journal`, sans rien déclarer ;
- les champs personnels sont au même niveau que les autres, sans table `[extra]` ni `params` ;
- il n'y a ni shortcodes, ni taxonomies, ni thèmes, ni rechargement automatique du navigateur. La page [Limites](../reference/limites.md) en donne la liste, avec ce qu'on fait à la place.

Hugo ou Zola conviennent mieux à un site de plusieurs milliers de pages, multilingue, ou qui a besoin d'un thème tout fait. Bascule vise les petits sites aux templates écrits sur mesure, dont le contenu est tenu par quelqu'un d'autre que la personne qui l'a développé.

Suite : [Installer](installer.md).
