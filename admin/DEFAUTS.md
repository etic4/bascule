# Défauts connus de l'interface

Relevés pendant le remplacement de la SPA. L'interface est reproduite telle quelle ; ces points seront traités ensuite, sauf ceux marqués « à corriger », qui abîment le contenu du site et seront corrigés en réécrivant l'écran. Les tests e2e correspondants sont marqués `test.fail`.

## Fonctionnement

- *(à corriger)* **Retirer un tag avec « × » en retire un second** : le champ est dans un `<label>`, qui renvoie le clic au premier bouton restant. (`TagsField.svelte`)
- **Les messages d'erreur du serveur sont remplacés par « Erreur » ou « error »** (mot de passe actuel incorrect, compte déjà existant, médias). Reproduit dans les pages du serveur.
- **Une image remplacée après retouche garde son ancien aperçu** tant que la page n'est pas rechargée, même en rouvrant la retouche : son adresse ne change pas. On risque de la retoucher deux fois.
- **Supprimer une section n'efface que son `_index.md`** : elle reste dans le menu, sous le nom de son dossier, avec ses pages.
- **Après cinq essais de connexion en une minute, le bon mot de passe est refusé avec « Identifiants invalides »**, sans dire d'attendre.
