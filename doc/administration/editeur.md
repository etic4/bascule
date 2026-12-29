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

## Aperçu

Le bouton « Aperçu de page » affiche la page ouverte à côté de l'éditeur, telle qu'elle serait publiée : même template, mêmes menus, même CSS. L'aperçu suit la frappe, sans rien enregistrer.

- L'accueil et les sections ont aussi leur aperçu. Une section paginée montre la première page de sa liste.
- Un brouillon s'affiche comme s'il était publié. Les autres brouillons restent absents des menus et des listes.
- Les liens vers d'autres pages sont désactivés ; ceux qui mènent à un titre de la page fonctionnent.
- Si la page ne peut pas être générée, par exemple à cause d'une erreur dans un template, le message s'affiche en haut de l'aperçu.

L'aperçu n'est pas disponible sur les petits écrans.

## Sauvegarde

Le bouton « Enregistrer » écrit le fichier Markdown (front matter + corps) dans `content/`. L'[historique](snapshots.md) en garde les versions successives. Les champs que le formulaire n'affiche pas restent tels quels.

Si le fichier a changé entre-temps, rien n'est écrit : un message le signale et le bouton « Recharger » ouvre la nouvelle version. En quittant une page modifiée, Bascule propose de l'enregistrer. Si la session se ferme avant que le texte ait pu être enregistré, il est rendu après la connexion.
