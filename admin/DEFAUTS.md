# Défauts connus de l'interface

Relevés pendant le remplacement de la SPA. L'interface est reproduite telle quelle ; ces points seront traités ensuite, sauf ceux marqués « à corriger », qui abîment le contenu du site et seront corrigés en réécrivant l'écran. Les tests e2e correspondants sont marqués `test.fail`.

## Fonctionnement

- *(à corriger)* **Réordonner les sections ne marche pas** dès que le site a une page d'accueil : les index sont décalés d'un cran, donc une autre section est déplacée, puis l'écriture échoue sur `_index.md/_index.md`. (`reorderSections`, `src/lib/stores/content.svelte.js`)
- *(à corriger)* **Réordonner les pages d'une section qui contient des sous-sections** compte les index sans elles mais déplace dans la liste complète. Déduit du code, sans test. (`reorderPages`, même fichier)
- *(à corriger)* **Retirer un tag avec « × » en retire un second** : le champ est dans un `<label>`, qui renvoie le clic au premier bouton restant. (`TagsField.svelte`)
- **Les messages d'erreur du serveur sont remplacés par « Erreur » ou « error »** (mot de passe actuel incorrect, compte déjà existant, médias). Reproduit dans les pages du serveur.
- **Après cinq essais de connexion en une minute, le bon mot de passe est refusé avec « Identifiants invalides »**, sans dire d'attendre.
