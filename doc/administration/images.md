# Gérer les images

## Importer

« Médias » affiche les images du site. « Importer » en ajoute, une ou plusieurs à la fois. Si le nom est déjà pris, un numéro est ajouté : `velo-2.jpg`.

Bascule prépare aussitôt les tailles réduites et la miniature. Si `max_original_width` est fixé dans `site.toml`, l'original est réduit aussi, définitivement.

Les fichiers sont dans `medias/`. Vous pouvez également les y copier directement.

## Insérer

Le bouton « Image » de l'éditeur ouvre la même galerie. Choisissez l'image et remplissez le texte alternatif, qui la décrit pour qui ne la voit pas. Un clic sur l'image insérée permet ensuite de régler sa largeur.

Dans « Paramètres », un champ de type image ouvre aussi la galerie.

## Retoucher

On peut recadrer, redimensionner, tourner, retourner, et corriger la luminosité, le contraste et la saturation. Le résultat s'enregistre de deux façons :

- **Copie** crée une nouvelle image et laisse l'originale ;
- **Remplacer** change l'image partout où elle est utilisée.

## Supprimer

Bascule ne vérifie pas si une image est utilisée avant de la supprimer. `bascule validate` et la prochaine publication signaleront les pages où elle manque. Une image supprimée peut être restaurée depuis l'[historique](../maintenance/historique.md), si un snapshot l'a enregistrée.
