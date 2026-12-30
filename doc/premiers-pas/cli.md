# Interface en ligne de commande

Bascule s'utilise via sept commandes : `build`, `serve`, `init`, `create-admin`, `snapshot`, `restore` et `backup`.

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
| `--ui` | _(vide)_ | Relire l'interface d'administration depuis ce dossier (pour développer Bascule) |

Si le site n'a pas encore de compte, la commande affiche le code à donner pour [créer le premier](../administration/utilisateurs.md#création-du-premier-utilisateur).

Le serveur expose :

- `/admin/` — Interface d'administration, vers laquelle `/` redirige
- `/api/` — Requêtes des scripts de l'administration
- `/css/`, `/static/`, `/medias/` — Fichiers statiques du projet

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
| `minimal` | Le strict nécessaire : un menu, deux sections, un champ ajouté et un encadré |
| `blog` | Articles illustrés, thèmes, galerie paginée et flux Atom |
| `doc` | Menu latéral, sous-sections, sommaire de page et encadrés |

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

## snapshot

Enregistre l'état actuel du site dans son [historique](../administration/snapshots.md), ou liste les snapshots existants.

```bash
bascule snapshot --root mon-site --name "Avant refonte"
bascule snapshot list --root mon-site
```

**Options :**

| Option | Défaut | Description |
|--------|--------|-------------|
| `--root` | `.` | Racine du projet |
| `--name` | _(vide)_ | Nom du snapshot, qui sera alors toujours conservé |

**Options de `snapshot list` :**

| Option | Défaut | Description |
|--------|--------|-------------|
| `--root` | `.` | Racine du projet |
| `--limit` | `20` | Nombre de snapshots affichés |
| `--file` | _(vide)_ | Seulement les snapshots où ce fichier a changé |

## restore

Remet le site, ou un seul fichier, dans l'état d'un snapshot. Les options se placent avant le numéro.

```bash
bascule restore --root mon-site 12
bascule restore --root mon-site --file content/blog/article.md 12
```

**Options :**

| Option | Défaut | Description |
|--------|--------|-------------|
| `--root` | `.` | Racine du projet |
| `--file` | _(vide)_ | Restaurer seulement ce fichier |

L'état remplacé est lui-même enregistré : une restauration peut être annulée.

## backup

Copie l'historique du site, état actuel compris, dans un nouveau fichier.

```bash
bascule backup --root mon-site copie.db
```

**Options :**

| Option | Défaut | Description |
|--------|--------|-------------|
| `--root` | `.` | Racine du projet |

Pour la publication du site généré sur un hébergement réel, voir [Publication](../publication.md).
