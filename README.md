# Margo

Margo est un outil de creation et d'administration de sites statiques, distribue sous forme d'un binaire unique Go. Il integre un generateur de sites statiques (SSG), un serveur HTTP, une interface d'administration web (Margadmin), un systeme d'authentification et une synchronisation Git automatique.

---

## 1. Usage CLI local — Generation manuelle d'un site statique

**Contexte** : un developpeur ou integrateur veut creer et generer un site statique sur sa machine, sans interface graphique.

### Workflow

```bash
# Creer un nouveau site a partir d'un template
margo init --template blog mon-site

# Editer le contenu manuellement (fichiers markdown, templates, CSS)
cd mon-site
nano content/_index.md
nano content/a-propos/_index.md

# Generer le site statique
margo build --root mon-site.
```

### Ce qui se passe

- `margo init` cree l'arborescence complete du site (content/, templates/, css/, static/, site.toml) a partir d'un template embarque dans le binaire (minimal, doc ou blog).
- L'utilisateur edite les fichiers markdown (front matter TOML + contenu) et les templates (pongo2/Jinja2) avec son editeur de texte.
- `margo build` lit site.toml et le contenu, rend les templates, copie les assets et genere le site dans `public/` (HTML, CSS, sitemap.xml, flux Atom).

### Templates disponibles

| Template | Description |
|----------|-------------|
| `minimal` | Structure minimale : une page d'accueil, templates de base |
| `doc` | Site doc avec sections (accueil, a propos, activites), plusieurs pages |
| `blog` | Structure blog avec collection d'articles |

### Deploiement du resultat

Le dossier `public/` peut etre deploye manuellement sur n'importe quel hebergement statique (Netlify, Vercel, serveur web classique, etc.).

---

## 2. Usage local avec Margadmin — Edition visuelle

**Contexte** : un utilisateur (developpeur, redacteur, client) veut editer le contenu de son site via une interface web avec editeur WYSIWYG, sans toucher aux fichiers markdown.

### Workflow

```bash
# Creer un admin (une seule fois, interactif)
margo create-admin --root mon-site

# Lancer le serveur
margo serve --root mon-site --port 8090

# Ouvrir http://localhost:8090 dans le navigateur
```

### Ce qui se passe

- `margo create-admin` cree un compte admin (username + mot de passe bcrypt) stocke dans `.margo/users.json` (fichier local, ignore par git).
- `margo serve` demarre un serveur HTTP qui expose :
  - L'interface Margadmin (SPA Svelte 5, embarquee dans le binaire) sur `/`
  - L'API REST sur `/api/`
- L'utilisateur se connecte, edite les pages via l'editeur ProseMirror, gere les medias, et declenche les builds depuis l'interface.
- Chaque sauvegarde ecrit le fichier markdown sur disque, cree un commit Git et pousse en arriere-plan (si un remote est configure).

### Fonctionnalites de Margadmin

- Arborescence des sections et pages dans la barre laterale
- Editeur WYSIWYG avec blocs stylises (configures dans site.toml)
- Formulaire de front matter dynamique (champs detectes par introspection + surcharges via _schema.toml)
- Upload et gestion des medias (images avec redimensionnement automatique)
- Preview du rendu en temps reel
- Build et deploiement depuis l'interface
- Gestion des utilisateurs (admin uniquement)

### Visualiser le site build en local

Pour visualiser localement le site buildé dans public/
```bash
cd mon-site/public
python -m http.server
```

---

## 3. Installation distante simple sur VPS — Site unique

**Contexte** : un utilisateur veut heberger un seul site Margo sur un VPS avec l'interface Margadmin accessible en ligne.

### Architecture

```
VPS
├── /opt/sites/monsite.be/            # Clone Git du site
│   ├── site.toml
│   ├── content/
│   ├── templates/
│   ├── css/
│   ├── static/
│   ├── medias/
│   ├── ./margo/users.json                    # Comptes locaux (hors git)
│   └── public/                       # Site genere (hors git)
|   └── margo                         # Binaire Margo
├── /etc/systemd/system/
│   └── margo-monsite.service         # Service systemd
└── /etc/caddy/sites/
    └── monsite.be.caddy              # Config reverse proxy
```

### Service systemd

```ini
[Unit]
Description=Margo - monsite.be
After=network.target

[Service]
Type=simple
WorkingDirectory=/opt/sites/monsite.be
ExecStart=/opt/sites/monsite.be/margo serve --port 8090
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
	handle /_preview/* {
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
- Les routes `/api/*`, `/_preview/*` et `/admin`  sont redirigees vers le processus Margo.

### Synchronisation Git

- A la connexion de l'utilisateur : `git pull --rebase --autostash` automatique.
- A chaque sauvegarde : commit + push en arriere-plan.
- L'authentification Git est deleguee a SSH (cles de deploiement).

---

## Pile technique

| Composant | Technologie |
|-----------|-------------|
| Backend / SSG | Go, goldmark, pongo2, Echo v4 |
| Frontend (Margadmin) | Svelte 5, ProseMirror, Vite |
| Authentification | bcrypt, sessions en memoire, rate limiting |
| Templates | pongo2 (compatible Jinja2) |
| Front matter | TOML |
| Synchronisation | Git (pull/push via SSH) |
| Reverse proxy | Caddy (HTTPS automatique) |
| Services | systemd |
