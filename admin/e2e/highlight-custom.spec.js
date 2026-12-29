// highlight-custom.spec.js — couleur personnalisée du surligneur et des encadrés
//
// Cliquer la pastille ouvre le sélecteur de couleur du navigateur. Le menu ou
// le dialogue doit rester ouvert, sinon la couleur choisie est perdue.
import { test, expect } from './helpers.js';
import { resetContent, loginViaUI, clickSection, clickPage, waitForEditor } from './helpers.js';

async function nextFrames(page) {
  await page.evaluate(() => new Promise((r) =>
    requestAnimationFrame(() => requestAnimationFrame(r))
  ));
}

test.describe('Couleur personnalisée', () => {
  test.beforeEach(async ({ page }) => {
    resetContent();
    await loginViaUI(page);
    await clickSection(page, 'Articles');
    await clickPage(page, 'Premier article');
    await waitForEditor(page);
  });

  test('encadré : cliquer la pastille garde le dialogue ouvert', async ({ page }) => {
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
    await nextFrames(page);

    await expect(dialog).toBeVisible();
    await expect(dialog.locator('input[type="color"]').first()).toBeAttached();
  });

  test('surligneur : cliquer la pastille garde le menu ouvert', async ({ page }) => {
    const editor = page.locator('.ProseMirror');
    await editor.click();
    await page.keyboard.press('Control+a');

    await page.locator('.toolbar:not(.toolbar-measure) button[title*="Surligner"]').click();
    const dropdown = page.locator('.toolbar-dropdown-colors');
    await expect(dropdown).toBeVisible();

    // Cliquer la pastille custom
    const customLabel = dropdown.locator('.color-custom');
    await customLabel.click();
    await nextFrames(page);

    await expect(dropdown).toBeVisible();
  });
});
