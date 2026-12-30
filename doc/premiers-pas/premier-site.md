# Un premier site

## Créer

```bash
bascule init mon-site
cd mon-site
```

`init` copie un petit site d'exemple. Il contient ceci :

```
mon-site/
├── site.toml               réglages du site
├── content/
│   ├── _index.md           l'accueil
│   ├── a-propos/
│   │   └── _index.md       une section sans page
│   └── notes/
│       ├── _index.md       une section
│       ├── _schema.toml    pour l'administration, à ignorer pour l'instant
│       ├── premiere-note.md
│       └── deuxieme-note.md
├── css/style.css
└── templates/
    ├── base.html           ce que toutes les pages ont en commun
    ├── index.html          l'accueil
    ├── section.html        une section
    └── page.html           une page
```

## Construire et regarder

```bash
bascule build
```

```
Build terminé : 2 sections, 2 pages → public/
```

Il faut un serveur web pour regarder le résultat, car les adresses commencent par `/` et ne fonctionnent pas en ouvrant un fichier directement. Dans un deuxième terminal, toujours depuis `mon-site` :

```bash
python3 -m http.server --directory public
```

Le site est sur <http://localhost:8000>. Laissez ce serveur tourner. N'importe quel autre convient, tant qu'il sert le dossier `public`.

## Modifier un texte

Ouvrez `content/notes/premiere-note.md`, changez `title` et une phrase, puis :

```bash
bascule build
```

Rechargez la page. Le nouveau titre apparaît sur la page, mais aussi sur l'accueil et dans la liste des notes : ces trois endroits lisent le même champ.

## Ajouter une page

Créez `content/notes/troisieme-note.md` :

```markdown
+++
title = "Troisième note"
weight = 30
resume = "Écrite à la main."
+++

Un paragraphe, puis une liste :

- un élément ;
- un autre, avec un lien vers la [première note](@/notes/premiere-note).
```

Après un build, elle est sur <http://localhost:8000/notes/troisieme-note/> et dans les listes. Aucun menu à mettre à jour : `templates/section.html` parcourt les pages de la section, triées par `weight`.

## Se tromper

Dans cette page, remplacez `premiere-note` par `premier-note` et relancez le build :

```
content/notes/troisieme-note.md:10 : erreur : lien cassé : @/notes/premier-note
    → écrire @/notes/premiere-note

1 erreur, 0 avertissement
Build terminé : 2 sections, 3 pages → public/
```

Le site est construit quand même, avec le lien cassé. Bascule signale ce qui ne va pas mais laisse décider. Pour chercher les erreurs sans construire, la commande est `bascule validate`. Corrigez le lien.

## Toucher à l'apparence

Deux endroits :

- `css/style.css` pour les couleurs, les polices et les espacements ;
- `templates/` pour le HTML. Essayez d'ajouter un mot dans le `<footer>` de `templates/base.html` : il apparaît sur toutes les pages.

## Ouvrir l'administration

```bash
bascule serve
```

```
Bascule serve sur http://localhost:8090/
Aucun compte n'existe. Code pour créer le premier : K7QF-3MXT
```

Ouvrez <http://localhost:8090>, entrez le code affiché dans votre terminal et choisissez un nom et un mot de passe. Dans « Contenu », ouvrez une note, modifiez-la, puis « Enregistrer » : le fichier Markdown a changé sur votre disque. « Publier » lance le même build que tout à l'heure.

## Et maintenant

Vous avez vu toute la boucle : modifier un fichier, construire, regarder. Le [tutoriel](../tutoriel/README.md) repart d'un dossier vide pour que chaque fichier du site d'exemple devienne évident. Si vous préférez partir d'un exemple et l'adapter, passez à [Choisir un point de départ](../demarrer/point-de-depart.md).
