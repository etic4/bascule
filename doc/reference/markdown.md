# Markdown

Le texte suit [CommonMark](https://spec.commonmark.org/), plus ce qui suit.

## Tableaux

```markdown
| Gauche | Centré | Droite |
|--------|:------:|-------:|
| a      | b      | c      |
```

## Surlignage et soulignement

| Écriture | HTML |
|----------|------|
| `==texte==` | `<mark style="background-color: #fef08a">texte</mark>` |
| `==texte=={#bbf7d0}` | la même chose, avec cette couleur |
| `++texte++` | `<u>texte</u>` |

Pour le surlignage, une couleur s'écrit `#rgb`, `#rrggbb` ou `rgb(…)`. Les encadrés acceptent aussi les noms courants, comme `red`. La transparence est ignorée.

## Blocs

```markdown
:::astuce
Du Markdown.
:::
```

Donne `<div class="…">`, avec la classe déclarée dans [`site.toml`](site-toml.md). Pour un nom non déclaré, la classe est le nom lui-même, et `validate` le signale. Un bloc ne peut pas en contenir un autre.

## Encadrés

```markdown
:::callout bg=#eef4fa border=#0b57a4
Du Markdown.
:::
```

| Attribut | Rôle |
|----------|------|
| `bg` | couleur du fond |
| `text` | couleur du texte |
| `border` | couleur de la bordure de gauche |
| `gradient` | dégradé : `direction,couleur,couleur`, par exemple `to-right,#fff,#eef4fa` |
| `bgimage` | image de fond, dans `/medias/` |

Le HTML est un `<div class="callout">` avec un attribut `style`.

## Attributs d'image

```markdown
![Description](/medias/patin.jpg "Infobulle"){width="300px" align="center"}
```

| Attribut | Valeur |
|----------|--------|
| `width` | longueur CSS avec unité |
| `align` | `left`, `center` ou `right` |
| `filter` | filtre CSS, par exemple `grayscale(1)` |
| `transform` | transformation CSS, par exemple `rotate(2deg)` |

Les autres attributs sont ignorés.

## Alignement

```markdown
<p style="text-align: center">Du **Markdown**.</p>

<h2 style="text-align: right">Un titre</h2>
```

C'est le seul HTML accepté dans un texte.

## Liens internes

| Écriture | Adresse |
|----------|---------|
| `@/` | `/` |
| `@/journal` | `/journal/` |
| `@/journal/freins` | `/journal/freins/` |

`@/…#titre` n'est pas accepté : écrire `/journal/freins/#titre`.

## Identifiants des titres

Le texte visible, en minuscules, sans accents ni ponctuation, les espaces remplacées par des tirets. En cas de doublon, un numéro est ajouté : `usure`, `usure-1`.

## Retiré

- Les balises HTML, sauf l'alignement ci-dessus.
- Les adresses `javascript:`, `vbscript:`, `file:` et `data:`, sauf les images `data:` en PNG, GIF, JPEG et WebP.

## Non pris en charge

Texte barré, listes de tâches, notes de bas de page, listes de définitions, adresses transformées en liens sans `<…>`, typographie automatique, coloration du code, attributs de titre `{#id}`.
