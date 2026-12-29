# Tests de l'interface dans le navigateur

Playwright est la seule dépendance npm. Elle ne sert qu'aux tests : Bascule se compile avec Go seul.

```bash
npm ci
npx playwright install chromium
npm test                    # compile Bascule et lance tous les tests
npm test -- links.spec.js   # un seul fichier
```

Pour lancer plusieurs suites à la fois, donner à chacune son port et son dossier : `BASCULE_E2E_PORT`, `BASCULE_E2E_DIR`.

## Captures d'écran

Elles montrent chaque écran, sur grand et petit écran, dans les trois thèmes et en anglais. Elles servent à vérifier qu'une modification ne change pas l'apparence. Compiler d'abord Bascule (`make build`).

```bash
npm run captures -- captures/avant      # avant une modification
npm run captures -- captures/apres      # après
npm run captures:compare -- captures/avant captures/apres captures/comparaison.html
```

Le pourcentage sert à trier les écrans, pas à juger : ouvrir la page et regarder. Les captures ne sont pas versionnées, car le rendu dépend des polices de la machine.
