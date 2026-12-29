# API Build et Preview

Endpoints pour générer le site et prévisualiser le contenu.

## Build

```
POST /api/build
```

Déclenche un build complet du site. Le résultat est écrit dans le répertoire configuré par `output_dir` (par défaut `public/`). Le build rafraîchit aussi le schéma du site.

**Réponse :**

```json
{
  "status": "ok"
}
```

Le récapitulatif (`Build terminé : N sections, M pages`) est écrit dans les logs du serveur, pas dans la réponse.

## Preview d'une page

```
POST /api/preview
```

Génère le HTML d'une page en mémoire, sans écrire de fichier. Le rendu est celui du build : même template, mêmes menus, mêmes extensions Markdown. Une page en brouillon est rendue comme si elle était publiée ; les autres brouillons sont ignorés.

**Corps :**

```json
{
  "path": "blog/article-1.md",
  "front_matter": { "title": "Mon article" },
  "markdown": "Contenu en **Markdown** à prévisualiser."
}
```

- `path` : fichier de la page, relatif à `content/`. Il détermine le template : `_index.md` pour l'accueil, `blog/_index.md` pour une section, `blog/article-1.md` pour une page.
- `front_matter` et `markdown` : contenu à afficher, à la place de celui du fichier.

**Réponse :** la page HTML complète, renvoyée directement avec le type `text/html` (et non dans un objet JSON).

**Erreurs :** `404` si le fichier ne correspond à aucune page du site, `500` si le rendu échoue (template invalide, par exemple), avec le détail dans `error`.
