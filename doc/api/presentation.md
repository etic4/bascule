# Présentation de l'API

Bascule expose une API REST sous `/api/` pour toutes les opérations d'administration. C'est cette API que l'interface d'administration utilise en interne.

## Format

Toutes les réponses sont au format JSON. Les requêtes qui envoient des données utilisent JSON dans le corps (`Content-Type: application/json`), sauf pour l'upload de médias qui utilise `multipart/form-data`.

## Authentification

Les routes protégées nécessitent le cookie de session posé par la page de connexion de l'administration, `/admin/login`. Il s'appelle `bascule_session`, suivi du port quand l'adresse en contient un : `bascule_session_8090`.

Toutes les routes nécessitent une session valide.

### Routes admin uniquement

Certaines routes sont réservées aux utilisateurs avec le rôle `admin` :

| Route | Description |
|-------|-------------|
| `GET /api/backup` | Télécharger une copie de l'historique |

## Codes de réponse

| Code | Signification |
|------|--------------|
| `200` | Succès |
| `201` | Ressource créée (snapshot, upload de média) |
| `204` | Succès sans contenu (heartbeat) |
| `400` | Requête invalide (JSON malformé, champ manquant) |
| `401` | Non authentifié |
| `403` | Accès interdit (rôle insuffisant) |
| `404` | Ressource introuvable |
| `409` | Conflit (écriture concurrente) |
| `503` | Historique du site indisponible |
| `500` | Erreur serveur |
