// toolbar.spec.js — Tests E2E de la toolbar ProseMirror
import { test, expect } from './helpers.js';
import { resetContent, loginViaUI, waitForSidebar, clickSection, clickPage, waitForEditor } from './helpers.js';

test.describe('Toolbar — Formatage', () => {
  test.beforeEach(async ({ page }) => {
    resetContent();
    await loginViaUI(page);
    // Charger un fichier pour activer l'éditeur
    await clickSection(page, 'Articles');
    await clickPage(page, 'Premier article');
    await waitForEditor(page);
  });

  test('la toolbar est visible avec tous les boutons', async ({ page }) => {
    const toolbar = page.locator('.toolbar:not(.toolbar-measure)');
    await expect(toolbar).toBeVisible();

    // Vérifier les boutons principaux
    await expect(toolbar.locator('button[title*="Gras"]')).toBeVisible();
    await expect(toolbar.locator('button[title*="Italique"]')).toBeVisible();
    await expect(toolbar.locator('button[title*="Code"]')).toBeVisible();
    await expect(toolbar.locator('button[title*="Titre 2"]')).toBeVisible();
    await expect(toolbar.locator('button[title*="Titre 3"]')).toBeVisible();
    await expect(toolbar.locator('button[title*="Paragraphe"]')).toBeVisible();
    await expect(toolbar.locator('button[title*="puces"]')).toBeVisible();
    await expect(toolbar.locator('button[title*="numérotée"]')).toBeVisible();
    await expect(toolbar.locator('button[title*="Citation"]')).toBeVisible();
    await expect(toolbar.locator('button[title*="Lien"]')).toBeVisible();
    await expect(toolbar.locator('button[title*="horizontale"]')).toBeVisible();
  });

  test('Ctrl+B applique le gras', async ({ page }) => {
    const editor = page.locator('.ProseMirror');
    await editor.click();

    // Sélectionner tout le texte et appliquer gras
    await page.keyboard.press('Control+a');
    await page.keyboard.press('Control+b');

    // Le contenu devrait maintenant être en gras (balise strong)
    const strong = editor.locator('strong');
    await expect(strong).toHaveCount(1);
  });

  test('Ctrl+I applique l\'italique', async ({ page }) => {
    const editor = page.locator('.ProseMirror');
    await editor.click();
    await page.keyboard.press('Control+a');
    await page.keyboard.press('Control+i');

    const em = editor.locator('em');
    await expect(em).toHaveCount(1);
  });

  test('bouton H2 transforme en titre', async ({ page }) => {
    const editor = page.locator('.ProseMirror');
    await editor.click();
    // Placer le curseur au début
    await page.keyboard.press('Home');

    // Cliquer sur H2
    await page.locator('.toolbar button[title*="Titre 2"]').click();

    // L'éditeur devrait contenir un h2
    await expect(editor.locator('h2')).toHaveCount(1);
  });

  test('bouton liste à puces crée une liste', async ({ page }) => {
    const editor = page.locator('.ProseMirror');
    await editor.click();
    await page.keyboard.press('Home');

    // Cliquer sur le bouton liste
    await page.locator('.toolbar button[title*="puces"]').click();

    await expect(editor.locator('ul')).toHaveCount(1);
  });

  test('bouton citation crée un blockquote', async ({ page }) => {
    const editor = page.locator('.ProseMirror');
    await editor.click();
    await page.keyboard.press('Home');

    await page.locator('.toolbar button[title*="Citation"]').click();

    await expect(editor.locator('blockquote')).toHaveCount(1);
  });

  test('bouton ligne horizontale insère un hr', async ({ page }) => {
    const editor = page.locator('.ProseMirror');
    await editor.click();
    await page.keyboard.press('End');
    await page.keyboard.press('Enter');

    await page.locator('.toolbar button[title*="horizontale"]').click();

    await expect(editor.locator('hr')).toHaveCount(1);
  });

  test('Ctrl+Z annule la dernière action', async ({ page }) => {
    const editor = page.locator('.ProseMirror');
    // Attendre que l'éditeur soit chargé et capturer le texte original
    await expect(editor).toContainText('premier article');
    const originalText = await editor.textContent();

    await editor.click();
    await page.keyboard.press('End');
    await page.keyboard.type(' texte ajouté');
    await expect(editor).toContainText('texte ajouté');

    // Undo
    await page.keyboard.press('Control+z');
    await expect(editor).toHaveText(originalText);
  });
});
