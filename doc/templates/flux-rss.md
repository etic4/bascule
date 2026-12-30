# Flux RSS

Bascule peut générer un flux Atom (`feed.xml`) contenant les derniers contenus publiés.

## Activer la génération

Dans `site.toml` :

```toml
[build]
generate_feed = true
feed_limit = 20
```

| Champ | Défaut | Description |
|-------|--------|-------------|
| `generate_feed` | `false` | Activer la génération du flux |
| `feed_limit` | `20` | Nombre maximum d'entrées dans le flux |

## Fichier généré

Le flux est généré dans `public/feed.xml` au format Atom. Il rassemble toutes les pages du site (sections et sous-sections confondues), de la plus récente à la plus ancienne d'après leur champ `date`, et n'en garde que `feed_limit`. Les pages sans date viennent ensuite, dans l'ordre des sections ; leur date de mise à jour dans le flux est celle de la publication.

## Lier le flux dans les templates

Ajouter la balise `<link>` dans le `<head>` de `base.html` :

```html
<link rel="alternate" type="application/atom+xml"
      title="{{ site.title }}" href="{{ "feed.xml" | static_url }}">
```

Les lecteurs RSS et les navigateurs détecteront automatiquement le flux.

## Sitemap

Indépendamment du flux RSS, Bascule génère toujours un fichier `sitemap.xml` contenant toutes les URLs du site (accueil, sections, pages, pages de pagination). Ce fichier est utile pour le référencement (SEO).
