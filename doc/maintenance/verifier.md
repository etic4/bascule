# Vérifier un site

```bash
bascule validate --root mon-site
```

```
content/journal/crevaison.md:9 : erreur : lien cassé : @/journal/regler-ses-frein
    → écrire @/journal/regler-ses-freins

1 erreur, 0 avertissement
```

Chaque problème donne le fichier, la ligne et une correction possible. La commande ne modifie rien. Elle se termine avec le code 1 s'il y a au moins une erreur, 0 sinon, avertissements compris.

Une **erreur** est quelque chose qui manquera ou sera faux sur le site. Un **avertissement** (« attention ») est un doute : le site est publié comme c'est écrit, mais ce n'est sans doute pas ce qui était voulu.

## Ce qui est contrôlé

- `site.toml` : syntaxe, réglages inconnus, valeurs impossibles ;
- la structure : noms réservés, pages hors d'une section, `_index.md` absent, trop de sections pour le menu ;
- les champs : syntaxe, types, et respect du `_schema.toml` ;
- les textes : liens internes, images, blocs inconnus ou mal fermés, HTML retiré ;
- les templates : syntaxe, templates manquants, et rendu réel de chaque page.

## Ce qui ne l'est pas

- les liens vers d'autres sites ;
- les liens et images écrits dans les templates ;
- un nom de variable mal orthographié dans un template, qui n'affiche rien ;
- le CSS, les scripts, l'accessibilité.

Un vérificateur comme [lychee](https://lychee.cli.rs) ou [html-validate](https://html-validate.org), lancé sur `public/`, couvre les deux premiers points.

## Quand le lancer

`bascule build` et le bouton « Publier » affichent les mêmes problèmes, sans s'arrêter. `validate` sert à bloquer : dans un script de déploiement, dans une intégration continue, ou avant un commit :

```bash
echo 'bascule validate' > .git/hooks/pre-commit
chmod +x .git/hooks/pre-commit
```
