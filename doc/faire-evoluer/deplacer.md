# Déplacer du contenu

L'adresse d'une page est le chemin de son fichier. La déplacer, c'est la supprimer à un endroit et la créer à un autre : à vous de réparer les liens. L'administration ne propose pas cette opération, elle se fait dans les fichiers.

## Déplacer ou renommer une page

```bash
mv content/journal/freins.md content/manuel/freins.md
bascule validate
```

`validate` donne la liste des liens `@/journal/freins` à corriger, ainsi que les `content_source`. Pour tout remplacer d'un coup :

```bash
grep -rl "@/journal/freins" content | xargs sed -i 's#@/journal/freins#@/manuel/freins#g'
```

Cette commande toucherait aussi `@/journal/freins-a-disque`. Regardez d'abord ce que donne le `grep` seul.

Vérifiez les champs : la section d'arrivée a peut-être un `_schema.toml` et des templates qui en attendent d'autres.

## Renommer une section

Le nom du dossier se retrouve à plusieurs endroits :

```bash
mv content/journal content/carnet
mv templates/journal.html templates/carnet.html
mv templates/journal-page.html templates/carnet-page.html
grep -rn "journal" templates content site.toml
```

La dernière commande cherche les liens et les conditions comme `{% if s.name == "journal" %}`, que `validate` ne voit pas.

Si c'est le titre affiché qui ne convient plus, changez seulement `title` dans `_index.md`. L'adresse reste, et rien ne casse.

## Rediriger les anciennes adresses

Des moteurs de recherche et d'autres sites connaissent l'ancienne adresse. Bascule ne produit pas de redirections, contrairement aux `aliases` de Hugo et de Zola : elles se déclarent dans le serveur web. Avec Caddy, dans le bloc du site :

```caddy
redir /journal/freins/ /manuel/freins/ permanent
```

Et pour toute une section :

```caddy
@journal path_regexp journal ^/journal/(.*)$
redir @journal /carnet/{re.journal.1} permanent
```

Chez un hébergeur statique, cela passe par son propre fichier, souvent `_redirects` : voir [Des fichiers à la racine](../mise-en-ligne/hebergement-statique.md).

## Supprimer

Supprimez le fichier, ou le dossier pour une section, puis lancez `validate` pour les liens restants. Un site garde toujours au moins une section. Si vous hésitez, `draft = true` retire la page du site sans la perdre.
