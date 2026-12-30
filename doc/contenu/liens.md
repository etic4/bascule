# Liens

Bascule offre deux fonctionnalités liées aux liens : la validation des liens internes et l'ouverture automatique des liens externes dans un nouvel onglet.

## Liens internes

Les liens internes utilisent le préfixe `@/` pour référencer d'autres pages ou sections du site :

```markdown
Voir la [page d'installation](@/guide/installation).
Consultez la [section blog](@/blog).
```

### Validation au build

Lors du build, Bascule vérifie que chaque lien interne pointe vers un contenu existant. Si une cible est introuvable, un avertissement est affiché :

```
Warning: lien interne cassé : @/guide/instalation (dans guide/demarrage.md)
```

Cela permet de détecter les liens cassés (fautes de frappe, pages supprimées) avant la publication.

`bascule validate` donne aussi la ligne et une correction, et signale les liens vers un brouillon, qui n'est pas publié.

### Résolution des URLs

Le préfixe `@/` est remplacé par l'URL réelle de la page :

| Lien Markdown | URL générée |
|---------------|-------------|
| `@/` | `/` |
| `@/blog` | `/blog/` |
| `@/blog/mon-article` | `/blog/mon-article/` |
| `@/docs/guide/installation` | `/docs/guide/installation/` |

Le chemin correspond au chemin relatif dans `content/`, sans l'extension `.md` et sans `_index.md` pour les sections.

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
