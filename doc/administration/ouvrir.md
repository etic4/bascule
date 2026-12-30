# Ouvrir l'administration

```bash
bascule serve --root mon-site
```

Elle est sur <http://localhost:8090>. Pour deux sites en même temps, donnez un autre port au second avec `--port 8091`.

Ce serveur n'affiche que l'administration, pas le site publié. Il n'écoute que sur votre machine : on ne peut pas l'atteindre depuis un autre ordinateur sans [serveur web devant lui](../mise-en-ligne/serveur.md).

## Le premier compte

Tant qu'il n'y a pas de compte, l'administration demande un code affiché par `bascule serve` dans le terminal, puis un nom et un mot de passe. On peut aussi le créer avant de lancer le serveur :

```bash
bascule create-admin --root mon-site
```

Le mot de passe est visible pendant la saisie.

## Les autres comptes

Dans « Utilisateurs », un administrateur crée et supprime les comptes. Il y a deux rôles :

| | Éditeur | Administrateur |
|-|:-:|:-:|
| écrire, publier, gérer les images | oui | oui |
| prendre un snapshot, restaurer une page ou une image | oui | oui |
| restaurer un template ou tout le site | | oui |
| gérer les comptes | | oui |

Aucun des deux ne modifie les templates, le CSS ni `site.toml` : cela se fait dans les fichiers.

Chacun change son mot de passe dans « Préférences », où se règlent aussi la langue et le thème de l'interface. Il n'y a pas de récupération par courriel : voir [Dépanner](../maintenance/depanner.md) en cas d'oubli.

## Une personne à la fois

Une seule session peut être ouverte, tous comptes confondus. Une deuxième personne voit qui travaille et depuis quand. C'est volontaire : il n'y a ainsi jamais deux versions d'une page à réconcilier. En contrepartie, Bascule ne convient pas à une rédaction où plusieurs personnes écrivent au même moment.

La session se ferme avec « Déconnexion », ou d'elle-même cinq minutes après la fermeture du navigateur.

## Comptes et sécurité

Les comptes sont dans `.bascule/users.json`, avec des mots de passe hachés par bcrypt. Ce dossier ne doit jamais être publié ni versionné. Après cinq essais de connexion en une minute, il faut attendre.
