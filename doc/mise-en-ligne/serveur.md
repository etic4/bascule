# Installer l'administration sur un serveur

Pour que d'autres écrivent en ligne, il faut un serveur Linux où Bascule tourne en permanence, derrière un serveur web. Les visiteurs ne passent jamais par Bascule : le serveur web leur donne directement les fichiers de `public/`.

```
visiteur   ─→  Caddy  ─→  public/
rédactrice ─→  Caddy  ─→  bascule serve, sur localhost:8090  ─→  content/, public/
```

Les commandes ci-dessous sont pour Debian ou Ubuntu, avec Caddy déjà installé et un nom de domaine qui pointe vers le serveur. Adaptez les noms `atelier` et `atelier-du-pignon.example`.

## 1. Un utilisateur et un dossier

Donnez au site son propre utilisateur, sans mot de passe ni accès à la connexion :

```bash
sudo useradd --system --create-home --home-dir /srv/atelier --shell /usr/sbin/nologin atelier
sudo chmod 755 /srv/atelier
```

Depuis votre machine, envoyez le site et l'exécutable, puis rangez-les :

```bash
rsync -av --exclude public --exclude .bascule mon-site/ moi@serveur:site-atelier/
scp bascule/bascule moi@serveur:bascule-nouveau
```

```bash
sudo cp -r ~/site-atelier /srv/atelier/site
sudo chown -R atelier: /srv/atelier
sudo install -m 755 ~/bascule-nouveau /usr/local/bin/bascule
sudo -u atelier bascule build --root /srv/atelier/site
```

L'utilisateur doit pouvoir écrire dans le dossier du site lui-même, pas seulement dans `content/` : une publication remplace le dossier `public/`.

## 2. Un service

Fichier `/etc/systemd/system/bascule-atelier.service` :

```ini
[Unit]
Description=Bascule - atelier-du-pignon.example
After=network.target

[Service]
User=atelier
WorkingDirectory=/srv/atelier/site
ExecStart=/usr/local/bin/bascule serve --port 8090
Restart=always

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now bascule-atelier
sudo journalctl -u bascule-atelier -n 20
```

Le journal affiche le code pour créer le premier compte. Il change à chaque démarrage, et ne sert plus dès qu'un compte existe.

## 3. Le serveur web

Dans `/etc/caddy/Caddyfile` :

```caddy
atelier-du-pignon.example {
	@bascule path /admin /admin/* /api/*
	handle @bascule {
		reverse_proxy localhost:8090
	}
	handle {
		root * /srv/atelier/site/public
		encode zstd gzip
		file_server
	}
	handle_errors {
		@introuvable expression {err.status_code} == 404
		handle @introuvable {
			root * /srv/atelier/site/public
			rewrite * /404.html
			file_server
		}
	}
}
```

La dernière partie affiche la page du site pour les adresses introuvables, si `templates/404.html` existe.

```bash
sudo caddy validate --config /etc/caddy/Caddyfile
sudo systemctl reload caddy
```

Seuls `/admin` et `/api` vont à Bascule. La racine est bien `public/`, et surtout pas le dossier du site, qui contient les brouillons et les comptes.

Caddy s'occupe du certificat HTTPS. Avec un autre serveur web, transmettez les en-têtes `X-Forwarded-Proto` et `X-Forwarded-For` : le premier réserve le cookie de session à HTTPS, le second limite les essais de mot de passe par visiteur.

## 4. Vérifier

- Le site s'affiche.
- `/admin/` demande de se connecter.
- Une modification enregistrée puis publiée apparaît sur le site.
- `https://atelier-du-pignon.example/site.toml` et `/.bascule/users.json` répondent 404.

Il reste à mettre en place une [sauvegarde](../maintenance/sauvegarder.md) : l'historique est sur le même disque que le site.

## Avec le script d'installation

Le [dépôt de Bascule](https://github.com/etic4/bascule) contient `deploiement/installer.sh`, qui fait cette installation depuis votre machine. Il demande Go, et un accès SSH au serveur en root ou avec `sudo` sans mot de passe :

```bash
deploiement/installer.sh --serveur root@serveur --domaine atelier-du-pignon.example --site mon-site --installer-caddy
```

Le site `atelier-du-pignon` a alors son utilisateur `bascule-atelier-du-pignon`, son dossier `/srv/bascule/atelier-du-pignon` et son service `bascule@atelier-du-pignon` ; `--nom` choisit un nom plus court. Un site déjà installé n'est jamais écrasé, et `--help` liste les options.

Le script publie à la racine du domaine : `output_dir` doit rester `public`, et `base_url` ne doit pas avoir de sous-dossier. Il a été essayé sur Debian 13.

## Plusieurs sites

Un processus par site, chacun avec son utilisateur, son service et son port. Ils peuvent partager l'exécutable.

## Sans rendre l'administration publique

Si une ou deux personnes à l'aise avec SSH suffisent, ne configurez pas `/admin` et `/api` dans Caddy, et passez par un tunnel :

```bash
ssh -L 8090:localhost:8090 moi@serveur
```

L'administration du serveur est alors sur <http://localhost:8090>, tant que la connexion reste ouverte.
