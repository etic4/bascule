# Interface en ligne de commande

Bascule s'utilise via quatre commandes : `build`, `serve`, `init` et `create-admin`.

## build

Génère le site statique dans le répertoire `public/`.

```bash
bascule build --root mon-site
```

**Options :**

| Option | Défaut | Description |
|--------|--------|-------------|
| `--root` | `.` | Racine du projet |

Le build lit `site.toml`, convertit le contenu Markdown en HTML, applique les templates, copie les fichiers statiques (`static/`, `css/`, `medias/`), et génère le sitemap et le flux Atom (si activé).

## serve

Démarre le serveur d'administration. L'interface est accessible à `http://localhost:<port>/`.

```bash
bascule serve --root mon-site --port 8090
```

**Options :**

| Option | Défaut | Description |
|--------|--------|-------------|
| `--root` | `.` | Racine du projet |
| `--port` | `8090` | Port d'écoute |
| `--frontend` | _(vide)_ | Répertoire du frontend SPA (optionnel, pour le développement) |

Le serveur expose :

- `/` — Interface d'administration (SPA embarquée ; servie en repli sur tout chemin non réservé, par ex. `/admin/`)
- `/api/` — API REST pour l'administration
- `/css/`, `/static/`, `/medias/` — Fichiers statiques du projet
- `/_preview/` — Prévisualisation du site

## init

Crée un nouveau site à partir d'un template de démarrage.

```bash
bascule init --template blog mon-site
```

**Options :**

| Option | Défaut | Description |
|--------|--------|-------------|
| `--template` | `minimal` | Template de démarrage |

**Templates disponibles :**

| Template | Description |
|----------|-------------|
| `minimal` | Site minimal avec une seule section |
| `blog` | Blog avec champs personnalisés (date, auteur, tags) |
| `doc` | Site de documentation avec guide et référence |

Après création, lancer le serveur :

```bash
bascule serve --root mon-site
```

## create-admin

Crée un compte administrateur en ligne de commande. Utile pour la configuration initiale sans passer par l'interface web.

```bash
bascule create-admin --root mon-site
```

La commande demande un nom d'utilisateur et un mot de passe de manière interactive. Le mot de passe est hashé avec bcrypt (coût 12).

**Options :**

| Option | Défaut | Description |
|--------|--------|-------------|
| `--root` | `.` | Racine du projet |

Pour la publication du site généré sur un hébergement réel, voir [Publication](../publication.md).
