# Dépanner

Commencez toujours par `bascule validate` : la plupart des problèmes ci-dessous y ont leur ligne.

## Sur le site

### Une page n'apparaît pas

- `draft = true` dans ses champs ?
- Un fichier `.md` directement dans `content/`, hors d'une section ?
- Un front matter illisible, ou un `+++` de fin oublié ? La page est alors ignorée.
- Le site a-t-il été publié depuis ? Enregistrer ne suffit pas.
- Le template parcourt-il la bonne liste ? Avec `paginate_by`, les pages au-delà des premières sont sur `/section/page/2/`.

### Une section s'affiche avec le mauvais template

Une erreur de syntaxe dans `journal.html` fait utiliser `section.html` à sa place. La ligne « template illisible » de `validate` donne l'endroit. Vérifiez sinon que le nom du fichier est exactement celui du dossier.

### Un champ ne s'affiche pas

Un nom inconnu ne produit rien et ne prévient pas. Comparez l'orthographe dans la page et dans le template. Dans une page, le champ de la section est `section.couleur`, pas `page.section.couleur`.

### Des balises apparaissent dans le texte

Il manque `|safe` après `page.content` ou `section.content`.

### Du texte ou une vidéo a disparu

Le HTML écrit dans un texte est retiré. Voir [Mettre en forme](../contenu/markdown.md).

### « filter input argument must be of type 'time.Time' »

Un template utilise le filtre `date` sur une date écrite entre guillemets. Utilisez `slice`, comme dans [Menus et listes](../templates/menus-et-listes.md).

### L'ordre des pages est faux

`weight = "10"`, avec des guillemets, est ignoré. Dans une section où `sort_by = "date"`, `weight` ne sert qu'à départager les pages du même jour.

### Tout est cassé, sauf l'accueil

Le site est-il dans un sous-dossier, comme `example.com/atelier/` ? `base_url` doit le contenir, et le site être reconstruit. À l'inverse, un site construit pour un sous-dossier ne marche pas à la racine d'un domaine.

## Dans l'administration

### « Une session est déjà ouverte »

Une seule personne peut être connectée. Si c'était vous, dans un navigateur fermé depuis, attendez cinq minutes. Redémarrer le service ferme la session tout de suite.

### Mot de passe oublié

Un administrateur supprime le compte et en crée un autre. S'il ne reste personne pour le faire, arrêtez le service, créez un administrateur, puis redémarrez :

```bash
sudo systemctl stop bascule-atelier
sudo -u atelier bascule create-admin --root /srv/atelier/site
sudo systemctl start bascule-atelier
```

L'arrêt est nécessaire : le serveur ne lit les comptes qu'à son démarrage.

### « address already in use »

Un autre programme occupe le port, souvent un `bascule serve` oublié. Choisissez-en un autre avec `--port`.

### L'aperçu ne trouve pas un fichier de `static/` ou de `css/`

Si le dossier a été créé après le démarrage de `bascule serve`, relancez le serveur.

### Le nouveau schéma n'est pas pris en compte

`_schema.toml` est relu au démarrage et à chaque publication faite depuis l'administration. Un `bascule build` lancé dans un terminal ne prévient pas le serveur.

### Rien ne s'enregistre

Sur un serveur, vérifiez que l'utilisateur du service possède bien les fichiers. C'est l'oubli habituel après une copie faite en `root` : `sudo chown -R atelier: /srv/atelier/site`. Le journal, `journalctl -u bascule-atelier`, donne le détail.
