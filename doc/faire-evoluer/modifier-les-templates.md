# Modifier les templates

Un template s'applique à toutes les pages d'une section, dont certaines écrites il y a des années. Le risque n'est pas de rater la page qu'on regarde, mais celles qu'on ne regarde pas. La méthode qui suit consiste à les comparer toutes.

## 1. Figer l'état de départ

Travaillez sur une [copie récente](lire-un-site.md) du site, avec le vrai contenu, et gardez le résultat actuel à côté :

```bash
bascule build
cp -r public ../avant
```

## 2. Modifier par petites étapes

Après chaque étape :

```bash
bascule build
diff -r ../avant public
```

`diff` montre toutes les pages touchées, avec les lignes qui ont changé. Ne tenez pas compte des dates de `sitemap.xml` et de `feed.xml`.

L'outil devient précieux quand on range sans vouloir rien changer, par exemple pour sortir un fragment d'un template : `diff` ne doit alors rien afficher d'autre que ces dates. Faites ce rangement séparément des vrais changements.

Quand il y a trop de différences pour tout lire, comptez-les :

```bash
diff -rq ../avant public | wc -l
```

Un nombre inattendu est un signal. Vous vouliez modifier l'agenda et l'accueil a changé aussi ? Le fragment servait aux deux.

## Des cas fréquents

### Changer l'en-tête, le pied, le menu

Dans `base.html`. Toutes les pages changent : regardez-en une de chaque sorte (accueil, section, page, section paginée).

### Donner sa propre présentation à une section

Copiez le template utilisé jusque-là, puis modifiez la copie :

```bash
cp templates/section.html templates/agenda.html
cp templates/page.html templates/agenda-page.html
```

Avant la moindre modification, un build doit donner exactement le même site. Les autres sections ne risquent rien.

Si la copie et l'original restent presque identiques, préférez un bloc ou un fragment commun.

### Ajouter un champ

Les pages existantes ne l'ont pas. Prévoyez ce cas dans le template :

```html
{% if page.lieu %}<p>Lieu : {{ page.lieu }}</p>{% endif %}
```

Décrivez ensuite le champ dans [`_schema.toml`](../administration/formulaires.md). S'il est indispensable, ajoutez `required = true` : `bascule validate` donnera la liste des pages à compléter.

### Renommer un champ

Le nouveau nom doit apparaître à trois endroits : les templates, `_schema.toml` et les pages.

```bash
grep -rl "^auteur = " content/journal | xargs sed -i 's/^auteur = /author = /'
```

Relisez avec `diff` : le site ne doit pas avoir changé.

### Changer l'apparence d'un bloc

Pour un [bloc stylé](../templates/style.md), modifiez sa classe dans le CSS, et tous les textes suivent. Ne supprimez pas un bloc de `site.toml` tant qu'il est utilisé ; cette commande donne les pages concernées :

```bash
grep -rln "^::: *astuce" content
```

### Refaire toute l'apparence

Gardez les noms, changez le reste. Le contenu dépend des noms de champs, des noms de blocs et des noms de sections ; tant qu'ils restent, on peut remplacer tous les templates et tout le CSS sans toucher à un texte. Une façon sûre de procéder est de repartir de `base.html`, puis d'adapter les templates un par un, le site restant constructible à chaque étape.

## 3. Mettre en ligne

Si le contenu se modifie dans une administration en ligne, il a peut-être changé depuis votre copie. N'envoyez que ce que vous avez modifié, jamais `content/` ni `medias/`.

Sur le serveur, prenez d'abord un snapshot :

```bash
sudo -u atelier bascule snapshot --root /srv/atelier/site --name "avant nouveaux templates"
```

Depuis votre machine, envoyez les fichiers :

```bash
rsync -av templates css static site.toml moi@serveur:nouveau/
```

Puis, sur le serveur, mettez-les en place et construisez :

```bash
sudo cp -r ~/nouveau/. /srv/atelier/site/
sudo chown -R atelier: /srv/atelier/site
sudo -u atelier bascule validate --root /srv/atelier/site
sudo -u atelier bascule build --root /srv/atelier/site
```

Faites ces deux dernières étapes à la suite. Entre la copie et le build, le site public ne change pas, mais si quelqu'un clique sur « Publier », c'est avec vos templates. Et si `_schema.toml` a changé, copiez-le aussi : c'est le seul fichier de `content/` qui vous appartient. L'administration le lira à la prochaine publication faite depuis l'interface, ou au redémarrage du service.

Cette copie ajoute et remplace, sans rien retirer : si vous avez supprimé un template, supprimez-le aussi sur le serveur. Un `agenda.html` oublié continuerait de servir.

Si `validate` montre une erreur que vous n'aviez pas, elle vient d'une page écrite depuis votre copie. Pour revenir en arrière :

```bash
sudo -u atelier bascule snapshot list --root /srv/atelier/site
sudo -u atelier bascule restore --root /srv/atelier/site --file templates/base.html 42
```

Sans `--file`, `restore` remet tout le site dans l'état du snapshot, textes compris.
