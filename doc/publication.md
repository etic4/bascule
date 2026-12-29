# Publication

Bascule est un SSG : il génère un site statique complet dans le répertoire `public/`. Le déploiement vers un hébergement réel est un sujet infrastructure **hors du binaire bascule**.

## Générer le site

Deux façons équivalentes :

```bash
bascule build --root mon-site
```

Ou depuis l'interface d'administration, via le bouton **Publier** de la barre d'outils : il lance `ssg.Build()` in-process et met à jour le statut de publication affiché dans la sidebar.

Le résultat est déposé dans `public/` :

```
public/
├── index.html
├── css/
├── static/
├── medias/
├── sitemap.xml
├── feed.xml          # Si generate_feed = true
└── ...
```

## Héberger `public/`

Le contenu de `public/` est du HTML/CSS/JS pur, servi tel quel par n'importe quel serveur web.

### rsync vers un VPS

La méthode la plus simple pour un VPS personnel :

```bash
bascule build --root mon-site
rsync -avz --delete mon-site/public/ user@mon-serveur:/var/www/mon-site/
```

Côté serveur, un vhost Caddy minimal :

```
mon-site.example {
    root * /var/www/mon-site
    file_server
    encode zstd gzip
}
```

### Hook git post-receive

L'utilisateur fait `git push` vers un dépôt bare sur le serveur ; un hook `post-receive` déclenche `bascule build` puis copie dans le docroot. Zéro outil tiers, workflow git familier.

### GitHub Actions / GitLab CI

Un workflow CI qui clone le dépôt, télécharge le binaire bascule depuis les releases, exécute `bascule build`, et déploie :

- vers GitHub Pages via `actions/upload-pages-artifact` + `actions/deploy-pages`
- vers un VPS via `rsync` avec une clé SSH de déploiement
- vers S3/R2 via `aws s3 sync`

### Cloudflare Pages / Netlify / Vercel

Connecter le dépôt git, configurer :

- **Commande de build** : `bascule build`
- **Répertoire de sortie** : `public/`
- **Environnement** : télécharger le binaire bascule dans le script de build, ou le committer dans le dépôt

La plateforme gère HTTPS, CDN, previews de PR.

### Stockage objet + CDN

Pour un trafic important : `rclone sync public/ bucket:mon-site/` vers S3/R2/B2, servi derrière CloudFront/Bunny.

## Cas d'usage

| Besoin | Approche recommandée |
|--------|----------------------|
| Site perso sur VPS | rsync + Caddy |
| Open source + contributions | GitHub Actions → Pages ou Cloudflare Pages |
| Trafic important | Object storage + CDN |
| Workflow git pur | Hook post-receive sur un serveur bare |
