// highlight-custom.spec.js — bug du surligneur couleur custom
//
// Cause racine identifiée : le handler click-outside de Toolbar.svelte ferme
// le dropdown dès qu'on clique à l'intérieur, parce qu'il ne reconnaît que
// `.toolbar-menu` comme parent sûr — or le dropdown desktop du surligneur
// utilise `.toolbar-dropdown-wrap`. Conséquence :
//   - clic sur la pastille `<label class="color-custom">`
//   - capture handler document → openMenu = null → dropdown démonté
//   - le default-action du label a quand même ouvert le picker natif
//   - events du picker partent sur un <input> détaché → perdus
//   - aucun <mark> n'est jamais créé
//
// Le callout n'est pas touché : son dialog est rendu par <Editor>, pas par
// <Toolbar>, donc le $effect scope Toolbar n'intercepte pas ses clics.
//
// Ces deux tests font le même scénario ; le callout doit passer, le
// surligneur doit échouer dans l'état actuel.
import { test, expect } from './helpers.js';
import { resetContent, loginViaUI, clickSection, clickPage, waitForEditor } from './helpers.js';

async function flushSvelte(page) {
  await page.evaluate(() => new Promise((r) =>
    requestAnimationFrame(() => requestAnimationFrame(r))
  ));
}

test.describe('ColorPickerInline — dropdown reste monté pendant le clic custom', () => {
  test.beforeEach(async ({ page }) => {
    resetContent();
    await loginViaUI(page);
    await clickSection(page, 'Articles');
    await clickPage(page, 'Premier article');
    await waitForEditor(page);
  });

  // Callout — marche
  test('callout : cliquer la pastille custom garde le dialog monté', async ({ page }) => {
    const editor = page.locator('.ProseMirror');
    await editor.click();
    await page.keyboard.press('End');

    await page.locator('.toolbar:not(.toolbar-measure) button[title*="Encadré"]').click();
    // Le crayon d'édition est display:none jusqu'au hover du callout.
    const callout = page.locator('.pm-callout-nodeview').first();
    await expect(callout).toBeVisible();
    await callout.hover();
    await page.locator('.pm-callout-edit-btn').first().click();
    const dialog = page.locator('.callout-editor-dialog');
    await expect(dialog).toBeVisible();

    // Cliquer la pastille custom de la ligne bgColor
    const customLabel = dialog.locator('.callout-color-row').first().locator('.color-custom');
    await customLabel.click();
    await flushSvelte(page);

    // Le dialog DOIT toujours être visible, sinon l'input serait détaché
    await expect(dialog).toBeVisible();
    await expect(dialog.locator('input[type="color"]').first()).toBeAttached();
  });

  // Surligneur — casse
  test('surligneur : cliquer la pastille custom ferme le dropdown (bug)', async ({ page }) => {
    const editor = page.locator('.ProseMirror');
    await editor.click();
    await page.keyboard.press('Control+a');

    await page.locator('.toolbar:not(.toolbar-measure) button[title*="Surligner"]').click();
    const dropdown = page.locator('.toolbar-dropdown-colors');
    await expect(dropdown).toBeVisible();

    // Cliquer la pastille custom
    const customLabel = dropdown.locator('.color-custom');
    await customLabel.click();
    await flushSvelte(page);

    // Le dropdown DEVRAIT toujours être monté pour que les events du picker
    // natif atteignent l'input. Dans l'état buggé, il disparaît.
    await expect(dropdown).toHaveCount(1);
  });
});
