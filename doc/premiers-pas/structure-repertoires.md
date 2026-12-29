# Structure des répertoires

Un site Bascule suit une structure de répertoires simple et prévisible.

## Vue d'ensemble

```
mon-site/
├── site.toml              # Configuration du site
├── content/               # Contenu Markdown
│   ├── _index.md          # Page d'accueil
│   ├── blog/              # Section "blog"
│   │   ├── _index.md      # Métadonnées de la section
│   │   ├── premier-article.md
│   │   └── second-article.md
│   └── a-propos/          # Section "à propos"
│       └── _index.md
├── templates/             # Templates pongo2
│   ├── base.html          # Layout principal
│   ├── index.html         # Page d'accueil
│   ├── section.html       # Page de section
│   └── page.html          # Page individuelle
├── css/                   # Feuilles de style
│   └── style.css
├── static/                # Fichiers statiques (copiés tels quels)
├── medias/                # Images uploadées via l'admin
├── public/                # Site généré (sortie du build)
├── .bascule/                # Données internes
│   └── users.json         # Comptes utilisateurs (hashés)
└── bascule.defaults.toml    # Schéma détecté automatiquement
```

## Détail des répertoires

### `content/`

Contient le contenu du site en fichiers Markdown avec front matter TOML. Chaque sous-dossier est une **section**. Les fichiers `.md` à l'intérieur sont des **pages**.

Le fichier `_index.md` à la racine de `content/` définit la page d'accueil. Chaque section a aussi un `_index.md` pour ses métadonnées (titre, poids, contenu d'introduction).

### `templates/`

Templates au format pongo2 (syntaxe Jinja2). Quatre templates sont attendus :

- `base.html` — Layout de base avec les blocs `{% block %}` à surcharger
- `index.html` — Page d'accueil
- `section.html` — Affichage d'une section et liste de ses pages
- `page.html` — Affichage d'une page individuelle

Des templates spécifiques par section sont possibles : `blog.html` remplace `section.html` pour la section `blog/`, et `blog-page.html` remplace `page.html`.

### `css/`

Feuilles de style CSS. Référencées dans les templates via le filtre `static_url` :

```html
<link rel="stylesheet" href="{{ "css/style.css" | static_url }}">
```

### `static/`

Fichiers statiques copiés tels quels dans `public/static/` lors du build. Utile pour les fonts, favicons, scripts JS, etc.

### `medias/`

Images uploadées via l'interface d'administration. Lors du build, Bascule copie ces fichiers dans `public/medias/` et génère des variantes redimensionnées et des miniatures.

### `public/`

Répertoire de sortie du build. Contient le site statique prêt à être déployé. Regénéré intégralement à chaque build.

### `.bascule/`

Répertoire interne de Bascule, créé automatiquement. Contient les comptes utilisateurs (`users.json`, mots de passe sous forme de hash bcrypt) et l'[historique du site](../administration/snapshots.md) (`snapshots.db`).

### `.gitignore`

Bascule crée et maintient automatiquement un `.gitignore` pour exclure les fichiers générés et sensibles, au cas où vous placeriez le site dans un dépôt Git (Bascule lui-même n'utilise pas Git) :

```
public/
.preview/
.bascule/
bascule.defaults.toml
```
