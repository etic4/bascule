# Blocs stylés

Les blocs stylés permettent aux éditeurs de contenu d'appliquer des styles visuels prédéfinis (encadrés, alertes, mises en avant) sans écrire de code.

## Principe

Le créateur du site définit des styles de blocs dans `site.toml`. Chaque style associe un nom (utilisé dans le Markdown), un libellé (affiché dans l'éditeur) et une classe CSS :

```toml
[[block_styles]]
name = "note"
label = "Note"
class = "bloc-note"

[[block_styles]]
name = "avertissement"
label = "Avertissement"
class = "bloc-avertissement"
```

## Utilisation dans le Markdown

L'éditeur de contenu utilise la syntaxe fenced div :

```markdown
::: note
Ceci est une note informative.
:::

::: avertissement
Attention, cette opération est irréversible.
:::
```

## Rendu HTML

Chaque bloc est converti en un `<div>` avec la classe CSS correspondante :

```html
<div class="bloc-note">
  <p>Ceci est une note informative.</p>
</div>

<div class="bloc-avertissement">
  <p>Attention, cette opération est irréversible.</p>
</div>
```

## CSS à écrire

Les classes CSS doivent être définies dans `css/style.css` :

```css
.bloc-note {
    border-left: 4px solid #3b82f6;
    background: #eff6ff;
    padding: 1rem 1.5rem;
    margin: 1.5rem 0;
    border-radius: 0 4px 4px 0;
}

.bloc-avertissement {
    border-left: 4px solid #f59e0b;
    background: #fffbeb;
    padding: 1rem 1.5rem;
    margin: 1.5rem 0;
    border-radius: 0 4px 4px 0;
}
```

## Intégration dans l'éditeur

Dans l'interface d'administration, les blocs stylés sont disponibles via un menu déroulant dans la barre d'outils de l'éditeur ProseMirror. L'éditeur affiche le `label` de chaque style.

L'éditeur sélectionne le bloc et lui applique le style choisi. Le contenu est stocké en Markdown avec la syntaxe `::: name` / `:::`.

## Contenu riche dans les blocs

Le contenu à l'intérieur d'un bloc est du Markdown complet — paragraphes, listes, images, liens, mise en forme :

```markdown
::: note
**Prérequis :**

- Go 1.24+
- Node.js 18+

Consulter le [guide d'installation](@/guide/installation).
:::
```
