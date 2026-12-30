# Lire un site existant

## Commencer par une copie

Copiez le site sur votre machine et n'essayez rien sur l'original :

```bash
rsync -av --exclude .bascule --exclude public moi@serveur:/srv/atelier/site/ atelier/
cd atelier
bascule validate
bascule build
```

Notez les erreurs que `validate` affiche dès maintenant : ce sont celles d'avant vous.

## Dans quel ordre lire

1. **`site.toml`** : le nombre de réglages donne une idée de la complexité. Repérez les `[[block_styles]]`, qui sont utilisés dans les textes.
2. **La liste des dossiers de `content/`**, pour les sections.
3. **La liste des fichiers de `templates/`**. Comparez-la à la précédente : `agenda.html` et `agenda-page.html` disent que la section `agenda` a une présentation à elle. Ce qui n'a pas de template à son nom utilise `section.html` et `page.html`.
4. **`templates/base.html`**, pour les blocs que les autres remplissent.
5. **Les `_schema.toml`**, qui documentent les champs.

## De l'écran au fichier

Partez de l'adresse. Pour `/agenda/fete-du-velo/` :

- le texte est dans `content/agenda/fete-du-velo.md` ;
- le HTML autour est dans `agenda-page.html`, ou `page.html` s'il n'existe pas ;
- l'en-tête et le pied sont dans le fichier que ce template étend.

Pour un élément précis, cherchez sa classe CSS dans `templates/` avec l'inspecteur du navigateur et `grep` :

```bash
grep -rn "carte-evenement" templates css
```

Si elle n'y est pas, elle vient d'un bloc du texte : cherchez dans `site.toml`.

## Quels champs sont lus

```bash
grep -rnoE "(page|section|p|s)\.[a-z_]+" templates | sort -u
```

La liste contient les variables de Bascule (`title`, `url`, `content`, `pages`…) et les champs propres au site. Pour savoir quelles pages en remplissent un :

```bash
grep -rln "^lieu = " content
```

## Ce qui mérite une vérification

- **Des noms de section écrits dans les templates**, comme `{% if s.name == "journal" %}`. Renommer le dossier viderait la liste, sans erreur.
- **Des templates orphelins**, dont la section n'existe plus.
- **Des liens écrits en dur**, `href="/contact/"`. `validate` contrôle les textes, pas les templates.
