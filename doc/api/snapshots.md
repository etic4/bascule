# API Snapshots

Endpoints pour consulter l'[historique du site](../administration/snapshots.md) et restaurer un état antérieur. Tous retournent une erreur 503 si l'historique n'a pas pu être ouvert au démarrage, et 404 si le snapshot ou le fichier n'existe pas.

Un snapshot a la forme suivante :

```json
{
  "id": 12,
  "created_at": "2026-12-29T14:30:00.123+01:00",
  "kind": "auto",
  "name": "",
  "author": "alice, bob"
}
```

| `kind` | Origine |
|--------|---------|
| `auto` | Automatique, après une modification |
| `manual` | Sur demande |
| `publish` | Avant une publication |
| `before-restore` | État remplacé par une restauration |
| `restore` | État obtenu par une restauration |

`author` liste les auteurs des modifications faites dans l'administration ou, à défaut, la personne qui a demandé le snapshot. Il est vide pour un snapshot automatique de modifications externes et pour les commandes.

## Lister les snapshots

```
GET /api/snapshots?limit=100
GET /api/snapshots?path=content/blog/article.md
```

Du plus récent au plus ancien. `limit` vaut 100 par défaut, 1000 au maximum. Avec `path`, ne retourne que les snapshots où ce fichier a changé.

## Prendre un snapshot

```
POST /api/snapshots
```

```json
{ "name": "Avant refonte" }
```

`name` est facultatif ; un snapshot nommé est toujours conservé. Retourne le snapshot avec le code 201, ou le dernier existant avec le code 200 si rien n'a changé et qu'aucun nom n'est donné.

## Voir les changements

```
GET /api/snapshots/:id/changes
```

Fichiers modifiés par rapport au snapshot précédent :

```json
[{ "path": "content/blog/article.md", "status": "modified" }]
```

`status` vaut `added`, `modified` ou `deleted`.

## Restaurer un fichier

```
POST /api/snapshots/:id/restore-file
```

```json
{ "path": "content/blog/article.md" }
```

Hors de `content/` et `medias/`, réservé aux administrateurs. Retourne le snapshot de l'état obtenu.

## Restaurer tout le site

```
POST /api/snapshots/:id/restore-site
```

Réservé aux administrateurs. Les fichiers ajoutés depuis le snapshot sont supprimés. Retourne le snapshot de l'état obtenu.

## Télécharger une copie de l'historique

```
GET /api/backup
```

Réservé aux administrateurs. Prend un snapshot si nécessaire, puis retourne la base SQLite.
