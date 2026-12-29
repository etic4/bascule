+++
title = "Démarrage rapide"
weight = 2
+++

## Créer un nouveau site

```
bascule init --template doc mon-site
cd mon-site
```

## Lancer le serveur de développement

```
bascule serve
```

Ouvrez votre navigateur à l'adresse indiquée pour voir votre site.

## Ajouter du contenu

Créez un fichier Markdown dans le dossier `content/` avec un front matter TOML :

```
+++
title = "Ma page"
weight = 1
+++

Le contenu de ma page ici.
```
