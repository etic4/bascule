// frontmatter.spec.js — Tests E2E du formulaire front matter
import { test, expect } from './helpers.js';
import { resetContent, loginViaUI, waitForSidebar, clickSection, clickPage, waitForEditor } from './helpers.js';

test.describe('Front Matter — Formulaire', () => {
  test.beforeEach(async ({ page }) => {
    resetContent();
    await loginViaUI(page);
  });

  test('pas de formulaire sans fichier sélectionné', async ({ page }) => {
    await expect(page.locator('.frontmatter-form')).toHaveCount(0);
  });

  test('affiche titre et bouton préférences pour une page', async ({ page }) => {
    await clickSection(page, 'Articles');
    await clickPage(page, 'Premier article');
    await waitForEditor(page);

    const form = page.locator('.frontmatter-form');
    await expect(form).toBeVisible();

    // Champ titre direct
    const titleInput = form.locator('input[type="text"]').first();
    await expect(titleInput).toHaveValue('Premier article');

    // Les autres champs (weight caché, content_source, tags) sont dans la modale
    await expect(form.locator('.btn-preferences')).toBeVisible();
  });

  test('affiche le champ sort_by pour une section', async ({ page }) => {
    await clickSection(page, 'Articles');
    await waitForEditor(page);

    // sort_by (libellé "Tri") est dans la modale de préférences
    await page.locator('.frontmatter-form .btn-preferences').click();
    const dialog = page.locator('.dialog');
    await expect(dialog).toBeVisible();
    await expect(dialog.locator('label:has-text("Tri") input[type="text"]')).toBeVisible();
  });

  test('modifier le titre active le dirty flag', async ({ page }) => {
    await clickSection(page, 'Articles');
    await clickPage(page, 'Premier article');
    await waitForEditor(page);

    await expect(page.locator('.frontmatter-form .btn-save')).toBeDisabled();

    // Modifier le titre via clavier (clear + type pour déclencher oninput)
    const titleInput = page.locator('.frontmatter-form input[type="text"]').first();
    await titleInput.click();
    await titleInput.press('Control+a');
    await titleInput.type('Titre modifié');

    await expect(page.locator('.frontmatter-form .btn-save')).toBeEnabled({ timeout: 3000 });
  });

  test('modifier un champ dans la modale active le dirty flag', async ({ page }) => {
    await clickSection(page, 'Articles');
    await waitForEditor(page);

    await expect(page.locator('.frontmatter-form .btn-save')).toBeDisabled();

    // Ouvrir la modale, modifier sort_by, sauvegarder la modale
    await page.locator('.frontmatter-form .btn-preferences').click();
    const dialog = page.locator('.dialog');
    const sortByInput = dialog.locator('label:has-text("Tri") input[type="text"]');
    await sortByInput.click();
    await sortByInput.press('Control+a');
    await sortByInput.type('weight');
    await dialog.locator('.btn-primary').click();
    await expect(page.locator('.dialog-overlay')).toHaveCount(0);

    await expect(page.locator('.frontmatter-form .btn-save')).toBeEnabled({ timeout: 3000 });
  });

  test('sauvegarde du front matter modifié persiste', async ({ page }) => {
    await clickSection(page, 'Articles');
    await clickPage(page, 'Premier article');
    await waitForEditor(page);

    // Modifier le titre
    const titleInput = page.locator('.frontmatter-form input[type="text"]').first();
    await titleInput.click();
    await titleInput.press('Control+a');
    await titleInput.type('Titre mis à jour');

    // Sauvegarder
    await page.keyboard.press('Control+s');
    await expect(page.locator('.status-bar')).toContainText('Sauvegardé', { timeout: 5000 });

    // Recharger
    await page.reload();
    await waitForSidebar(page);
    await clickSection(page, 'Articles');

    // Le titre devrait être mis à jour dans la sidebar aussi
    await clickPage(page, 'Titre mis à jour');
    await waitForEditor(page);

    await expect(page.locator('.frontmatter-form input[type="text"]').first()).toHaveValue('Titre mis à jour');
  });
});
