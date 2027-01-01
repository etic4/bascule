# Images

Les images vont dans `medias/`, à la racine du projet, à côté de `content/`. Ce dossier est copié dans `public/medias/`.

## Dans un texte

```markdown
![Un patin usé, rainures disparues](/medias/patin.jpg)
```

L'adresse commence par `/medias/`. Le texte entre crochets remplace l'image pour les personnes qui ne la voient pas : décrivez ce qu'elle apporte, ou laissez-le vide si elle est décorative.

On peut préciser une largeur et un alignement :

```markdown
![Un patin usé](/medias/patin.jpg){width="300px" align="center"}
```

La largeur a besoin d'une unité (`px`, `%`, `rem`). `width="300"` n'a pas d'effet, et `validate` le dit.

## Dans un champ

Pour une image toujours placée au même endroit, comme l'illustration d'un article, préférez un champ : le template décide alors de sa taille et de sa position.

```toml
image = "patin.jpg"
```

```html
{% if page.image %}<img src="{{ page.image|media_url }}" alt="">{% endif %}
```

Dans un champ, on écrit le nom seul : le filtre `media_url` ajoute `/medias/`.

## Ce que Bascule fabrique

Au build, chaque image JPEG, PNG ou GIF posée directement dans `medias/` donne des copies plus petites :

| Fichier | Contenu |
|---------|---------|
| `patin.jpg` | l'original |
| `patin-320w.jpg`, `patin-640w.jpg`, `patin-1024w.jpg` | réductions, seulement si l'original est plus large |
| `patin-thumb.jpg` | miniature carrée de 150 pixels, recadrée au centre |

Les tailles se règlent dans [`site.toml`](../reference/site-toml.md). Une photo prise avec un téléphone tourné est redressée dans ses copies, et celles d'un GIF animé ne gardent que la première image. Ces copies n'existent que dans `public/` : `medias/` ne contient que vos originaux.

Une image dans un sous-dossier de `medias/`, ou d'un autre format (SVG, WebP, AVIF), est copiée sans réduction ni miniature.

Le filtre `thumb_url` donne l'adresse de la miniature :

```html
<img src="{{ p.image|thumb_url }}" alt="">
```

Les réductions ne sont pas utilisées d'elles-mêmes : c'est au template de les proposer au navigateur. Voir [Le style](../templates/style.md).

## Poids

Un original de 6 Mo est publié tel quel si un texte l'affiche directement. Réduisez les photos avant de les ajouter, ou fixez une limite pour celles qui passent par l'administration :

```toml
[medias]
max_original_width = 2000
```

Cette réduction a lieu à l'envoi et remplace l'original. Elle ne s'applique pas aux fichiers copiés à la main.
