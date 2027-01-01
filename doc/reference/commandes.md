# Commandes

```
bascule <commande> [options] [argument]
```

Dans les formes ci-dessous, ce qui est entre crochets est facultatif, et ce qui est entre `<` et `>` est à remplacer. Les options se placent avant ou après l'argument.

Les commandes agissent sur le site du dossier courant. `--root <dossier>` en désigne un autre : toutes l'acceptent, sauf `init`, `licenses` et `help`.

En cas d'échec, le code de sortie est 1.

## `help`

```
bascule help [<commande>]
```

Affiche la liste des commandes, ou les options et des exemples pour l'une d'elles. `bascule <commande> --help` fait de même.

```bash
bascule help
bascule help init
bascule help snapshot list
```

## `init`

```
bascule init [--template <nom>] <dossier>
```

Crée un site à partir d'un modèle. Le dossier est créé s'il n'existe pas. S'il existe, il doit être vide, fichiers cachés compris.

| Option | Rôle | Par défaut |
|--------|------|------------|
| `--template <nom>` | le modèle : `minimal`, `blog` ou `doc`, décrits dans [Choisir un point de départ](../demarrer/point-de-depart.md) | `minimal` |

```bash
# Un site minimal, dans mon-site/
bascule init mon-site

# Un blog, dans mon-blog/
bascule init --template blog mon-blog

# Une documentation, dans le dossier courant s'il est vide
bascule init --template doc .
```

## `build`

```
bascule build [--root <dossier>]
```

Affiche les problèmes du site, puis le construit dans `public/`. Les problèmes n'arrêtent pas la construction, sauf ceux qui empêchent d'écrire une page. Le site déjà construit n'est remplacé que si tout a réussi.

```bash
# Le site du dossier courant
bascule build

# Un site qui est ailleurs
bascule build --root mon-site

# Seulement s'il n'y a pas d'erreur
bascule validate && bascule build
```

## `validate`

```
bascule validate [--root <dossier>]
```

Cherche les erreurs sans rien écrire, et affiche pour chacune la correction à faire. Code 1 s'il y a au moins une erreur, 0 s'il n'y a que des avertissements.

```bash
bascule validate
bascule validate --root mon-site
```

## `serve`

```
bascule serve [--root <dossier>] [--port <numéro>] [--ui <dossier>]
```

Lance l'administration sur `localhost`, et les snapshots automatiques. Ctrl+C l'arrête. Le site publié n'est pas affiché.

| Option | Rôle | Par défaut |
|--------|------|------------|
| `--port <numéro>` | le port | `8090` |
| `--ui <dossier>` | relit les pages de l'administration dans ce dossier, pour développer Bascule lui-même | celles de l'exécutable |

```bash
# Le site du dossier courant, sur http://localhost:8090
bascule serve

# Un deuxième site en même temps, sur un autre port
bascule serve --root autre-site --port 8091
```

## `create-admin`

```
bascule create-admin [--root <dossier>]
```

Demande un nom et un mot de passe, visible pendant la saisie, puis crée un administrateur. Si le serveur tourne, redémarrez-le ensuite.

```bash
bascule create-admin
bascule create-admin --root mon-site
```

## `snapshot`

```
bascule snapshot [--root <dossier>] [--name <nom>]
```

Enregistre l'état du site, s'il a changé ou si un nom est donné.

| Option | Rôle | Par défaut |
|--------|------|------------|
| `--name <nom>` | nomme le snapshot, qui n'est alors jamais effacé | sans nom |

```bash
bascule snapshot
bascule snapshot --name "avant refonte"
```

## `snapshot list`

```
bascule snapshot list [--root <dossier>] [--limit <nombre>] [--file <chemin>]
```

Liste les snapshots, du plus récent au plus ancien, avec le numéro à donner à `restore`.

| Option | Rôle | Par défaut |
|--------|------|------------|
| `--limit <nombre>` | nombre de snapshots affichés | `20` |
| `--file <chemin>` | seulement ceux où ce fichier a changé ; le chemin part de la racine du site | tous |

```bash
# Les 5 derniers
bascule snapshot list --limit 5

# Les versions d'une page
bascule snapshot list --file content/journal/freins.md
```

## `restore`

```
bascule restore [--root <dossier>] [--file <chemin>] <numéro>
```

Remet tout le site, ou un fichier, dans l'état d'un snapshot. Pour tout le site, les fichiers ajoutés depuis sont supprimés. L'état actuel est enregistré avant. `public/` ne change pas : lancez `build` ensuite.

| Option | Rôle | Par défaut |
|--------|------|------------|
| `--file <chemin>` | ne restaure que ce fichier ; le chemin part de la racine du site | tout le site |

```bash
# Une seule page, comme dans le snapshot 12
bascule restore --file content/journal/freins.md 12

# Tout le site, puis sa reconstruction
bascule restore 12
bascule build
```

## `backup`

```
bascule backup [--root <dossier>] <fichier>
```

Prend un snapshot si quelque chose a changé, puis copie l'historique dans un fichier, qui ne doit pas exister. Fonctionne pendant que le serveur tourne. Les comptes n'y sont pas : voir [Sauvegarder](../maintenance/sauvegarder.md).

```bash
bascule backup ../sauvegarde.db

# Avec la date dans le nom
bascule backup --root mon-site mon-site-$(date +%F).db
```

## `licenses`

```
bascule licenses
```

Affiche la licence de Bascule, puis celles des logiciels que contient l'exécutable.

```bash
bascule licenses | less
```

## Variable d'environnement

`BASCULE_LOGIN_RATE_LIMIT` : nombre d'essais de connexion par minute et par adresse, 5 par défaut.

```bash
BASCULE_LOGIN_RATE_LIMIT=10 bascule serve
```
