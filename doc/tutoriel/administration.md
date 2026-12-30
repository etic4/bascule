# Ouvrir l'administration

Quelqu'un d'autre va écrire des articles, sans installer d'éditeur ni apprendre le TOML.

## Lancer et créer un compte

```
bascule serve
```

Ouvrez <http://localhost:8090>. Le premier compte demande le code affiché dans le terminal : cela évite qu'un inconnu le crée avant vous, si le site est déjà en ligne.

Dans « Contenu », ouvrez « Régler ses freins ». L'éditeur montre le texte mis en forme, et le bloc « Astuce d'atelier » figure dans la barre d'outils, sous « Bloc stylé » ou « Blocs » selon la largeur de la fenêtre. « Aperçu de page » affiche à côté la page avec vos templates, à mesure que vous tapez.

## Aider à remplir les champs

La roue dentée (« Paramètres »), à côté du titre, ouvre les champs de la page. Bascule les a trouvés en lisant les articles, et a deviné leur type : un nombre pour `duree`, une liste pour `tags`. Il ne peut pas deviner que `niveau` n'a que trois valeurs, ni qu'une date est indispensable. On le lui dit. Fichier `content/journal/_schema.toml` :

```toml
[fields.date]
label = "Date"
type = "date"
required = true

[fields.duree]
label = "Durée, en minutes"
type = "number"

[fields.niveau]
label = "Difficulté"
type = "select"
default = "facile"
options = [
    { value = "facile", label = "Facile" },
    { value = "moyen", label = "Moyen" },
    { value = "difficile", label = "Difficile" },
]

[fields.tags]
label = "Thèmes"
type = "tags"
```

Ce fichier est lu au démarrage et à chaque publication. Cliquez sur « Publier », puis rouvrez l'article : la difficulté est un menu déroulant.

Le schéma ne vaut pas que pour l'administration. `bascule validate` l'applique aussi aux fichiers écrits à la main : `niveau = "facil"` devient une erreur.

## Écrire un article

Dans l'arbre du contenu, cliquez sur le `+` à droite de « Journal », puis sur « Nouvelle page ». Donnez-lui un titre, écrivez deux lignes, enregistrez. Regardez ensuite `content/journal/` : un fichier est apparu, avec la date du jour et la difficulté par défaut. Il n'y a rien d'autre à savoir : l'administration et votre éditeur de texte travaillent sur les mêmes fichiers.

Le site public, lui, ne change qu'après « Publier ».

Arrêtez le serveur avec `Ctrl+C`.

Suite : [Préparer la mise en ligne](mise-en-ligne.md).
