# Préparer les formulaires

Dans la fenêtre « Paramètres » de l'éditeur, chaque champ d'une page a sa case. Bascule les déduit du contenu : il lit toutes les pages d'une section et retient les champs qu'il y trouve, avec leur type. Rien n'est à faire pour que cela fonctionne, mais le résultat est brut : `resume` au lieu de « Résumé », un champ libre là où trois valeurs sont possibles.

Un fichier `_schema.toml`, dans le dossier de la section, complète ce qui a été déduit :

```toml
[fields.resume]
label = "Résumé"
help = "Deux phrases, affichées dans les listes"

[fields.date]
type = "date"
required = true

[fields.image]
type = "image"

[fields.niveau]
label = "Difficulté"
type = "select"
default = "facile"
options = [
    { value = "facile", label = "Facile" },
    { value = "difficile", label = "Difficile" },
]
```

On n'écrit que ce qu'on veut changer. Un champ absent des pages existantes est ajouté au formulaire. La [référence](../reference/schema-toml.md) donne tous les types et toutes les propriétés.

## Ce qui mérite d'être décrit

- **Les images et les choix** : les types `image` et `select` ne se devinent pas.
- **Ce dont un template dépend.** Si `articles.html` suppose une date, `required = true` évite une page bancale.
- **Ce qui n'est pas évident**, avec `help`. Une phrase dans le formulaire vaut mieux qu'une page de mode d'emploi.
- **Ce qu'on ne doit pas toucher**, avec `hidden = true`.

## Bon à savoir

- Le fichier vaut pour toute la section, sous-sections comprises. Il est ignoré dans une sous-section.
- À la création d'une page, les champs obligatoires et ceux qui ont un `default` sont affichés ; les autres sont proposés sous « Ajouter un champ ». Les pages existantes ne changent pas.
- Les « Paramètres » d'une section proposent toujours son tri et le nombre de pages par liste.
- À la création d'une section, les champs proposés sont le tri, la pagination et ceux des autres sections de premier niveau.
- Un champ qui contient une table, ou une liste d'autre chose que des textes, n'est pas affiché.
- Le schéma est lu au lancement de `serve` et à chaque publication.
- `bascule validate` l'applique à toutes les pages. Rendre un champ obligatoire donne donc la liste de celles où il manque : c'est un bon moyen de compléter un site existant.
- `bascule serve` écrit ce qu'il a déduit dans `bascule.defaults.toml`. Ce fichier est là pour information, et réécrit à chaque fois.
