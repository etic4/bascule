# Publier

```bash
bascule build --root mon-site
```

Le bouton « Publier » de l'administration fait la même chose, après avoir pris un snapshot.

## Ce que contient `public/`

```
public/
├── index.html
├── journal/
│   ├── index.html
│   └── regler-ses-freins/index.html
├── css/  static/  medias/
├── sitemap.xml
└── feed.xml        si generate_feed = true
```

Chaque page est un dossier contenant un `index.html`. C'est ce qui donne des adresses sans extension, avec tous les serveurs web.

## Ce qui se passe

- Tout est reconstruit à chaque fois. Seules les images déjà réduites sont réutilisées.
- Le site est préparé dans un dossier à part, puis mis à la place de l'ancien. Si le build échoue, l'ancien reste intact.
- Tout ce que vous auriez ajouté à la main dans `public/` disparaît.

## Avertissement ou échec

La plupart des problèmes n'empêchent pas la publication : lien cassé, image manquante, champ du mauvais type. Ils sont affichés, et le site est publié.

Le build s'arrête, avec le code 1, quand il ne sait pas quoi écrire : `site.toml` illisible, template nécessaire absent, erreur pendant le rendu d'une page.

Pour refuser de publier un site qui contient la moindre erreur, enchaînez les deux commandes :

```bash
bascule validate && bascule build
```

Avant une première mise en ligne, vérifiez `base_url` : `https://example.com` se retrouverait dans le sitemap et le flux.
