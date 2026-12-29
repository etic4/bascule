# Présentation de l'API

Bascule expose une API REST sous `/api/` pour toutes les opérations d'administration. C'est cette API que l'interface d'administration utilise en interne.

## Format

Toutes les réponses sont au format JSON. Les requêtes qui envoient des données utilisent JSON dans le corps (`Content-Type: application/json`), sauf pour l'upload de médias qui utilise `multipart/form-data`.

## Authentification

Les routes protégées nécessitent un token de session, transmis de deux manières :

- **En-tête HTTP** : `Authorization: Bearer <token>`
- **Cookie** : `bascule_session=<token>`

Le token est obtenu via `POST /api/login`.

### Routes publiques

Seules quatre routes sont accessibles sans authentification :

| Route | Description |
|-------|-------------|
| `GET /api/setup/status` | Vérifier si un setup initial est nécessaire |
| `POST /api/setup` | Créer le premier administrateur |
| `POST /api/login` | Se connecter |
| `POST /api/logout` | Se déconnecter |

### Routes protégées

Toutes les autres routes nécessitent un token valide.

### Routes admin uniquement

Certaines routes sont réservées aux utilisateurs avec le rôle `admin` :

| Route | Description |
|-------|-------------|
| `GET /api/users` | Lister les utilisateurs |
| `POST /api/users` | Créer un utilisateur |
| `DELETE /api/users/:username` | Supprimer un utilisateur |
| `POST /api/snapshots/:id/restore-site` | Restaurer tout le site |
| `GET /api/backup` | Télécharger une copie de l'historique |

## Rate limiting

Les routes `POST /api/login` et `POST /api/setup` sont protégées par un rate limiter : 5 tentatives par minute par adresse IP. Les tentatives excédentaires reçoivent une réponse `429 Too Many Requests`.

## Codes de réponse

| Code | Signification |
|------|--------------|
| `200` | Succès |
| `201` | Ressource créée (setup, création d'utilisateur, upload de média) |
| `204` | Succès sans contenu (heartbeat) |
| `400` | Requête invalide (JSON malformé, champ manquant) |
| `401` | Non authentifié |
| `403` | Accès interdit (rôle insuffisant) |
| `404` | Ressource introuvable |
| `409` | Conflit (utilisateur existant, écriture concurrente) |
| `423` | Verrouillé (session déjà active) |
| `429` | Trop de tentatives |
| `503` | Historique du site indisponible |
| `500` | Erreur serveur |
