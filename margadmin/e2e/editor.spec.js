// editor.spec.js — Tests E2E de l'éditeur ProseMirror
import { test, expect } from './helpers.js';
import { resetContent, loginViaUI, clickSection, clickPage, waitForEditor, waitForSidebar } from './helpers.js';

test.describe('Éditeur — Chargement et édition', () => {
  test.beforeEach(async ({ page }) => {
    resetContent();
    await loginViaUI(page);
  });

  test('sélectionner une section charge son contenu dans l\'éditeur', async ({ page }) => {
    await clickSection(page, 'À propos');
    await waitForEditor(page);
    const editor = page.locator('.ProseMirror');
    await expect(editor).toContainText('Page à propos');
  });

  test('sélectionner une page charge son contenu', async ({ page }) => {
    await clickSection(page, 'Articles');
    await clickPage(page, 'Premier article');
    await waitForEditor(page);
    const editor = page.locator('.ProseMirror');
    await expect(editor).toContainText('Contenu du premier article');
  });

  test('changer de fichier met à jour l\'éditeur', async ({ page }) => {
    // Charger premier article
    await clickSection(page, 'Articles');
    await clickPage(page, 'Premier article');
    await waitForEditor(page);
    await expect(page.locator('.ProseMirror')).toContainText('premier article');

    // Charger deuxième article
    await clickPage(page, 'Deuxième article');
    await page.waitForTimeout(300);
    await expect(page.locator('.ProseMirror')).toContainText('deuxième article');
  });

  test('écrire dans l\'éditeur met le dirty flag', async ({ page }) => {
    await clickSection(page, 'Articles');
    await clickPage(page, 'Premier article');
    await waitForEditor(page);

    // Bouton sauvegarder désactivé initialement
    await expect(page.locator('.frontmatter-form .btn-save')).toBeDisabled();

    // Taper du texte dans l'éditeur
    await page.locator('.ProseMirror').click();
    await page.keyboard.type(' Ajout de texte.');

    // Bouton sauvegarder activé après modification
    await expect(page.locator('.frontmatter-form .btn-save')).toBeEnabled();
  });

  test('Ctrl+S sauvegarde le fichier', async ({ page }) => {
    await clickSection(page, 'Articles');
    await clickPage(page, 'Premier article');
    await waitForEditor(page);

    // Modifier le contenu
    await page.locator('.ProseMirror').click();
    await page.keyboard.type(' Texte ajouté.');
    await expect(page.locator('.frontmatter-form .btn-save')).toBeEnabled();

    // Sauvegarder avec Ctrl+S
    await page.keyboard.press('Control+s');

    // Le message "Sauvegardé" apparaît dans la barre de statut
    await expect(page.locator('.status-bar')).toContainText('Sauvegardé', { timeout: 3000 });

    // Bouton sauvegarder désactivé après sauvegarde
    await expect(page.locator('.frontmatter-form .btn-save')).toBeDisabled();
  });

  test('le bouton Sauvegarder fonctionne', async ({ page }) => {
    await clickSection(page, 'Articles');
    await clickPage(page, 'Premier article');
    await waitForEditor(page);

    // Modifier et sauvegarder via le bouton
    await page.locator('.ProseMirror').click();
    await page.keyboard.type(' Modifié.');
    await page.locator('.frontmatter-form .btn-save').click();

    await expect(page.locator('.status-bar')).toContainText('Sauvegardé', { timeout: 3000 });
  });

  test('la sauvegarde persiste après rechargement', async ({ page }) => {
    // Charger un fichier
    await clickSection(page, 'Articles');
    await clickPage(page, 'Premier article');
    await waitForEditor(page);

    // Ajouter du texte et sauvegarder
    await page.locator('.ProseMirror').click();
    await page.keyboard.press('End');
    await page.keyboard.type(' Texte persistant.');
    await page.keyboard.press('Control+s');
    await expect(page.locator('.status-bar')).toContainText('Sauvegardé', { timeout: 3000 });

    // Recharger la page
    await page.reload();
    await waitForSidebar(page);

    // Recharger le même fichier
    await clickSection(page, 'Articles');
    await clickPage(page, 'Premier article');
    await waitForEditor(page);

    // Vérifier que le texte ajouté est toujours là
    await expect(page.locator('.ProseMirror')).toContainText('Texte persistant');
  });
});
