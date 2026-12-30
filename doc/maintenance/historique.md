# L'historique

Bascule garde des snapshots : l'état complet du site à un moment donné. Ils sont dans `.bascule/snapshots.db`, une base SQLite où seuls les fichiers modifiés prennent de la place.

Un snapshot contient `site.toml`, `content/`, `medias/`, `templates/`, `css/`, `static/` et `racine/`. Il ne contient ni `public/`, qu'on peut reconstruire, ni les comptes, pour qu'une restauration ne ramène pas un ancien mot de passe. Les fichiers de plus de 200 Mo et les liens symboliques sont laissés de côté.

## Quand ils sont pris

Quand `bascule serve` tourne :

- deux minutes après une modification, ou quinze minutes au plus si elles s'enchaînent ;
- toutes les dix minutes, si des fichiers ont changé en dehors de l'administration ;
- avant chaque publication depuis l'administration, avant et après chaque restauration.

Si rien n'a changé, rien n'est ajouté. Sans serveur, c'est à vous de le demander :

```bash
bascule snapshot --name "avant refonte"
```

Donner un nom n'est pas obligatoire, mais un snapshot nommé n'est jamais effacé.

Le build en ligne de commande ne prend pas de snapshot.

## Chercher une version

```bash
bascule snapshot list
bascule snapshot list --file content/journal/freins.md
```

La deuxième forme ne montre que les snapshots où ce fichier a changé. Dans l'administration, « Historique » donne la même liste, avec le contenu des pages.

## Restaurer

```bash
bascule restore --file content/journal/freins.md 12
bascule restore 12
```

`12` est le numéro du snapshot. Les options se placent avant lui. La première commande remet un fichier, la seconde tout le site : les fichiers ajoutés depuis sont alors supprimés.

L'état d'avant est enregistré d'abord, donc une restauration s'annule de la même façon. Il faut ensuite publier pour que le site public change.

On peut lancer ces commandes pendant que le serveur tourne. Évitez de restaurer pendant que quelqu'un écrit : une page enregistrée au même instant serait écrasée.

## Combien de temps

Les snapshots de plus de 30 jours sont effacés, sauf ceux qui ont un nom et le plus récent des anciens. Pour changer cette durée :

```toml
[snapshots]
keep_days = 90
```

`0` garde tout.

L'historique est sur le même disque que le site. Il protège d'une erreur, pas d'une panne : il faut aussi [sauvegarder](sauvegarder.md).
