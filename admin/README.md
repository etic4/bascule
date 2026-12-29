# Bascule — interface d'administration (SPA)

Interface d'administration pour Bascule, construite avec Svelte 5 et ProseMirror.

## Quick start

```bash
npm install
npm run dev      # Vite sur :1420, proxy /api → :8090
```

Le backend Bascule doit tourner sur le port 8090.

## Structure

```
src/
├── App.svelte                    # Composant racine (layout, routing état)
├── components/
│   ├── Sidebar.svelte            # Arbre de navigation (sections/pages)
│   ├── Editor.svelte             # Éditeur WYSIWYG ProseMirror
│   ├── Toolbar.svelte            # Barre d'outils de mise en forme
│   ├── FrontMatterForm.svelte    # Formulaire title/weight
│   ├── BuildPanel.svelte         # Lancement build + affichage résultat
│   ├── PreviewPanel.svelte       # Prévisualisation
│   ├── DeployPanel.svelte        # Panel déploiement
│   ├── NewContentDialog.svelte   # Dialog création section/page
│   ├── ConfirmDialog.svelte      # Dialog de confirmation
│   └── InputDialog.svelte        # Dialog saisie texte
├── lib/
│   ├── api.js                    # Appels fetch vers le backend Go
│   ├── api.test.js               # Tests unitaires API (14 tests)
│   ├── editor/
│   │   ├── setup.js              # Configuration ProseMirror (schema, plugins)
│   │   ├── markdown.js           # Sérialisation/parsing Markdown
│   │   └── markdown.test.js      # Tests unitaires Markdown (10 tests)
│   └── stores/
│       ├── content.svelte.js     # Store contenu (arbre, fichier courant)
│       ├── editor.svelte.js      # Store éditeur (dirty, panels)
│       └── settings.svelte.js    # Store paramètres (localStorage)
```

La feuille de style, les icônes et les traductions sont dans `../bascule/ui/`, partagées avec les pages générées par le serveur.

## Commandes

```bash
npm install        # Installer les dépendances
npm run dev        # Serveur de développement Vite (:1420, proxy /api → :8090)
npm run build      # Build production dans dist/
npm test           # Tests unitaires vitest (24 tests)
npm run test:e2e   # Tests E2E Playwright
```

Pour lancer plusieurs suites e2e à la fois, donner à chacune son port et son dossier : `BASCULE_E2E_PORT`, `BASCULE_E2E_DIR`. Les défauts connus de l'interface sont listés dans `DEFAUTS.md`.

## Captures d'écran

L'apparence doit rester la même pendant le remplacement de la SPA. Les captures montrent chaque écran, sur grand et petit écran, dans les trois thèmes et en anglais. Compiler d'abord le binaire et l'interface (`make build`).

```bash
npm run captures -- captures/reference      # avant une modification
npm run captures -- captures/actuel         # après
npm run captures:compare -- captures/reference captures/actuel captures/comparaison.html
```

La référence est l'interface Svelte complète, avant tout remplacement. Le pourcentage sert à trier les écrans, pas à juger : ouvrir la page et regarder. Le dossier `captures/` n'est pas versionné, car le rendu dépend des polices de la machine.

## Stack

- **Svelte 5** — framework UI avec runes ($state, $effect, $bindable)
- **Vite 6** — bundler et serveur de développement
- **ProseMirror** — éditeur WYSIWYG (prosemirror-markdown, prosemirror-commands, etc.)
- **vitest** — tests unitaires
- **Playwright** — tests E2E
