# Présentation de l'administration

Bascule inclut une interface d'administration web complète, embarquée dans le binaire. Elle permet de gérer le contenu, les médias et les utilisateurs depuis un navigateur.

## Accès

L'interface est accessible à `http://localhost:<port>/` après le lancement du serveur :

```bash
bascule serve --root mon-site --port 8090
```

Ouvrir `http://localhost:8090/` dans un navigateur.

## Premier lancement

Au premier lancement, si aucun utilisateur n'existe, Bascule affiche un assistant de configuration qui permet de créer le premier compte administrateur directement depuis le navigateur.

Alternativement, créer un admin en ligne de commande :

```bash
bascule create-admin --root mon-site
```

## Architecture technique

L'interface d'administration est une SPA (Single Page Application) construite avec Svelte 5. Elle communique avec le backend Go via une API REST sous `/api/`.

Le frontend est compilé et embarqué dans le binaire Go via `go:embed`. Aucune installation supplémentaire n'est nécessaire pour l'utiliser.

## Fonctionnalités

| Fonctionnalité | Description |
|----------------|-------------|
| **Éditeur WYSIWYG** | Éditeur visuel ProseMirror pour le Markdown |
| **Gestion des médias** | Upload, édition et insertion d'images |
| **Gestion des utilisateurs** | Création de comptes avec rôles (admin, éditeur) |
| **Build et preview** | Génération du site et prévisualisation |
| **Publication** | Bouton « Publier » qui relance le build et affiche le statut des pages |
| **Journal d'activité** | Dernières modifications faites depuis l'administration |
| **Historique** | [Versions précédentes](snapshots.md) des pages et du site, consultation et restauration |
| **Paramètres** | Configuration du site |
