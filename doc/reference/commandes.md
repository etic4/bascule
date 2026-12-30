# Commandes

```
bascule <commande> [options] [argument]
```

Les options se placent avant l'argument. Toutes les commandes sauf `init` et `help` acceptent `--root <dossier>`, la racine du site, qui est par défaut le dossier courant. En cas d'échec, le code de sortie est 1.

## `init`

```
bascule init [--template minimal|blog|doc] <dossier>
```

Crée un site d'exemple. Le dossier doit être vide ou ne pas exister. Exemple par défaut : `minimal`.

## `build`

```
bascule build [--root <dossier>]
```

Affiche les problèmes du site, puis le construit dans `public/`. Les problèmes n'arrêtent pas la construction, sauf ceux qui empêchent d'écrire une page.

## `validate`

```
bascule validate [--root <dossier>]
```

Cherche les erreurs sans rien écrire. Code 1 s'il y a au moins une erreur, 0 s'il n'y a que des avertissements.

## `serve`

```
bascule serve [--root <dossier>] [--port 8090] [--ui <dossier>]
```

Lance l'administration sur `localhost`, et les snapshots automatiques. `--ui` relit les pages de l'administration depuis un dossier : cette option sert à développer Bascule lui-même.

## `create-admin`

```
bascule create-admin [--root <dossier>]
```

Demande un nom et un mot de passe, puis crée un administrateur. Si le serveur tourne, redémarrez-le ensuite.

## `snapshot`

```
bascule snapshot [--root <dossier>] [--name <nom>]
bascule snapshot list [--root <dossier>] [--limit 20] [--file <chemin>]
```

La première forme enregistre l'état du site, s'il a changé ou si un nom est donné. La seconde liste les snapshots, éventuellement ceux où un fichier a changé. Le chemin part de la racine du site : `content/journal/freins.md`.

## `restore`

```
bascule restore [--root <dossier>] [--file <chemin>] <numéro>
```

Remet un fichier, ou tout le site, dans l'état d'un snapshot. L'état actuel est enregistré avant.

## `backup`

```
bascule backup [--root <dossier>] <fichier>
```

Copie l'historique dans un fichier, qui ne doit pas exister. Fonctionne pendant que le serveur tourne.

## `licenses`

Affiche la licence de Bascule, puis celles des logiciels que contient l'exécutable.

## `help`

Affiche la liste des commandes.

## Variable d'environnement

`BASCULE_LOGIN_RATE_LIMIT` : nombre d'essais de connexion par minute et par adresse, 5 par défaut.
