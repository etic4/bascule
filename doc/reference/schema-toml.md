# `_schema.toml`

Un fichier par section de premier niveau, dans son dossier. Il vaut pour ses pages et celles de ses sous-sections. Il ne décrit pas les champs du `_index.md`.

```toml
[fields.niveau]
type = "select"
label = "Difficulté"
help = "Pour quelqu'un qui débute"
default = "facile"
options = [
    { value = "facile", label = "Facile" },
    { value = "difficile", label = "Difficile" },
]
```

## Propriétés

| Propriété | Rôle |
|-----------|------|
| `type` | type du champ, voir plus bas |
| `label` | nom affiché |
| `help` | explication sous le champ |
| `placeholder` | texte grisé quand le champ est vide |
| `required` | `true` : refuse d'enregistrer si le champ est vide. Sans effet sur un booléen ou un champ caché |
| `default` | valeur des nouvelles pages créées dans l'administration |
| `hidden` | `true` : n'affiche pas le champ |
| `options` | choix d'un champ `select` : liste de `{ value, label }` |

Une propriété absente garde la valeur déduite du contenu.

## Types

| Type | Dans le formulaire | Dans le fichier |
|------|--------------------|-----------------|
| `text` | ligne de texte | `"texte"` |
| `number` | nombre | `20` |
| `date` | sélecteur de date | `"2026-03-14"` |
| `boolean` | case à cocher | `true` |
| `image` | nom et choix dans la galerie, avec une miniature au-dessus du texte | `"patin.jpg"` |
| `select` | menu déroulant | `"facile"` |
| `tags` | étiquettes, avec celles déjà utilisées | `["un", "deux"]` |

`title`, `weight`, `draft` et `content_source` sont toujours présents. `weight` est caché par défaut.
