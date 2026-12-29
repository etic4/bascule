# Historique du site

Bascule garde l'historique du site dans une base SQLite, `.bascule/snapshots.db`. Un snapshot est l'état complet du site à un moment donné ; seuls les fichiers modifiés prennent de la place.

## Ce que contient un snapshot

- `site.toml`, `content/` (brouillons compris), `medias/`, `templates/`, `css/` et `static/`.
- **Pas les comptes utilisateurs** : une restauration ne ramène jamais un ancien mot de passe.
- Pas les liens symboliques, ni les fichiers de plus de 200 Mo.

## Quand sont-ils pris

| Moment | Détail |
|--------|--------|
| Après une modification | 2 minutes après la dernière, et au plus tard 15 minutes après la première |
| Modification hors de l'administration (SSH, rsync) | Détectée toutes les 10 minutes, et au démarrage du serveur |
| Avant une publication | L'état sur le point d'être publié |
| Avant et après une restauration | Une restauration peut donc être annulée |
| Sur demande | Bouton « Prendre un snapshot », [API](../api/snapshots.md) ou commande `bascule snapshot` |

Si rien n'a changé, aucun snapshot n'est ajouté, sauf si un nom est donné. La durée de conservation se règle dans [`site.toml`](../premiers-pas/configuration.md).

La barre latérale indique l'âge du dernier snapshot. Elle signale aussi un snapshot qui a échoué, ou un historique qui n'a pas pu être ouvert.

## Consulter

- **Une page** : dans l'éditeur, le bouton « Historique » liste les versions de la page. Cliquez sur une version pour voir son contenu et ses champs ; rien n'est modifié tant que vous ne la restaurez pas.
- **Le site** : « Administration > Historique » liste les snapshots. Ouvrez-en un pour voir les fichiers modifiés, puis cliquez sur un fichier pour voir ses versions. C'est aussi là que l'on retrouve une page supprimée.

Seules les pages ont un aperçu. Les autres fichiers (médias, templates…) peuvent être restaurés, mais pas affichés.

## Restaurer

- **Un fichier** : tout utilisateur peut restaurer un fichier de `content/` ou de `medias/`, un administrateur n'importe quel fichier.
- **Tout le site** : réservé aux administrateurs. Les fichiers ajoutés depuis le snapshot sont supprimés.

Une restauration remplace les modifications non enregistrées de l'éditeur ; une confirmation est demandée.

En ligne de commande :

```bash
bascule snapshot list --root mon-site
bascule restore --root mon-site --file content/blog/article.md 12
bascule restore --root mon-site 12
```

Ces commandes fonctionnent pendant que le serveur tourne. Évitez toutefois `bascule restore` pendant que quelqu'un travaille dans l'administration : une page enregistrée au même instant pourrait être écrasée.

La restauration remet les fichiers sources en place ; il faut ensuite publier pour mettre à jour le site public. Si le site est un dépôt Git, la restauration d'un fichier depuis l'administration donne lieu à un commit, mais pas celle du site entier, ni celles faites en ligne de commande.

## Sauvegarder

L'historique se trouve sur le même disque que le site. Pour en garder une copie ailleurs :

```bash
bascule backup --root mon-site copie.db
```

N'utilisez pas `cp` sur `snapshots.db` pendant que le serveur tourne : la copie pourrait être incomplète.

Pour reconstruire un site à partir d'une copie :

```bash
mkdir -p nouveau-site/.bascule
cp copie.db nouveau-site/.bascule/snapshots.db
bascule snapshot list --root nouveau-site
bascule restore --root nouveau-site 12
bascule create-admin --root nouveau-site
```

Créez le compte avant de démarrer le serveur : sans aucun compte, l'administration est ouverte à tous.
