# Gestion des utilisateurs

Bascule gère l'authentification et les autorisations via un système de comptes utilisateurs avec deux rôles.

## Rôles

| Rôle | Permissions |
|------|------------|
| **admin** | Accès complet : contenu, médias, build, déploiement, gestion des utilisateurs, configuration |
| **editor** | Contenu et médias uniquement : édition de pages, upload d'images, build, preview |

## Création du premier utilisateur

Deux méthodes sont disponibles :

### Via la ligne de commande

```bash
bascule create-admin --root mon-site
```

La commande demande un nom d'utilisateur et un mot de passe de manière interactive.

### Dans le navigateur

Tant qu'aucun compte n'existe, l'administration ne montre qu'un formulaire de création du premier administrateur. Il demande un code, que `bascule serve` affiche au lancement :

```
Aucun compte n'existe. Code pour créer le premier : K7QF-3MXT
```

Ce code change à chaque lancement et ne sert plus dès qu'un compte existe. Il évite qu'un autre visiteur du site ne crée ce compte avant vous. Le nombre d'essais est limité à 5 par minute.

## Gestion depuis l'admin

Les administrateurs peuvent gérer les comptes depuis l'interface :

- **Créer un utilisateur** — Nom, mot de passe, rôle (admin ou éditeur)
- **Supprimer un utilisateur** — Suppression définitive du compte
- **Changer son mot de passe** — Chaque utilisateur peut modifier le sien

## Stockage

Les comptes sont stockés dans `.bascule/users.json`. Les mots de passe sont hashés avec bcrypt (coût 12) — aucun mot de passe en clair n'est stocké.

Si vous placez le site dans un dépôt Git, le `.gitignore` maintenu par Bascule en exclut `.bascule/` pour ne pas exposer les hash.

## Authentification

L'authentification utilise des sessions en mémoire :

- **Durée de session** — 5 minutes, prolongées tant que le client envoie un heartbeat (`POST /api/ping`, toutes les 60 s). Sans ping pendant 5 minutes, la session expire.
- **Session unique** — une seule session active à la fois : une nouvelle connexion est refusée tant qu'une session non expirée existe.
- **Cookie** — La session est gardée dans un cookie inaccessible au JavaScript, envoyé seulement au site lui-même, et seulement en HTTPS si le site est en HTTPS
- **Autres sites** — Une modification demandée depuis un autre site est refusée (`403`)
- **Rate limiting** — 5 tentatives de connexion par minute (par IP) ; au-delà, l'écran de connexion demande d'attendre une minute

La session est créée au login et invalidée au logout ou après expiration.
