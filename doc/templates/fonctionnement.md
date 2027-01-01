# Comment un template est choisi

## La règle

| Pour afficher | Bascule cherche | puis, à défaut |
|---------------|-----------------|----------------|
| l'accueil | `index.html` | |
| la section `journal` | `journal.html` | `section.html` |
| une page de la section `journal` | `journal-page.html` | `page.html` |

Rien d'autre. Il n'y a pas de champ `template` à remplir dans une page, et l'ordre de recherche de Hugo, qui compte une douzaine d'étapes, tient ici en deux.

On commence donc avec `index.html`, `section.html` et `page.html`, et on ajoute un template au nom d'une section quand elle doit être différente. Si une seule page doit l'être, testez un champ dans le template : `{% if page.large %}`.

Une section nommée `index`, `section`, `page` ou `404` ne peut pas avoir de template à son nom, puisque ce fichier a déjà un rôle : elle utilise `section.html`.

Le nom est celui du dossier qui contient la page. Pour `content/manuel/roues/`, c'est `roues.html`.

## Les données disponibles

| Variable | Accueil | Section | Page |
|----------|:-------:|:-------:|:----:|
| `site`, les réglages | oui | oui | oui |
| `nav.sections`, tout le contenu | oui | oui | oui |
| `page`, la page affichée | l'accueil | | oui |
| `section`, la section affichée | | oui | celle de la page |
| `paginator`, une partie de liste | | si `paginate_by` | |

La [référence](../reference/variables.md) détaille chacune. Les champs que vous inventez s'y ajoutent : `page.niveau`, `section.couleur`.

`nav.sections` donne accès à tout le site, textes compris, depuis n'importe quel template. C'est par là que l'accueil affiche les derniers articles.

## Le langage en deux minutes

Afficher, avec ou sans filtre :

```html
{{ page.title }}
{{ page.title|upper }}
{{ page.content|excerpt:150 }}
```

L'argument d'un filtre suit deux-points, sans parenthèses.

Tester :

```html
{% if page.image %} … {% elif section.image %} … {% else %} … {% endif %}
{% if section.name == "journal" and not page.draft %} … {% endif %}
```

Répéter :

```html
{% for p in section.pages %}
    {{ forloop.Counter }}. {{ p.title }}
{% empty %}
    Rien pour l'instant.
{% endfor %}
```

Commenter : `{# invisible dans le HTML #}`.

## Ce qui surprend

**Le texte s'affiche avec ses balises.** `page.content` et `section.content` contiennent du HTML et demandent `|safe`. N'ajoutez pas `safe` ailleurs : un titre avec `<` ou `&` casserait la page.

**Un nom inconnu n'est pas une erreur.** `{{ page.titel }}` n'affiche rien, sans prévenir. Quand une valeur manque, vérifiez d'abord l'orthographe.

**`forloop.Counter` prend une majuscule**, comme `forloop.First` et `forloop.Last`. Écrit en minuscules, comme dans Django, il n'affiche rien.

**Une variable modifiée dans une boucle garde son ancienne valeur dehors.** `{% set %}` dans un `for` ne permet pas de compter ni d'accumuler.

**Un nombre décimal s'affiche avec six décimales** : `12.500000`. Écrivez `{{ page.prix|floatformat:2 }}`.

**Un élément précis d'une liste** s'écrit `section.pages.0`, pas `section.pages[0]`. Les crochets ne sont acceptés que dans une instruction, comme `{% with p=section.pages[0] %}`.

**Un template illisible peut être remplacé en silence.** Si `journal.html` contient une erreur de syntaxe, la section s'affiche avec `section.html`. Lisez la sortie du build, qui donne le fichier et la ligne.
