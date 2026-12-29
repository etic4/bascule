# Éditeur de contenu

L'éditeur de contenu est le coeur de l'interface d'administration. Il combine un éditeur WYSIWYG pour le corps du texte et un formulaire dynamique pour les champs du front matter.

## Éditeur WYSIWYG

L'éditeur visuel est basé sur ProseMirror. Il offre une expérience d'édition « ce que vous voyez est ce que vous obtenez » tout en stockant le contenu en Markdown.

### Barre d'outils

La barre d'outils propose les actions de formatage :

- **Texte** — Gras, italique, souligné, surlignage
- **Titres** — H1 à H4
- **Listes** — Liste à puces, liste numérotée
- **Liens** — Insertion et édition de liens
- **Images** — Insertion depuis la galerie de médias
- **Blocs** — Application des styles de blocs définis dans `site.toml`
- **Callouts** — Encadrés avec couleurs, dégradé et image de fond
- **Alignement** — Gauche, centré, droite
- **Citation** — Bloc de citation
- **Code** — Code en ligne et blocs de code

### Blocs stylés

Le menu déroulant « Blocs » affiche les styles définis dans `site.toml`. L'éditeur peut sélectionner du contenu et lui appliquer un style (note, avertissement, etc.). Le résultat est stocké en Markdown avec la syntaxe `::: nom` / `:::`.

## Formulaire de front matter

Au-dessus de l'éditeur, un formulaire affiche les champs du front matter selon le schéma détecté ou configuré. Le rendu s'adapte au type de chaque champ :

- **text** — Champ texte simple
- **number** — Champ numérique
- **date** — Sélecteur de date
- **boolean** — Case à cocher
- **image** — Bouton d'ouverture de la galerie de médias
- **select** — Menu déroulant avec les options configurées
- **tags** — Champ de saisie avec auto-complétion des tags existants

Les champs marqués `hidden` (comme `weight`) n'apparaissent pas dans le formulaire.

## Preview

Le bouton « Preview » déclenche un rendu de la page courante. Bascule génère le HTML en mémoire et l'affiche dans un panneau latéral ou un nouvel onglet, permettant de vérifier le rendu avant publication.

Un build complet de prévisualisation est aussi possible : il génère le site entier dans `.preview/` avec un préfixe d'URL `/_preview/`, accessible directement depuis le serveur.

## Sauvegarde

Le bouton « Enregistrer » écrit le fichier Markdown (front matter + corps) dans `content/`. Si le projet est un dépôt Git, les modifications sont automatiquement commitées et poussées (voir [Git](git.md)).
