# Le style

## CSS et scripts

`css/` et `static/` sont copiés dans `public/` sans transformation (sauf les adresses, pour un site publié [dans un sous-dossier](../mise-en-ligne/hebergement-statique.md#dans-un-sous-dossier-du-domaine)). `css/` est pour les feuilles de style, `static/` pour le reste : scripts, polices, favicon, fichiers à télécharger. Ce qui doit être à la racine du site, comme `robots.txt`, va dans [`racine/`](../mise-en-ligne/hebergement-statique.md#des-fichiers-à-la-racine).

```html
<link rel="stylesheet" href="{{ "css/style.css"|static_url }}">
<script src="/static/menu.js" defer></script>
```

`static_url` ne fait qu'ajouter le `/` du début. Écrire l'adresse directement revient au même.

Il n'y a ni Sass, ni minification, ni nom de fichier avec empreinte. Si vous tenez à un outil comme Tailwind ou esbuild, faites-lui écrire son résultat dans `css/` ou `static/` avant `bascule build`.

Sans empreinte, un navigateur peut garder une ancienne feuille de style après une mise à jour. Changez l'adresse quand le fichier change : `/css/style.css?v=2`.

## Les blocs stylés

Un bloc stylé donne à la personne qui écrit une mise en forme que Markdown n'a pas, sans lui laisser choisir les couleurs. Il se déclare dans `site.toml` :

```toml
[[block_styles]]
name = "astuce"
label = "Astuce d'atelier"
class = "bloc-astuce"
```

`name` s'écrit dans le texte (`:::astuce`), `label` s'affiche dans l'éditeur, `class` est la classe du `<div>` produit. Il reste à écrire le CSS :

```css
.bloc-astuce {
    margin: 1.5rem 0;
    padding: 0.5rem 1rem;
    border-left: 4px solid #a3340b;
}
```

Nommez un bloc d'après son rôle (`astuce`, `attention`) et non son aspect (`encadre-rouge`) : le nom restera dans les textes après le prochain changement de couleurs.

## Les encadrés

`:::callout` écrit ses couleurs dans le HTML, mais la classe `callout` permet de régler le reste :

```css
.callout { margin: 1.5rem 0; }
.callout > :first-child { margin-top: 0; }
.callout > :last-child { margin-bottom: 0; }
```

## Des images adaptées à l'écran

Le build produit des réductions de chaque image JPEG ou PNG. Pour laisser le navigateur choisir, listez-les dans `srcset`. Il faut composer leurs noms, ce qui est commode si un champ donne le nom sans extension :

```html
<img src="/medias/{{ page.photo }}.jpg"
     srcset="/medias/{{ page.photo }}-320w.jpg 320w,
             /medias/{{ page.photo }}-640w.jpg 640w,
             /medias/{{ page.photo }}-1024w.jpg 1024w"
     sizes="(max-width: 42rem) 100vw, 42rem"
     alt="">
```

Une réduction n'existe que si l'original est plus large qu'elle. Avec des originaux d'au moins 1100 pixels, les trois sont toujours là.

Pour les images insérées dans les textes, contentez-vous de les empêcher de déborder :

```css
img { max-width: 100%; height: auto; }
```

## Voir ses changements

Bascule ne surveille pas les fichiers. Trois façons de travailler, de la plus simple à la plus confortable :

- relancer `bascule build` et recharger la page ;
- laisser [entr](https://eradman.com/entrproject/) le faire à chaque enregistrement :

```bash
find content templates css static site.toml | entr bascule build
```

- lancer `bascule serve` et ouvrir l'aperçu d'une page dans l'administration. Il relit les templates à chaque frappe, et affiche leurs erreurs.
