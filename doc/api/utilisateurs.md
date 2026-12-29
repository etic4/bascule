# API Utilisateurs et authentification

Endpoints pour l'authentification, la gestion de session et l'administration des comptes.

## Setup initial

### Vérifier le statut

```
GET /api/setup/status
```

Indique si le setup initial est nécessaire (aucun utilisateur n'existe).

**Réponse :**

```json
{
  "setup_required": true
}
```

### Créer le premier admin

```
POST /api/setup
```

Disponible uniquement si aucun utilisateur n'existe. Protégé par rate limiting (5 tentatives/minute).

**Corps :**

```json
{
  "username": "admin",
  "password": "motdepasse"
}
```

**Réponse :** le compte est créé et une session est ouverte immédiatement :

```json
{
  "status": "ok",
  "token": "abc123...",
  "username": "admin",
  "role": "admin"
}
```

## Authentification

### Se connecter

```
POST /api/login
```

Protégé par rate limiting (5 tentatives/minute).

**Corps :**

```json
{
  "username": "admin",
  "password": "motdepasse"
}
```

**Réponse (succès) :**

```json
{
  "token": "abc123...",
  "username": "admin",
  "role": "admin"
}
```

Le token doit être envoyé dans les requêtes suivantes via `Authorization: Bearer <token>`.

Si une session est déjà active, la connexion est refusée avec un `423 Locked` (une seule session à la fois).

À la connexion, Bascule exécute un `git pull --rebase` si le projet est un dépôt Git.

### Se déconnecter

```
POST /api/logout
```

Invalide la session. Le token extrait de la requête est supprimé.

### Utilisateur courant

```
GET /api/me
```

**Réponse :**

```json
{
  "username": "admin",
  "role": "admin"
}
```

### Changer son mot de passe

```
PUT /api/me/password
```

**Corps :**

```json
{
  "current_password": "ancien",
  "new_password": "nouveau"
}
```

## Gestion des utilisateurs (admin)

### Lister les utilisateurs

```
GET /api/users
```

**Réponse :**

```json
[
  { "username": "admin", "role": "admin" },
  { "username": "alice", "role": "editor" }
]
```

### Créer un utilisateur

```
POST /api/users
```

**Corps :**

```json
{
  "username": "alice",
  "password": "motdepasse",
  "role": "editor"
}
```

Les rôles valides sont `admin` et `editor`.

### Supprimer un utilisateur

```
DELETE /api/users/:username
```

Supprime définitivement le compte. Un administrateur ne peut pas supprimer son propre compte.
