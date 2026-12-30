# Mettre en forme

Bascule suit [CommonMark](https://commonmark.org/help/), la version normalisée de Markdown, et y ajoute les tableaux et quelques notations. Cette page donne l'essentiel ; la [référence](../reference/markdown.md) donne la syntaxe exacte et le HTML produit.

## L'ordinaire

```markdown
## Un titre

Un paragraphe avec du **gras**, de l'*italique* et du `code`.

- une liste
- à puces

1. une liste
2. numérotée

> Une citation.
```

Une ligne vide sépare deux paragraphes. Un simple retour à la ligne n'en crée pas.

Un tableau :

```markdown
| Pièce  |  Prix |
|--------|------:|
| Patins | 8 €   |
| Câble  | 4 €   |
```

Les deux-points de la deuxième ligne règlent l'alignement.

Du code, entre deux lignes de trois accents graves, avec le langage si on veut :

````markdown
```bash
bascule build
```
````

Le langage devient une classe, `language-bash`. Bascule ne colore pas le code : ajoutez pour cela un script comme Prism ou highlight.js dans vos templates.

## Surligner, souligner

```markdown
==surligné==, ==en vert=={#bbf7d0} et ++souligné++
```

## Encadrés et blocs

Deux notations se ressemblent, avec des usages différents.

Un **bloc stylé** porte un nom défini par le site :

```markdown
:::astuce
Un quart de tour à la fois.
:::
```

Son apparence est dans le CSS : la changer à un endroit change tous les blocs. C'est le bon choix pour ce qui revient souvent.

Un **encadré** porte ses couleurs avec lui :

```markdown
:::callout bg=#fdf0d9 border=#b86e00
Fermé le 1er mai.
:::
```

Il ne demande rien au site, mais chacun est à modifier un par un. À garder pour les cas uniques.

Les deux acceptent du Markdown à l'intérieur, mais pas un autre bloc. Pour définir un bloc stylé, voir [Le style](../templates/style.md).

## Pas de HTML

Les balises écrites dans un texte sont retirées, et `validate` les signale. C'est un choix : un texte sans HTML reste lisible dans l'éditeur visuel, et personne ne peut casser la mise en page ou insérer un script depuis l'administration. Une seule exception, l'alignement :

```markdown
<p style="text-align: center">Un paragraphe centré, avec du **gras**.</p>
```

Pour tout le reste (vidéo, formulaire, carte), mettez le HTML dans un template et ce qui varie dans un champ :

```html
{% if page.video %}
<video src="{{ page.video|media_url }}" controls></video>
{% endif %}
```

C'est ce qui remplace ici les shortcodes de Hugo et de Zola.
