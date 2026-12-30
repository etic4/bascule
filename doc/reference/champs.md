# Champs

Le front matter est en TOML, entre deux lignes `+++`, au début du fichier. Il est facultatif.

## Champs reconnus

| Champ | Type | Où | Effet |
|-------|------|----|-------|
| `title` | texte | partout | titre. À défaut, le nom du fichier ou du dossier |
| `weight` | entier | pages, sections | place dans la liste, dans l'ordre croissant. À défaut, `0` |
| `draft` | booléen | pages | `true` : la page n'est pas publiée |
| `date` | date | pages | ordre des sections triées par date, et du flux |
| `tags` | liste de textes | pages | réunis dans `site.tags` |
| `sort_by` | texte | sections | `"date"` : de la plus récente à la plus ancienne |
| `paginate_by` | entier | sections | nombre de pages par page de liste |
| `content_source` | texte | partout | affiche le texte d'une autre page : `journal/freins`, `a-propos`, `_index` |

Une valeur du mauvais type est ignorée, et signalée par `validate`.

## Dates

Entre guillemets : `"2026-03-14"`, `"2026-03-14T18:30"`, `"2026-03-14T18:30:00"`, `"2026-03-14 18:30"` ou `"2026-03-14T18:30:00+01:00"`. Une date TOML, sans guillemets, est acceptée aussi.

## Autres champs

Tout autre nom est transmis aux templates dans `page.nom` ou `section.nom`. Un champ ne peut pas remplacer une variable du même nom fournie par Bascule : `name`, `url`, `content`, `pages`, `subsections`, et `section` dans une page.

Une table imbriquée se lit avec un point, `page.adresse.ville`, mais l'administration ne sait pas l'afficher dans un formulaire.

## Types TOML

| Écriture | Type déduit par l'administration |
|----------|----------------------------------|
| `"texte"` | `text` |
| `"2026-03-14"`, si le nom du champ contient « date » | `date` |
| `20`, `12.5` | `number` |
| `true`, `false` | `boolean` |
| `["a", "b"]` | `tags` |

Les types `image` et `select` se déclarent dans [`_schema.toml`](schema-toml.md).
