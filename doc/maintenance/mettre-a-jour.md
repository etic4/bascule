# Mettre Bascule à jour

Une mise à jour consiste à remplacer l'exécutable. Vos templates et votre CSS vous appartiennent, et ne changent pas.

## Vérifier d'abord

Construisez le site avec les deux versions et comparez :

```bash
bascule build
cp -r public ../avant
/chemin/vers/le/nouveau/bascule build
diff -r ../avant public
```

Seules les dates de `sitemap.xml` et de `feed.xml` devraient différer. Le reste demande une explication, en général une correction dans le rendu du Markdown. `bascule validate` de la nouvelle version peut aussi signaler des erreurs que l'ancienne ne voyait pas.

## Remplacer

```bash
sudo systemctl stop bascule-atelier
sudo install -m 755 bascule-nouveau /usr/local/bin/bascule
sudo systemctl start bascule-atelier
sudo -u atelier bascule build --root /srv/atelier/site
```

Le site public reste en ligne pendant l'arrêt. Les personnes connectées à l'administration devront se reconnecter. Gardez l'ancien exécutable le temps de vérifier.

Pour un serveur installé avec le [script](../mise-en-ligne/serveur.md), une commande compile la version du dépôt, l'envoie et redémarre les sites en marche. Si l'un d'eux ne démarre pas, l'ancienne version est remise en place ; sinon, elle est gardée sous le nom `bascule.precedent` :

```bash
deploiement/installer.sh --serveur root@serveur --mise-a-jour
```

## Passer de Margo à Bascule

Margo est l'ancien nom de Bascule. Un site Margo est repris au premier lancement, sans conversion :

1. arrêtez le service `margo`, car les deux ne doivent pas tourner ensemble ;
2. copiez tout le dossier du site, y compris `.margo/` ;
3. installez `bascule` et changez `ExecStart` dans le service ;
4. démarrez-le. `.margo/` devient `.bascule/`, et les comptes sont conservés.

Si cette reprise échoue, Bascule affiche l'erreur et s'arrête. Pour revenir à Margo, renommez `.bascule/` en `.margo/`.

Deux différences comptent :

- **Bascule n'utilise plus Git.** Margo tirait, enregistrait et poussait les modifications ; ces envois cessent. Avant de changer, vérifiez que tout est poussé, puis mettez en place une [sauvegarde](sauvegarder.md). Le dossier `.git` est laissé tel quel.
- **L'aperçu n'a plus d'adresse à lui.** Si votre serveur web a une règle pour `/_preview/`, retirez-la.
