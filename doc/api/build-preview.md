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

Génère le HTML d'une page en mémoire, sans écrire de fichier. Utile pour prévisualiser les modifications avant sauvegarde.

**Corps :**

```json
{
  "path": "blog/article-1.md",
  "front_matter": { "title": "Mon article" },
  "markdown": "Contenu en **Markdown** à prévisualiser."
}
```

Le champ `markdown` contient le corps à rendre ; `front_matter` (optionnel) sert à renseigner le titre de la page.

**Réponse :** le HTML rendu, renvoyé directement avec le type `text/html` (et non dans un objet JSON) :

```html
<p>Contenu en <strong>Markdown</strong> à prévisualiser.</p>
```

Le rendu utilise les mêmes extensions Markdown que le build (blocs stylés, surlignage, liens, etc.).
