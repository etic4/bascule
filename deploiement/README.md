# Installer un site sur un serveur

`installer.sh` prépare un site Bascule et son administration sur un serveur Linux avec systemd et Caddy. Il se lance sur le serveur, avec un compte ordinaire. Il n'utilise jamais `sudo` : il écrit dans un seul dossier de ce compte, puis affiche les commandes à lancer soi-même pour le service et pour Caddy.

Pour comprendre ce que ces réglages font, ou tout installer à la main, voir [Installer l'administration sur un serveur](../doc/mise-en-ligne/serveur.md).

## Ce qu'il faut

- Un serveur x86-64 ou ARM 64 bits. Le script a été essayé sur Debian 13.
- Un compte ordinaire sur ce serveur. Le service tournera sous ce compte.
- `sudo`, avec ce compte ou un autre, pour les dernières étapes.
- Un nom de domaine qui pointe vers le serveur, et les ports 80 et 443 ouverts.

## Installer

Sur le serveur :

```bash
curl -fLO https://github.com/etic4/bascule/releases/latest/download/installer.sh
bash installer.sh
```

Le script demande le domaine, un nom court et le dossier du site. Tout peut aussi se donner en options :

```bash
# Un nouveau site, à partir d'un modèle
bash installer.sh --domaine exemple.org --modele blog

# Un site déjà écrit, copié d'abord sur le serveur
bash installer.sh --domaine exemple.org --site ~/mon-site --www
```

Pour envoyer un site depuis votre machine :

```bash
rsync -av --exclude public --exclude .bascule mon-site/ moi@serveur:mon-site/
```

`bash installer.sh --help` donne la liste des options.

Le site est publié à la racine du domaine : dans `site.toml`, `output_dir` doit rester `public`, et `base_url` ne doit pas avoir de sous-dossier.

## Terminer, avec `sudo`

Le script affiche les commandes exactes, avec les bons chemins. Selon ce qui est déjà en place, il s'agit de :

1. **installer le service** : copier l'unité dans `/etc/systemd/system/`, puis la démarrer ;
2. **laisser Caddy atteindre le site** : `chmod o+x` sur le dossier personnel, s'il est fermé. Avec `--dossier`, le site peut aller ailleurs, par exemple dans un dossier de `/srv` qui appartient à votre compte ;
3. **installer Caddy**, s'il manque ;
4. **ajouter le site à Caddy** : copier le bloc dans `/etc/caddy/sites/`, importer ce dossier dans le `Caddyfile`, vérifier et recharger ;
5. **créer le premier compte**, avec le code affiché dans le journal du service.

Les deux fichiers à copier sont dans `~/bascule-sites/config/<nom>/` : lisez-les avant. Pour savoir où vous en êtes, relancez le script, qui n'affiche que les étapes restantes :

```bash
bash installer.sh --nom exemple
```

## Ce qui est écrit

```
~/bascule-sites/
├── bin/bascule               l'exécutable, commun à tous les sites
├── config/exemple/           réglages, unité systemd et bloc Caddy
└── sites/exemple/            le site, ses comptes et son historique
```

Relancer le script est sans risque. Un site existant n'est jamais écrasé ni supprimé. Les fichiers de `config/` sont réécrits à partir des réglages : s'ils changent, la version précédente est gardée avec l'extension `.precedent`.

Les commandes de Bascule se lancent avec le même compte, sans `sudo` :

```bash
~/bascule-sites/bin/bascule validate --root ~/bascule-sites/sites/exemple
```

Tous les sites d'un même compte lui appartiennent, mais le service de l'un ne voit pas les autres. Pour les séparer davantage, utilisez un compte par site. Mieux vaut aussi que ce compte n'ait pas `sudo`.

## Changer le domaine ou le port

```bash
bash installer.sh --nom exemple --domaine nouveau.org --port 8095
```

Le script réécrit les deux fichiers et affiche les commandes pour les remettre en place. Corrigez aussi `base_url` dans `site.toml`.

## Mettre Bascule à jour

```bash
bash installer.sh --mise-a-jour
```

La dernière version est téléchargée, contrôlée et installée. Le script affiche ensuite la commande qui redémarre les services, et celle qui revient à la version précédente. `--version v0.1.0` en choisit une autre, `--binaire fichier` utilise un exécutable compilé par vous.

## Désinstaller

```bash
bash installer.sh --desinstaller --nom exemple
```

1. Tant que le service ou le bloc Caddy est en place, le script affiche les commandes `sudo` qui les retirent, et ne modifie rien.
2. Relancé ensuite, il retire les réglages du site, et l'exécutable si aucun autre site ne l'utilise.

Le dossier du site est toujours gardé. Le script donne la commande pour le supprimer.
