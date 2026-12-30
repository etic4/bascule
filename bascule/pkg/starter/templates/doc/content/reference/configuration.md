+++
title = "Configuration"
weight = 10
resume = "Les réglages de site.toml."
+++

Les réglages du site sont dans `site.toml`, à la racine du projet.

## Site

- `title` : nom du site, dans l'en-tête et le titre des pages
- `base_url` : adresse publique, utilisée par `sitemap.xml` et le flux
- `description` : description du site pour les moteurs de recherche
- `language` : langue du contenu, `fr` par défaut

## Publication

Dans la table `[build]` :

- `output_dir` : dossier du site publié (`"public"` par défaut)
- `external_links_target_blank` : ouvre les liens externes dans un nouvel onglet (`true` par défaut)
- `generate_feed` : produit un flux Atom, `feed.xml` (`false` par défaut)
- `feed_limit` : nombre de pages dans le flux (`20` par défaut)
