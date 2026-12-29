# Intégration Git

Bascule s'intègre avec Git pour versionner le contenu et synchroniser les modifications avec un dépôt distant.

## Fonctionnement

Si le projet est un dépôt Git, Bascule effectue automatiquement :

- **Pull au login** — À chaque connexion d'un utilisateur, Bascule exécute `git pull --rebase --autostash` pour récupérer les modifications distantes (sans effet si aucun remote n'est configuré). Les modifications locales non commitées sont mises de côté puis réappliquées automatiquement. En cas de conflit de rebase ou de réapplication du stash, Bascule conserve l'état laissé par Git et signale qu'une intervention manuelle est requise ; il ne résout pas les fichiers et ne supprime pas le stash restant. Tant que le conflit ou le rebase n'est pas terminé manuellement, les sauvegardes et les builds/previews sont refusés afin de protéger le contenu et la publication existante.
- **Commit et push à la sauvegarde** — À chaque écriture (contenu ou média), Bascule stage uniquement les fichiers concernés dans `content/` ou `medias/`, commit avec un message généré (par exemple `Modification blog/article.md par alice`), et pousse vers le dépôt distant

Le push est exécuté de manière asynchrone pour ne pas bloquer l'utilisateur.

## Observabilité

Pour rendre la synchronisation distante visible, Bascule expose l'état git sur l'endpoint `GET /api/git/status` (authentifié). La réponse contient :

| Champ | Description |
|-------|-------------|
| `enabled` | Vrai si le projet est un dépôt Git |
| `hasRemote` | Vrai si un remote est configuré |
| `hasUpstream` | Vrai si la branche courante a un upstream (ex : `origin/main`) |
| `lastCommitAt` | Horodatage du dernier commit local (RFC3339) |
| `lastPushAt` | Horodatage du dernier commit présent sur l'upstream |
| `ahead` | Commits locaux non poussés |
| `lastPushError`, `lastPushErrorAt` | Erreur de la dernière tentative de push Bascule (message court catégorisé) |
| `lastFetchError`, `lastFetchErrorAt` | Erreur du dernier `pull --rebase --autostash` exécuté au login |

Tous les champs dérivés de git sont calculés à la demande : **aucune perte au redémarrage**. Seules les erreurs push/fetch sont persistées dans `.bascule/last-push-error.json` et `.bascule/last-fetch-error.json` pour survivre à un redémarrage. Ces sidecars décrivent la dernière tentative effectuée par Bascule : une commande Git manuelle réussie ne les efface pas. Un push Bascule réussi efface l'erreur de push ; seule une déconnexion/reconnexion relance le pull et permet d'effacer l'erreur de pull après une réussite. Le stderr brut de `git` reste dans les logs serveur ; seul un message court sanitisé (ex. « Erreur réseau — remote injoignable ») est exposé à l'API.

Côté UI, la sidebar de l'administration affiche en bas :
- « Sauvegardé le JJ/MM/YY à HH:MM » (timestamp du dernier commit local).
- « Synchro distante à jour / N modifs en cours » selon l'état lorsqu'il n'y a aucune erreur.
- Des blocs distincts pour une erreur de push et une erreur du pull au login, avec le message sanitisé réel. Le bloc de pull rappelle de se reconnecter pour réessayer ; les deux erreurs peuvent être visibles simultanément.

Ces lignes sont rafraîchies immédiatement après chaque mutation via un refresh centralisé dans `api.js`. Si un push est en cours, l'état est ensuite re-sondé toutes les 2 s pendant 30 s maximum (15 relances), puis le polling toutes les 5 min demeure le filet de sécurité.

## Détection automatique

Bascule détecte automatiquement si le répertoire du projet est un dépôt Git. Si ce n'est pas le cas, toutes les opérations Git sont silencieusement ignorées. Aucune configuration n'est nécessaire.

## Journal d'activité

L'interface d'administration affiche un journal des dernières modifications. Il est construit à partir de l'historique Git et filtre les commits qui touchent `content/` ou `medias/`.

Chaque entrée affiche :

| Champ | Description |
|-------|-------------|
| Hash | Identifiant court du commit |
| Auteur | Nom de l'auteur du commit |
| Date | Date et heure |
| Message | Message de commit |
| Fichiers | Liste des fichiers modifiés |

## .gitignore

Bascule crée et maintient automatiquement un `.gitignore` pour exclure les fichiers générés et sensibles :

```
public/
.preview/
.bascule/
bascule.defaults.toml
```

Si le `.gitignore` existe déjà, Bascule ajoute les entrées manquantes sans modifier les entrées existantes.

## Authentification SSH

Pour le push automatique vers un dépôt distant, une authentification SSH est recommandée (clé de déploiement). Cela évite de devoir saisir des identifiants à chaque push.

Configurer une clé SSH pour l'utilisateur système qui exécute Bascule :

```bash
ssh-keygen -t ed25519 -f ~/.ssh/bascule_deploy
```

Ajouter la clé publique comme clé de déploiement dans les paramètres du dépôt (GitHub, GitLab, Forgejo).
