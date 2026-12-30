# Héberger les fichiers

`public/` se dépose partout où l'on peut mettre des fichiers. Une seule contrainte : le site doit être à la racine d'un domaine, car ses liens commencent par `/`.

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

Netlify, Cloudflare Pages, GitLab Pages et les autres savent construire le site à chaque `git push`. Bascule n'y est pas installé d'avance : il faut que l'exécutable soit disponible pendant la construction, compilé dans une étape précédente ou téléchargé depuis un endroit à vous. La commande est ensuite `bascule validate && bascule build`, et le dossier à publier, `public`.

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

Sur GitHub Pages et GitLab Pages, un site de projet est servi par défaut dans un sous-dossier, comme `moi.github.io/atelier/`. Les liens y seraient cassés. Utilisez un domaine à vous, ou le dépôt spécial qui correspond à la racine.

## Des fichiers à la racine

Certains services attendent un fichier précis à la racine : `robots.txt`, `404.html`, `_redirects`, `CNAME`. Bascule n'a pas de dossier pour eux, puisque `static/` devient `/static/`. Copiez-les après le build :

```bash
bascule build && cp racine/* public/
```

Le nom `racine/` est libre. Cette étape n'existe pas quand on publie depuis l'administration : sur votre propre serveur, réglez plutôt ces cas dans la configuration du serveur web.
