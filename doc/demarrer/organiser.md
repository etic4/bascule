# Organiser le contenu

Les dossiers de `content/` décident du menu et des adresses. C'est le choix le plus coûteux à changer : une fois le site en ligne, déplacer une page casse les liens qui mènent à elle.

## Un dossier, une section

```
content/
├── _index.md             /
├── a-propos/
│   └── _index.md         /a-propos/
├── journal/
│   ├── _index.md         /journal/
│   └── freins.md         /journal/freins/
└── manuel/
    ├── _index.md         /manuel/
    └── roues/
        ├── _index.md     /manuel/roues/
        └── rayons.md     /manuel/roues/rayons/
```

Quelques règles à connaître avant de dessiner l'arborescence :

- Une page se trouve toujours dans une section. Un fichier `content/contact.md` est ignoré ; pour une page seule, créez `content/contact/_index.md`.
- Un site a au moins une section, en plus de l'accueil.
- Les noms `admin`, `api`, `css`, `static` et `medias` sont pris.
- Une page et une sous-section de même nom, dans le même dossier, auraient la même adresse : c'est une erreur.
- Dans `content/`, seuls comptent les fichiers `.md` et `_schema.toml`. Les images vont dans [`medias/`](../contenu/images.md). Les fichiers et dossiers dont le nom commence par un point sont ignorés.

## Section ou champ ?

On hésite souvent entre créer des sections et ajouter un champ. Une section répond à « où est-ce rangé ? » : une page n'en a qu'une. Un champ répond à « de quoi s'agit-il ? » et peut avoir plusieurs valeurs. Des recettes rangées par type de plat font des sections ; leurs ingrédients font des étiquettes, dans `tags`.

Pensez aussi aux templates et aux formulaires, qui se définissent par section : si deux ensembles de pages n'ont ni les mêmes champs ni la même apparence, ce sont deux sections.

## Sous-sections

Elles n'ont pas de limite de profondeur, mais un menu a du mal à montrer plus de deux niveaux, et les templates fournis s'arrêtent là. Trois conséquences sont faciles à manquer :

- le template est choisi d'après le dernier dossier : `content/manuel/roues/` utilise `roues.html`, comme le ferait `content/journal/roues/` ;
- l'administration affiche les sections et leurs sous-sections, mais pas un troisième niveau : son contenu ne se modifie que dans les fichiers ;
- le fichier `_schema.toml` se place dans la section de premier niveau et vaut pour toutes ses sous-sections.

## Choisir les noms

Le nom du fichier est l'adresse. Des minuscules, des chiffres et des tirets, sans accent ni espace. Évitez d'y mettre ce qui peut changer, comme une année ou un numéro d'ordre : `weight` et `date` sont là pour trier.

L'administration propose un nom d'après le titre, « Régler ses freins » donnant `regler-ses-freins`. Changer le titre plus tard ne change pas l'adresse.
