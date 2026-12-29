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

  test('toggle "Aperçu du site" dans la status-bar', async ({ page }) => {
    // Le bouton "Aperçu du site" n'apparaît qu'en vue éditeur ; on sélectionne
    // d'abord une page pour basculer activeView='editor'.
    await clickSection(page, 'Articles');
    await clickPage(page, 'Premier article');
    await waitForEditor(page);

    const previewSiteBtn = page.locator('.status-bar button').filter({ hasText: 'Aperçu du site' });
    await expect(previewSiteBtn).toBeVisible();

    // L'action réelle ouvre une nouvelle fenêtre — on intercepte pour ne
    // pas la laisser vivre. Ensuite le bouton bascule sur "Stopper…".
    const popupPromise = page.waitForEvent('popup').catch(() => null);
    await previewSiteBtn.click();
    const popup = await popupPromise;
    if (popup) await popup.close();

    // Le bouton bascule sur "Stopper la prévisualisation".
    const stopBtn = page.locator('.status-bar button').filter({ hasText: 'Stopper la prévisualisation' });
    await expect(stopBtn).toBeVisible({ timeout: 10000 });

    // Cliquer pour arrêter.
    await stopBtn.click();
    await expect(previewSiteBtn).toBeVisible();
  });
});
