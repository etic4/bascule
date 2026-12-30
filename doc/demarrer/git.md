# Utiliser Git

Bascule n'a pas besoin de Git et ne l'utilise jamais. Vous pouvez très bien y mettre le site, à condition de savoir ce que cela apporte en plus.

## Ce qu'on versionne

Tout, sauf ce que Bascule fabrique ou garde pour lui. `init` écrit un `.gitignore` qui exclut :

```
public/
.bascule/
bascule.defaults.toml
```

`.bascule/` contient les mots de passe hachés et l'historique : ne l'envoyez jamais dans un dépôt. `bascule serve` ajoute ces lignes si elles manquent.

## Git ou l'historique de Bascule

Bascule garde déjà des [versions successives](../maintenance/historique.md) du site. La question se tranche d'après l'endroit où l'on modifie.

- **Vous seul modifiez les fichiers, sur votre machine.** Git suffit. Un service d'intégration continue peut construire et publier à chaque `git push`.
- **D'autres modifient le contenu dans une administration en ligne.** Le serveur devient la référence du contenu, et l'historique de Bascule le suit. Git reste utile pour les templates, mais il ne verra pas les textes modifiés en ligne, et un `git pull` sur le serveur peut entrer en conflit avec eux.

Dans le second cas, le plus simple est de ne pas mélanger : Git pour `templates/`, `css/`, `static/` et `site.toml`, que vous copiez vers le serveur, et l'historique de Bascule pour `content/` et `medias/`. La page [Modifier les templates](../faire-evoluer/modifier-les-templates.md) décrit ce va-et-vient.
