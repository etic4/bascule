# Paramètres

L'interface d'administration permet aux administrateurs de consulter les informations du site.

## Informations du site

La page de paramètres affiche le schéma complet du site :

- **Sections détectées** — Liste des sections avec leurs champs
- **Champs de chaque section** — Types, labels, options
- **Tags collectés** — Liste globale des tags présents dans le contenu

Ces informations sont issues de l'introspection automatique et des éventuels `_schema.toml`.

## Publication

Bascule n'inclut plus de mécanisme de déploiement distant. La publication se résume à un rebuild local via le bouton **Publier** de la barre d'outils (ou `bascule build` en ligne de commande). Le contenu de `public/` est ensuite à déposer sur l'hébergement de votre choix.

Voir [Publication](../publication.md) pour les recettes de déploiement recommandées.
