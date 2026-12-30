# Liens

Bascule offre deux fonctionnalités liées aux liens : la validation des liens internes et l'ouverture automatique des liens externes dans un nouvel onglet.

## Liens internes

Les liens internes utilisent le préfixe `@/` pour référencer d'autres pages ou sections du site :

```markdown
Voir la [page d'installation](@/guide/installation).
Consultez la [section blog](@/blog).
```

### Validation

`bascule validate`, et le build qui affiche les mêmes erreurs, vérifient que chaque lien interne mène à un contenu publié :

```
content/guide/demarrage.md:8 : erreur : lien cassé : @/guide/instalation
    → écrire @/guide/installation
```

Un lien vers un brouillon est aussi une erreur, puisque le brouillon n'est pas publié.

### Résolution des URLs

Le préfixe `@/` est remplacé par l'URL réelle de la page :

| Lien Markdown | URL générée |
|---------------|-------------|
| `@/` | `/` |
| `@/blog` | `/blog/` |
| `@/blog/mon-article` | `/blog/mon-article/` |
| `@/docs/guide/installation` | `/docs/guide/installation/` |

Le chemin correspond au chemin relatif dans `content/`, sans l'extension `.md` et sans `_index.md` pour les sections.

## Liens vers un titre

Chaque titre reçoit un identifiant tiré de son texte visible, sans accents ni ponctuation : `## Été ==chaud=={#ff0000}` donne `ete-chaud`. Un texte déjà pris reçoit un numéro : `ete-chaud-1`. Un titre aligné (`<h2 style="text-align: center">`) a aussi son identifiant.

```markdown
Voir [plus bas](#ete-chaud), ou [dans une autre page](/blog/un/#ete-chaud).
```

L'éditeur propose les titres de la page dans la fenêtre des liens, et corrige ces liens quand un titre change.

## Adresses retirées

Une adresse qui peut exécuter un script est remplacée par une adresse vide, pour les liens comme pour les images : `javascript:`, `vbscript:`, `file:` et `data:`. Seules les images `data:` en PNG, GIF, JPEG ou WebP sont gardées. `bascule validate` signale ces adresses.

## Liens externes

Par défaut, tous les liens commençant par `http://` ou `https://` reçoivent automatiquement les attributs `target="_blank"` et `rel="noopener"` :

```markdown
Voir le [site officiel de Go](https://go.dev).
```

Produit :

```html
Voir le <a href="https://go.dev" target="_blank" rel="noopener">site officiel de Go</a>.
```

### Désactiver le comportement

Ce comportement est activé par défaut. Pour le désactiver, modifier `site.toml` :

```toml
[build]
external_links_target_blank = false
```

Les liens externes seront alors rendus sans attributs supplémentaires.
