# Schémas

Le système de schémas contrôle comment les champs du front matter apparaissent dans l'interface d'administration. Bascule détecte automatiquement les champs par introspection du contenu, et permet de les personnaliser via des fichiers `_schema.toml`.

## Introspection automatique

Au démarrage du serveur, Bascule analyse tous les fichiers Markdown de `content/` et détecte les champs utilisés dans le front matter. Pour chaque section, il construit un schéma qui liste les champs et leur type inféré.

Le résultat est écrit dans `bascule.defaults.toml` (fichier généré, ne pas modifier manuellement).

### Inférence de type

Bascule déduit le type de chaque champ à partir de sa valeur :

| Valeur TOML | Type détecté |
|-------------|-------------|
| `"texte"` | `text` |
| `42` ou `3.14` | `number` |
| `true` / `false` | `boolean` |
| `["a", "b", "c"]` | `tags` |
| `"2025-03-15"` (clé contenant "date") | `date` |
| valeur de la clé `content_source` | `select` |

### Champs de base

Trois champs sont toujours présents dans le schéma, même s'ils ne sont pas utilisés dans le contenu :

**Pour les pages :**

| Champ | Type | Label | Propriétés |
|-------|------|-------|------------|
| `title` | text | Titre | Requis |
| `weight` | number | Ordre | Caché |
| `draft` | boolean | Brouillon | Défaut : `false` |

**Pour les sections :**

| Champ | Type | Label | Propriétés |
|-------|------|-------|------------|
| `title` | text | Titre | Requis |
| `weight` | number | Ordre | Caché |

## Personnalisation avec `_schema.toml`

Pour contrôler l'apparence et le comportement des champs dans l'éditeur, créer un fichier `_schema.toml` dans le dossier de la section :

```
content/
└── blog/
    ├── _index.md
    ├── _schema.toml    # Personnalisation du schéma
    └── article.md
```

### Exemple

```toml
[fields.title]
label = "Titre de l'article"
required = true

[fields.date]
label = "Date de publication"
type = "date"
required = true

[fields.author]
label = "Auteur"
placeholder = "Prénom Nom"

[fields.tags]
label = "Étiquettes"
type = "tags"

[fields.weight]
hidden = true
```

### Fusion par propriété

Le `_schema.toml` ne remplace pas le schéma détecté — il le complète, propriété par propriété. Si une propriété n'est pas spécifiée dans l'override, la valeur détectée ou par défaut est conservée.

Cela permet de ne spécifier que ce qu'on veut changer :

```toml
[fields.date]
required = true   # Seul "required" est modifié, le type "date" détecté est conservé
```

Un champ défini dans `_schema.toml` mais absent du contenu est ajouté au schéma. C'est utile pour préparer des champs avant qu'ils soient utilisés.

## Types de champs

| Type | Rendu dans l'éditeur | Valeur TOML |
|------|---------------------|-------------|
| `text` | Champ texte simple | `"valeur"` |
| `number` | Champ numérique | `42` |
| `date` | Sélecteur de date | `"2025-03-15"` |
| `boolean` | Case à cocher | `true` / `false` |
| `image` | Nom du fichier, et bouton pour le choisir dans la galerie | `"photo.jpg"` |
| `select` | Menu déroulant | `"option1"` |
| `tags` | Éditeur de tags | `["tag1", "tag2"]` |

## Propriétés des champs

| Propriété | Type | Description |
|-----------|------|-------------|
| `type` | string | Type du champ (voir tableau ci-dessus) |
| `label` | string | Libellé affiché dans le formulaire |
| `required` | bool | Rend le champ obligatoire : l'éditeur refuse d'enregistrer la page tant qu'il est vide. Sans effet sur une case à cocher ou un champ caché |
| `default` | any | Valeur écrite dans les pages créées depuis l'administration. Les pages existantes ne changent pas |
| `placeholder` | string | Texte indicatif dans le champ vide |
| `help` | string | Texte d'aide sous le champ |
| `hidden` | bool | Cache le champ dans le formulaire (utile pour `weight`) |
| `options` | array | Liste d'options pour les champs `select` |

### Options pour les champs `select`

```toml
[fields.categorie]
type = "select"
label = "Catégorie"
options = [
    { value = "tech", label = "Technologie" },
    { value = "design", label = "Design" },
    { value = "business", label = "Business" },
]
```

### Auto-complétion des tags

Pour les champs de type `tags`, Bascule collecte automatiquement toutes les valeurs utilisées dans les pages existantes et les propose en auto-complétion dans l'éditeur.
