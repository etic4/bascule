# Bascule

Bascule est un outil de creation et d'administration de sites statiques, distribue sous forme d'un binaire unique Go. Il integre un generateur de sites statiques (SSG), un serveur HTTP, une interface d'administration web (administration), un systeme d'authentification et un historique du site.

---

## 1. Usage CLI local — Generation manuelle d'un site statique

**Contexte** : un developpeur ou integrateur veut creer et generer un site statique sur sa machine, sans interface graphique.

### Workflow

```bash
# Creer un nouveau site a partir d'un template
bascule init --template blog mon-site

# Editer le contenu manuellement (fichiers markdown, templates, CSS)
cd mon-site
nano content/_index.md
nano content/a-propos/_index.md

# Generer le site statique
bascule build --root mon-site.
```

### Ce qui se passe

- `bascule init` cree l'arborescence complete du site (content/, templates/, css/, static/, site.toml) a partir d'un template embarque dans le binaire (minimal, doc ou blog).
- L'utilisateur edite les fichiers markdown (front matter TOML + contenu) et les templates (pongo2/Jinja2) avec son editeur de texte.
- `bascule build` lit site.toml et le contenu, rend les templates, copie les assets et genere le site dans `public/` (HTML, CSS, sitemap.xml, flux Atom).

### Templates disponibles

| Template | Description |
|----------|-------------|
| `minimal` | Structure minimale : une page d'accueil, templates de base |
| `doc` | Site doc avec sections (accueil, a propos, activites), plusieurs pages |
| `blog` | Structure blog avec collection d'articles |

### Deploiement du resultat

Le dossier `public/` peut etre deploye manuellement sur n'importe quel hebergement statique (Netlify, Vercel, serveur web classique, etc.).

---

## 2. Usage local avec l'administration web — Edition visuelle

**Contexte** : un utilisateur (developpeur, redacteur, client) veut editer le contenu de son site via une interface web avec editeur WYSIWYG, sans toucher aux fichiers markdown.

### Workflow

```bash
# Creer un admin (une seule fois, interactif)
bascule create-admin --root mon-site

# Lancer le serveur
bascule serve --root mon-site --port 8090

# Ouvrir http://localhost:8090 dans le navigateur
# (sans compte, le terminal affiche un code pour creer le premier)
```

### Ce qui se passe

- `bascule create-admin` cree un compte admin (username + mot de passe bcrypt) stocke dans `.bascule/users.json` (fichier local).
- `bascule serve` demarre un serveur HTTP qui expose :
  - L'interface d'administration, embarquee dans le binaire, sur `/admin/`
  - Les requetes de ses scripts sur `/api/`
- L'utilisateur se connecte, edite les pages via l'editeur ProseMirror, gere les medias, et declenche les builds depuis l'interface.
- Chaque sauvegarde ecrit le fichier markdown sur disque ; un snapshot du site est pris quelques minutes plus tard.

### Fonctionnalites de l'administration web

- Arborescence des sections et pages dans la barre laterale
- Editeur WYSIWYG avec blocs stylises (configures dans site.toml)
- Formulaire de front matter dynamique (champs detectes par introspection + surcharges via _schema.toml)
- Upload et gestion des medias (images avec redimensionnement automatique)
- Preview du rendu en temps reel
- Build et deploiement depuis l'interface
- Historique : consultation et restauration des versions precedentes
- Gestion des utilisateurs (admin uniquement)

### Visualiser le site build en local

Pour visualiser localement le site buildé dans public/
```bash
cd mon-site/public
python -m http.server
```

---

## 3. Installation distante simple sur VPS — Site unique

**Contexte** : un utilisateur veut heberger un seul site Bascule sur un VPS avec l'interface d'administration accessible en ligne.

### Architecture

```
VPS
├── /opt/sites/monsite.be/            # Dossier du site
│   ├── site.toml
│   ├── content/
│   ├── templates/
│   ├── css/
│   ├── static/
│   ├── medias/
│   ├── .bascule/                     # Comptes et historique
│   └── public/                       # Site genere
|   └── bascule                         # Binaire Bascule
├── /etc/systemd/system/
│   └── bascule-monsite.service         # Service systemd
└── /etc/caddy/sites/
    └── monsite.be.caddy              # Config reverse proxy
```

### Service systemd

```ini
[Unit]
Description=Bascule - monsite.be
After=network.target

[Service]
Type=simple
WorkingDirectory=/opt/sites/monsite.be
ExecStart=/opt/sites/monsite.be/bascule serve --port 8090
Restart=always
User=www-data

[Install]
WantedBy=multi-user.target
```

### Configuration Caddy

```caddy
monsite.be {
	handle /api/* {
		reverse_proxy localhost:8090
	}
	route {
		root * /opt/sites/monsite.be/public
		try_files {path} {path}/index.html
		@notStatic not file
		reverse_proxy @notStatic localhost:8090
		file_server
	}

	header {
		X-Content-Type-Options "nosniff"
		X-Frame-Options "DENY"
		Referrer-Policy "strict-origin-when-cross-origin"
	}
}
```

- Caddy gere le HTTPS automatiquement (Let's Encrypt).
- Les fichiers statiques sont servis directement depuis `public/`.
- Les routes `/api/*` et `/admin` sont redirigees vers le processus Bascule.

### Historique et sauvegarde

- Bascule prend des snapshots du site apres chaque modification, y compris celles faites par SSH ou rsync.
- L'historique est sur le meme disque que le site : en copier regulierement une sauvegarde ailleurs avec `bascule backup` (voir [la documentation](doc/administration/snapshots.md)).

---

## Passer un site de Margo a Bascule

Margo est l'ancien nom de Bascule. Pour un site existant :

1. Arreter le service `margo` (les deux ne doivent pas tourner en meme temps).
2. Sauvegarder le dossier du site, y compris `.margo/` (comptes).
3. Installer le binaire `bascule` et adapter `ExecStart` dans le service systemd.
4. Demarrer le service. Au premier lancement, `.margo/` devient `.bascule/` et `margo.defaults.toml` devient `bascule.defaults.toml`. Les comptes sont conserves ; il faut se reconnecter.

Si la migration echoue, `bascule` affiche l'erreur et ne demarre pas. Pour revenir a Margo, renommer `.bascule/` en `.margo/`.

Bascule n'utilise plus Git : il ne fait plus ni pull, ni commit, ni push. Avant la migration, verifier que les derniers commits sont pousses et qu'aucun conflit n'est en cours. Le dossier `.git` est laisse tel quel. Les envois automatiques vers le depot distant cessent : prevoir une autre sauvegarde (`bascule backup`).

La configuration Caddy ne change pas si le port reste le meme.

---

## Pile technique

| Composant | Technologie |
|-----------|-------------|
| Backend / SSG | Go, goldmark, pongo2, Echo v4 |
| Administration | Pages generees par le serveur (html/template), modules JavaScript natifs, ProseMirror |
| Authentification | bcrypt, sessions en memoire, rate limiting |
| Templates | pongo2 (compatible Jinja2) |
| Front matter | TOML |
| Historique | SQLite (embarque) |
| Reverse proxy | Caddy (HTTPS automatique) |
| Services | systemd |
