// links.spec.js — Liens : externes, internes, ancres, info-bulle
import { test, expect, resetContent, loginViaUI, openContent, writeSiteFile, expectBody, save, selectText, toolbarButton } from './helpers.js';

const FILE = 'content/articles/premier-article.md';

async function openLinkDialog(page, text) {
  await selectText(page, text);
  await toolbarButton(page, 'Lien').click();
  const dialog = page.locator('.link-dialog');
  await expect(dialog.getByPlaceholder('Texte affiché')).toHaveValue(text);
  return dialog;
}

test.describe('Liens', () => {
  test.beforeEach(async ({ page }) => {
    resetContent();
    writeSiteFile(FILE, '+++\ntitle = "Premier article"\nweight = 1\n+++\n\n## Un titre\n\nVoir la suite ici.\n');
    await loginViaUI(page);
    await openContent(page, 'Articles', 'Premier article');
  });

  test('créer un lien externe avec une infobulle', async ({ page }) => {
    const dialog = await openLinkDialog(page, 'la suite');
    await expect(dialog.getByRole('button', { name: 'OK' })).toBeDisabled();
    await dialog.getByPlaceholder('https://...').fill('https://example.org/');
    await dialog.getByPlaceholder('Infobulle (optionnel)').fill('Un site');
    await dialog.getByRole('button', { name: 'OK' }).click();
    await expect(dialog).toHaveCount(0);
    await save(page);
    await expectBody(FILE, '## Un titre\n\nVoir [la suite](https://example.org/ "Un site") ici.');
  });

  test('créer un lien vers une page du site', async ({ page }) => {
    const dialog = await openLinkDialog(page, 'la suite');
    await dialog.getByRole('button', { name: 'Lien interne' }).click();
    await dialog.locator('.link-section-item', { hasText: 'Articles' }).click();
    await dialog.locator('.link-child-item', { hasText: 'Deuxième article' }).click();
    await dialog.getByRole('button', { name: 'OK' }).click();
    await save(page);
    await expectBody(FILE, '## Un titre\n\nVoir [la suite](@/articles/deuxieme-article) ici.');
  });

  test('créer un lien vers un titre de la page', async ({ page }) => {
    const dialog = await openLinkDialog(page, 'la suite');
    await dialog.getByRole('button', { name: 'Ancre' }).click();
    await dialog.locator('.link-page-item', { hasText: 'Un titre' }).click();
    await dialog.getByRole('button', { name: 'OK' }).click();
    await save(page);
    await expectBody(FILE, '## Un titre\n\nVoir [la suite](#un-titre) ici.');
  });

  test('l\'info-bulle modifie puis supprime un lien', async ({ page }) => {
    let dialog = await openLinkDialog(page, 'la suite');
    await dialog.getByPlaceholder('https://...').fill('https://example.org/');
    await dialog.getByRole('button', { name: 'OK' }).click();

    const link = page.locator('.editor-column .ProseMirror a');
    const tooltip = page.locator('.link-tooltip');
    await link.click();
    await expect(tooltip.locator('.link-tooltip-url')).toHaveText('https://example.org/');
    await tooltip.getByTitle('Modifier').click();
    dialog = page.locator('.link-dialog');
    await expect(dialog.getByPlaceholder('https://...')).toHaveValue('https://example.org/');
    await dialog.getByPlaceholder('https://...').fill('https://example.com/');
    await dialog.getByRole('button', { name: 'OK' }).click();
    await save(page);
    await expectBody(FILE, '## Un titre\n\nVoir [la suite](https://example.com/) ici.');

    await page.waitForTimeout(600); // sinon l'éditeur y voit un double-clic
    await link.click();
    await tooltip.getByTitle('Supprimer le lien').click();
    await expect(tooltip).toHaveCount(0);
    await save(page);
    await expectBody(FILE, '## Un titre\n\nVoir la suite ici.');
  });
});
