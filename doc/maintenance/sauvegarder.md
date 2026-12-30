# Sauvegarder

Deux fichiers suffisent pour reconstruire un site : la copie de l'historique, qui contient tout le contenu et ses versions, et `users.json`, qui contient les comptes.

```bash
bascule backup --root mon-site copie.db
```

`backup` prend un snapshot si quelque chose a changé, puis copie la base. Il refuse d'écraser un fichier existant. N'utilisez pas `cp` à la place : si le serveur est en train d'écrire, la copie peut être incomplète.

## Depuis une autre machine

Une sauvegarde rangée sur le même serveur disparaît avec lui. Ce script se lance depuis une autre machine, par exemple chaque nuit avec cron :

```bash
#!/bin/sh
set -e
jour=$(date +%F)
site=/srv/atelier/site

ssh root@serveur "cd $site && rm -f .bascule/copie.db && sudo -u atelier bascule backup .bascule/copie.db"
scp "root@serveur:$site/.bascule/copie.db" "atelier-$jour.db"
scp "root@serveur:$site/.bascule/users.json" "atelier-$jour-comptes.json"
ssh root@serveur "rm $site/.bascule/copie.db"
```

La copie passe par `.bascule/`, que le serveur web ne publie pas. Rangez-la dans un endroit privé : elle contient les brouillons.

## Reconstruire un site

```bash
mkdir -p nouveau-site/.bascule
cp atelier-2026-03-14.db nouveau-site/.bascule/snapshots.db
cp atelier-2026-03-14-comptes.json nouveau-site/.bascule/users.json
bascule snapshot list --root nouveau-site
bascule restore --root nouveau-site 42
bascule build --root nouveau-site
```

`42` est le numéro du dernier snapshot de la liste. Sans le fichier des comptes, créez-en un avec `bascule create-admin`.

Faites cet essai une fois, tout de suite, pendant que rien ne presse. Une sauvegarde qu'on n'a jamais restaurée n'est qu'une hypothèse.
