# API Utilisateur

Endpoints pour l'utilisateur connecté. La connexion et la gestion des comptes se font dans les pages de l'administration.

## Utilisateur courant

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

## Changer son mot de passe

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
