# Filtres

Bascule enregistre des filtres pongo2 personnalisés en plus des filtres intégrés (comme `safe`, `length`, `default`).

## `static_url`

Convertit un chemin relatif en URL absolue depuis la racine du site :

```html
<link rel="stylesheet" href="{{ "css/style.css" | static_url }}">
```

Produit : `/css/style.css`

Le filtre se contente d'ajouter un `/` initial si le chemin n'en a pas déjà un. Il n'ajoute pas de préfixe `base_url`.

## `media_url`

Retourne l'URL d'un fichier dans `medias/` :

```html
<img src="{{ "photo.jpg" | media_url }}" alt="">
```

Produit : `/medias/photo.jpg`

Le préfixe `/medias/` est ajouté si le chemin ne commence pas déjà par `/`.

## `thumb_url`

Retourne l'URL de la miniature d'une image :

```html
<img src="{{ "photo.jpg" | thumb_url }}" alt="">
```

Produit : `/medias/photo-thumb.jpg`

Le suffixe `-thumb` est ajouté avant l'extension du fichier.

## `excerpt`

Extrait les premiers caractères d'un contenu HTML en supprimant les balises :

```html
<p>{{ page.content | excerpt }}</p>        {# 200 caractères par défaut #}
<p>{{ page.content | excerpt:150 }}</p>    {# 150 caractères #}
```

Le texte est tronqué proprement et terminé par `…` s'il dépasse la limite.

## `reading_time`

Estime le temps de lecture d'un contenu (basé sur 200 mots/minute) :

```html
<span>{{ page.content | reading_time }}</span>
```

Produit : `3 min`

Le minimum est toujours 1 minute.

## `safe`

Filtre intégré à pongo2 — affiche du HTML brut sans échappement :

```html
{{ page.content | safe }}
```

Indispensable pour afficher le contenu Markdown rendu en HTML. Sans `safe`, les balises HTML seraient échappées et visibles comme du texte.
