# Présentation

Bascule est un outil de publication web tout-en-un. Il combine un générateur de site statique (SSG) et une interface d'administration avec éditeur WYSIWYG — le tout dans un binaire unique Go, sans dépendance externe.

## Philosophie

Bascule part d'un constat simple : les générateurs de sites statiques comme Hugo ou Zola produisent des sites rapides et sécurisés, mais restent des outils de développeur. Pour qu'un client puisse modifier son contenu, il faut ajouter un CMS headless, configurer une API, gérer l'hébergement séparément.

Bascule réunit tout dans un seul outil :

- **Un SSG complet** — Markdown, templates pongo2 (Jinja2), traitement d'images, flux RSS, sitemap
- **Un éditeur WYSIWYG** — Interface web pour modifier le contenu sans toucher au code
- **Un système d'authentification** — Gestion des utilisateurs avec rôles (admin, éditeur)
- **Un historique** — Versions précédentes des pages et du site, consultables et restaurables

## Pour qui ?

Bascule s'adresse aux développeurs web qui créent des sites pour des clients. Le développeur met en place le site (structure, templates, styles), puis transmet la main au client via l'interface d'administration.

Le client peut ensuite :

- Modifier les textes et images via l'éditeur visuel
- Ajouter des pages dans les sections existantes
- Publier les modifications en un clic

Le développeur garde le contrôle sur la structure, les templates et l'hébergement.

## Binaire unique

Bascule se compile en un seul exécutable qui embarque l'interface d'administration. Pas de Node.js, pas de serveur de base de données, pas de service externe. Un fichier à déployer, une commande pour démarrer.

## Ce qui le distingue

| | Hugo/Zola | CMS headless | Bascule |
|---|---|---|---|
| Sites statiques | Oui | Non | Oui |
| Éditeur visuel | Non | Oui | Oui |
| Binaire unique | Oui | Non | Oui |
| Sans serveur de base de données | Oui | Non | Oui |
