// build-preview.spec.js — Tests E2E du build Bascule et de la prévisualisation
import { test, expect } from './helpers.js';
import { resetContent, loginViaUI, clickSection, clickPage, waitForEditor, apiPost } from './helpers.js';
import fs from 'fs';

test.describe('Build & Preview', () => {
  test.beforeEach(async ({ page }) => {
    resetContent();
    await loginViaUI(page);
  });

  test('POST /api/build génère le dossier public/', async () => {
    // Le build à la sauvegarde n'est pas automatique — c'est un appel
    // explicite à /api/build qui produit public/. On teste cette chaîne
    // via l'API pour éviter de dépendre d'un comportement UI qui n'existe pas.
    await apiPost('/build', {});
    expect(fs.existsSync('/tmp/bascule-e2e-test/public')).toBe(true);
    expect(fs.existsSync('/tmp/bascule-e2e-test/public/index.html')).toBe(true);
  });
});
