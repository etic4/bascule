# Gestion des médias

L'interface d'administration inclut un gestionnaire de médias pour uploader, modifier et insérer des images dans le contenu.

## Upload

Les fichiers sont envoyés par le bouton « Importer » de la page Médias, plusieurs à la fois si besoin. Ils sont sauvegardés dans le répertoire `medias/` du projet. Si le nom est déjà pris, un numéro est ajouté : `photo-2.jpg`.

À l'upload, Bascule traite automatiquement chaque image :

- Réduction de l'original si `max_original_width` est configuré
- Génération des variantes aux largeurs définies dans `[medias].widths`
- Création d'une miniature carrée (`thumbnail_width`)

## Galerie

La galerie affiche toutes les images disponibles sous forme de miniatures. Elle permet de :

- Visualiser les images existantes
- Sélectionner une image pour l'insérer dans le contenu
- Supprimer des images

## Édition d'images

L'éditeur d'images permet de modifier une image après upload :

| Opération | Description |
|-----------|-------------|
| Recadrage | Sélection d'une zone rectangulaire |
| Redimensionnement | Modification de la largeur et/ou hauteur |
| Rotation | 90°, 180° ou 270° |
| Retournement | Horizontal ou vertical |
| Luminosité | Ajustement de la luminosité |
| Contraste | Ajustement du contraste |
| Saturation | Ajustement de la saturation |

Après édition, les variantes et la miniature sont regénérées automatiquement.

## Insertion dans le contenu

Depuis l'éditeur de contenu, le bouton « Image » ouvre la galerie de médias. L'image sélectionnée est insérée dans le texte en Markdown :

```markdown
![Description de l'image](photo.jpg)
```

Des attributs peuvent être ajoutés via l'éditeur :

```markdown
![Description](photo.jpg){width="600" class="photo-large"}
```
