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

## Preview complète du site

```
POST /api/preview-build
```

Génère le site complet dans `.preview/` avec le préfixe d'URL `/_preview/`. Le résultat est accessible à `http://localhost:<port>/_preview/`.

**Corps (optionnel) :** `path`, `front_matter` et `body` permettent de prévisualiser une version non enregistrée du fichier indiqué ; sans corps, le site est généré tel quel (brouillons inclus).

**Réponse :**

```json
{
  "status": "ok"
}
```

Le répertoire `.preview/` est servi avec les en-têtes `Cache-Control: no-store` pour forcer le rechargement à chaque preview.

Cette méthode est plus lente qu'un preview de page individuelle, mais permet de vérifier la navigation, les liens internes et le rendu global du site.
