# Interface en ligne de commande

Bascule s'utilise via huit commandes : `build`, `validate`, `serve`, `init`, `create-admin`, `snapshot`, `restore` et `backup`.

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

## validate

Cherche les erreurs dans les fichiers du site, sans rien écrire. À lancer après avoir modifié un site à la main, ou en CI avant le build : contrairement à lui, elle échoue s'il y a une erreur.

```bash
bascule validate --root mon-site
```

```
content/blog/article.md:12 : erreur : lien cassé : @/blog/instalation
    → écrire @/blog/installation
content/docs : attention : section sans _index.md : son titre est le nom du dossier
    → créer content/docs/_index.md, avec un titre

1 erreur, 1 avertissement
```

**Options :**

| Option | Défaut | Description |
|--------|--------|-------------|
| `--root` | `.` | Racine du projet |

Une **erreur** empêche la publication, ou fait publier autre chose que ce qui est écrit. Un **avertissement** signale un oubli probable. Le code de sortie est `1` s'il y a au moins une erreur, `0` sinon.

`build` affiche les mêmes problèmes, sur la sortie d'erreur, mais publie quand même si c'est possible : une page au front matter illisible, par exemple, est absente du site. Publier depuis l'administration ouvre la liste des erreurs, sans les avertissements. Sont vérifiés :

- `site.toml` : syntaxe, réglages inconnus, valeurs impossibles, blocs stylés
- la structure de `content/` : noms réservés, adresses en double, fichiers ignorés, nombre de sections
- le front matter : syntaxe, type des champs, `content_source`, règles des `_schema.toml`
- le texte : liens, images et fichiers introuvables, liens vers un brouillon, blocs `:::` mal fermés ou inconnus, attributs sans effet, HTML (retiré au build)
- les templates : syntaxe, templates manquants, puis rendu de toutes les pages

Les liens écrits dans les templates et les adresses d'autres sites ne sont pas vérifiés.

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
