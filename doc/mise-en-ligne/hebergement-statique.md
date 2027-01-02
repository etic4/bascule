# Héberger les fichiers

`public/` se dépose partout où l'on peut mettre des fichiers.

## Sur un serveur, avec rsync

```bash
bascule validate && bascule build
rsync -av --delete public/ moi@serveur:/var/www/atelier/
```

`--delete` retire du serveur les pages qui n'existent plus. Vérifiez bien le dossier d'arrivée la première fois, en ajoutant `--dry-run`.

Avec [Caddy](https://caddyserver.com), la configuration tient en quatre lignes, HTTPS compris :

```caddy
atelier-du-pignon.example {
	root * /var/www/atelier
	encode zstd gzip
	file_server
}
```

## Chez un hébergeur de sites statiques

Netlify, Cloudflare Pages, GitLab Pages et les autres savent construire le site à chaque `git push`. Bascule n'y est pas installé d'avance : il faut que l'exécutable soit disponible pendant la construction, [téléchargé](../premiers-pas/installer.md#télécharger) ou compilé dans une étape précédente. La commande est ensuite `bascule validate && bascule build`, et le dossier à publier, `public`.

Un exemple pour GitLab Pages, où le dépôt du site contient l'exécutable dans `outils/` :

```yaml
pages:
  image: debian:stable-slim
  script:
    - ./outils/bascule validate
    - ./outils/bascule build
  artifacts:
    paths:
      - public
  rules:
    - if: $CI_COMMIT_BRANCH == $CI_DEFAULT_BRANCH
```

`make build` produit un exécutable sans dépendance, qui fonctionne dans toute image Linux de la même architecture.

## Dans un sous-dossier du domaine

Sur GitHub Pages, GitLab Pages ou Codeberg Pages, un site de projet est servi par défaut dans un sous-dossier, comme `moi.github.io/atelier/`. Indiquez l'adresse complète dans `site.toml` :

```toml
base_url = "https://moi.github.io/atelier"
```

Rien d'autre ne change. Dans les pages et les templates, les liens s'écrivent toujours depuis la racine du site (`/journal/`, `/css/style.css`) : le build ajoute `/atelier` dans les fichiers qu'il produit. Le site construit ne fonctionne alors que dans ce sous-dossier.

Le build corrige les liens du HTML, ceux des balises `<style>` et ceux des fichiers `.css`. Il ne touche pas aux scripts : si l'un d'eux a besoin d'une adresse, donnez-la-lui dans la page, par un attribut `data-src` ou `data-href`, qui est corrigé comme les autres.

```html
<div id="carte" data-src="/static/points.json"></div>
```

## Des fichiers à la racine

Certains services attendent un fichier précis à la racine du site. Mettez-le dans un dossier `racine/`, à côté de `static/` : son contenu est copié tel quel dans `public/`, sous-dossiers et fichiers cachés compris.

```
racine/
├── robots.txt
├── .nojekyll                 GitHub Pages : publier sans passer par Jekyll
├── _redirects                Netlify, Cloudflare Pages, Codeberg Pages
└── .well-known/security.txt
```

Un élément qui porte le nom d'une section ou d'un fichier produit par le build, comme `index.html`, n'est pas copié. `bascule validate` le signale.

## La page « introuvable »

Si `templates/404.html` existe, le build en fait `public/404.html`. Le template reçoit `site` et `nav`, comme l'accueil, mais pas `page` :

```django
{% extends "base.html" %}

{% block content %}
<h1>Page introuvable</h1>
<p><a href="/">Retour à l'accueil</a></p>
{% endblock %}
```

GitHub Pages, GitLab Pages, Codeberg Pages, Netlify et Cloudflare Pages l'affichent d'eux-mêmes. Caddy a besoin de ces lignes, dans le bloc du site :

```caddy
handle_errors {
	@introuvable expression {err.status_code} == 404
	handle @introuvable {
		root * /var/www/atelier
		rewrite * /404.html
		file_server
	}
}
```
