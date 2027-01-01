# Gérer les images

## Importer

« Médias » affiche les images du site. « Importer » en ajoute, une ou plusieurs à la fois. Si le nom est déjà pris, un numéro est ajouté : `velo-2.jpg`.

Bascule prépare aussitôt les tailles réduites et la miniature. Si `max_original_width` est fixé dans `site.toml`, l'original est réduit aussi, définitivement.

Les fichiers sont dans `medias/`. Vous pouvez également les y copier directement.

## Insérer

Le bouton « Image » de l'éditeur ouvre la même galerie. Choisissez l'image et remplissez le texte alternatif, qui la décrit pour qui ne la voit pas. Un clic sur l'image insérée permet ensuite de régler sa largeur.

## Image de couverture

Certaines pages ont une image qui n'est pas dans leur texte : c'est le site qui la place, par exemple sous le titre ou dans les listes. Elle apparaît en miniature au-dessus du texte, avec « Changer » et « Retirer ». S'il n'y en a pas, « Ajouter une image » ouvre la galerie.

Cette ligne est présente pour chaque champ de type `image` déclaré dans [`_schema.toml`](../reference/schema-toml.md). Le champ est aussi dans « Paramètres ».

## Retoucher

On peut recadrer, redimensionner, tourner, retourner, et corriger la luminosité, le contraste et la saturation. Le résultat s'enregistre de deux façons :

- **Copie** crée une nouvelle image et laisse l'originale ;
- **Remplacer** change l'image partout où elle est utilisée.

## Supprimer

Bascule ne vérifie pas si une image est utilisée avant de la supprimer. `bascule validate` et la prochaine publication signaleront les pages où elle manque. Une image supprimée peut être restaurée depuis l'[historique](../maintenance/historique.md), si un snapshot l'a enregistrée.
