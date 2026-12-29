// crud.spec.js — Tests E2E du CRUD complet (création, lecture, modification, suppression)
import { test, expect } from './helpers.js';
import { resetContent, loginViaUI, waitForSidebar, clickSection, clickPage, waitForEditor, apiGet, addContent, fillNewContentDialog } from './helpers.js';

test.describe('CRUD — Cycle complet', () => {
  test.beforeEach(async ({ page }) => {
    resetContent();
    await loginViaUI(page);
  });

  test('ajouter une page via le menu +, éditer, sauvegarder, supprimer', async ({ page }) => {
    // 1. Créer une page dans "Articles" via le menu contextuel
    await addContent(page, 'Articles', 'Nouvelle page');
    const dialog = page.locator('.dialog:visible');
    await expect(dialog).toBeVisible();
    await dialog.locator('input[type="text"]').first().fill('Mon Post');
    // Le slug doit être auto-généré
    await expect(dialog.locator('input[type="text"]').nth(1)).toHaveValue('mon-post');
    await dialog.locator('button:has-text("Créer")').click();
    await expect(page.locator('.dialog-overlay:visible')).toHaveCount(0);

    // 2. Naviguer vers la page créée
    await clickSection(page, 'Articles');
    await clickPage(page, 'Mon Post');
    await waitForEditor(page);

    // 3. Vérifier le front matter
    await expect(page.locator('.frontmatter-form input[type="text"]').first()).toHaveValue('Mon Post');

    // 4. Éditer le contenu
    await page.locator('.ProseMirror').click();
    await page.keyboard.type('Contenu de mon post.');
    await page.keyboard.press('Control+s');
    await expect(page.locator('.status-bar')).toContainText('Sauvegardé', { timeout: 3000 });

    // 5. Vérifier la persistance via l'API
    const file = await apiGet('/content/read?path=articles/mon-post.md');
    expect(file.front_matter.title).toBe('Mon Post');
    expect(file.body).toContain('Contenu de mon post');

    // 6. Supprimer la page via le ConfirmDialog
    await page.locator('.frontmatter-form .btn-icon-danger').click();
    await page.locator('.confirm-dialog:visible .btn-danger').click();

    // Attendre que la sidebar se rafraîchisse
    await page.waitForTimeout(1000);

    // Vérifier que la page n'existe plus via l'API
    const content = await apiGet('/content');
    const articles = content.find(s => s.name === 'articles');
    const pages = articles.children.filter(c => !c.is_section);
    expect(pages.find(p => p.name === 'mon-post')).toBeUndefined();
  });

  test('supprimer une section supprime le _index.md', async ({ page }) => {
    // Sélectionner la section "À propos" (charge _index.md)
    await clickSection(page, 'À propos');
    await waitForEditor(page);

    // Confirmer la suppression via le ConfirmDialog
    await page.locator('.frontmatter-form .btn-icon-danger').click();
    await page.locator('.confirm-dialog:visible .btn-danger').click();

    // Attendre le rafraîchissement et le message
    await expect(page.locator('.status-bar')).toContainText('Supprimé', { timeout: 3000 });

    // Vérifier que le fichier a bien été supprimé via l'API
    try {
      await apiGet('/content/read?path=a-propos/_index.md');
      throw new Error('Le fichier devrait être supprimé');
    } catch {
      // Attendu : le fichier n'existe plus
    }
  });

  test('refuser la suppression ne supprime pas', async ({ page }) => {
    await clickSection(page, 'À propos');
    await waitForEditor(page);

    // Refuser la suppression via le ConfirmDialog
    await page.locator('.frontmatter-form .btn-icon-danger').click();
    await page.locator('.confirm-dialog:visible button:has-text("Annuler")').click();

    await page.waitForTimeout(300);

    // La section existe toujours
    const content = await apiGet('/content');
    expect(content.find(s => s.name === 'a-propos')).toBeDefined();
  });
});
