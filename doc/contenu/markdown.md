# Extensions Markdown

Bascule utilise goldmark comme processeur Markdown et ajoute plusieurs extensions pour enrichir le contenu.

## Blocs stylés (fenced divs)

Les blocs stylés permettent d'entourer du contenu Markdown dans un `<div>` avec une classe CSS. Ils sont définis dans `site.toml` via `[[block_styles]]`.

### Syntaxe

```markdown
::: highlight
Ce texte sera mis en avant avec le style "highlight".
:::
```

Produit :

```html
<div class="bloc-highlight">
  <p>Ce texte sera mis en avant avec le style "highlight".</p>
</div>
```

Le nom après `:::` correspond au champ `name` dans `[[block_styles]]`, et la classe CSS appliquée est celle définie dans le champ `class`.

### Contenu riche

Le contenu à l'intérieur d'un bloc stylé est du Markdown normal — listes, liens, mise en forme, images fonctionnent comme d'habitude :

```markdown
::: note
**Attention :** cette fonctionnalité nécessite Go 1.24+.

Voir la [documentation officielle](https://go.dev) pour plus de détails.
:::
```

## Callouts

Un bloc `:::callout` (nom réservé `callout`) produit un encadré dont l'apparence est contrôlée par des attributs, sans passer par une classe CSS définie dans `site.toml` :

```markdown
:::callout bg=#f0f4f8 text=#333333 border=#3b82f6
Texte encadré.
:::
```

| Attribut | Description |
|----------|-------------|
| `bg` | Couleur de fond |
| `text` | Couleur du texte |
| `border` | Couleur de la bordure gauche |
| `gradient` | Dégradé au format `direction,color1,color2` (ex. `to-right,#fff,#000`) |
| `bgimage` | Image de fond, chemin sous `/medias/` uniquement |

Produit un `<div class="callout">` avec les styles inline correspondants. L'éditeur d'administration propose un dialogue dédié pour configurer ces attributs.

## Surlignage (highlight)

Entourer du texte avec `==` pour le surligner :

```markdown
Ce mot est ==important== dans cette phrase.
```

Produit :

```html
Ce mot est <mark>important</mark> dans cette phrase.
```

## Soulignement (underline)

Entourer du texte avec `++` pour le souligner :

```markdown
Ce texte est ++souligné++ pour insister.
```

Produit :

```html
Ce texte est <u>souligné</u> pour insister.
```

## Attributs d'image

Ajouter des attributs aux images avec la syntaxe `{clé="valeur"}` après l'image :

```markdown
![Photo de profil](photo.jpg){width="300px" align="center"}
```

Les attributs reconnus sont `width`, `align`, `filter` et `transform` :

| Attribut | Effet |
|----------|-------|
| `width` | Largeur CSS appliquée à l'image (`style="width: …"`) |
| `align` | Aligne le paragraphe de l'image (`left`, `center` ou `right`) ; au milieu d'un texte, l'image passe sur sa propre ligne |
| `filter` | Filtre CSS appliqué à l'image (`style="filter: …"`) |
| `transform` | Transformation CSS appliquée à l'image (`style="transform: …"`) |

Exemple de rendu :

```html
<p style="text-align: center"><img src="photo.jpg" alt="Photo de profil" style="width: 300px" /></p>
```

Les valeurs `width`, `filter` et `transform` sont validées (longueurs CSS et valeurs CSS sûres) ; toute valeur invalide est ignorée.

## Alignement de texte

Les blocs avec un style d'alignement (`text-align`) sont préservés :

```html
<p style="text-align:center">Texte centré</p>
<p style="text-align:right">Texte aligné à droite</p>
```

Ces balises sont préservées telles quelles dans la sortie HTML. Un `<p>` qui contient plusieurs paragraphes ou une liste devient un `<div>`. L'éditeur WYSIWYG propose des boutons d'alignement qui génèrent cette syntaxe.

## Liens internes

Voir la page [Liens](liens.md) pour la syntaxe des liens internes et le comportement des liens externes.
