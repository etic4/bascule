// crud.spec.js — Tests E2E du CRUD complet (création, lecture, modification, suppression)
import { test, expect } from './helpers.js';
import { resetContent, loginViaUI, waitForSidebar, clickSection, clickPage, waitForEditor, addContent, fillNewContentDialog, readSiteFile, siteFileExists, writeSiteFile } from './helpers.js';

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

    // 5. Vérifier le fichier
    const file = readSiteFile('content/articles/mon-post.md');
    expect(file).toContain('title = "Mon Post"');
    expect(file).toContain('Contenu de mon post');

    // 6. Supprimer la page via le ConfirmDialog
    await page.locator('.frontmatter-form .btn-icon-danger').click();
    await page.locator('.confirm-dialog:visible .btn-danger').click();

    await expect.poll(() => siteFileExists('content/articles/mon-post.md')).toBe(false);
    await expect(page.locator('.sidebar-page', { hasText: 'Mon Post' })).toHaveCount(0);
  });

  test('supprimer une section supprime aussi ses pages', async ({ page }) => {
    // Sélectionner la section "À propos" (charge _index.md)
    await clickSection(page, 'À propos');
    await waitForEditor(page);

    // Confirmer la suppression via le ConfirmDialog
    await page.locator('.frontmatter-form .btn-icon-danger').click();
    await expect(page.locator('.confirm-message')).toContainText('a-propos/, avec toutes ses pages');
    await page.locator('.confirm-dialog:visible .btn-danger').click();

    // Attendre le rafraîchissement et le message
    await expect(page.locator('.status-bar')).toContainText('Supprimé', { timeout: 3000 });

    expect(siteFileExists('content/a-propos')).toBe(false);
    expect(siteFileExists('content/articles/premier-article.md')).toBe(true);
    await expect(page.locator('.sidebar-section-label')).toHaveText(['Articles']);
  });

  test('créer une section à la racine, puis ne garder qu\'elle', async ({ page }) => {
    await page.locator('.sidebar-new-section').click();
    await expect(page.locator('.dialog:visible h2')).toHaveText('Nouvelle section');
    await fillNewContentDialog(page, 'Agenda');
    await expect(page.locator('.sidebar-section-label')).toHaveText(['Articles', 'À propos', 'Agenda']);
    expect(readSiteFile('content/agenda/_index.md')).toContain('title = "Agenda"');

    for (const title of ['Articles', 'À propos']) {
      await clickSection(page, title);
      await expect(page.locator('#page-title')).toHaveValue(title);
      await page.locator('.frontmatter-form .btn-icon-danger').click();
      await page.locator('.confirm-dialog:visible .btn-danger').click();
      await expect(page.locator('.status-bar')).toContainText('Supprimé');
    }
    await clickSection(page, 'Agenda');
    await expect(page.locator('#page-title')).toHaveValue('Agenda');
    await expect(page.locator('.frontmatter-form .btn-icon-danger')).toBeDisabled();
  });

  test('un menu plein ne propose plus de nouvelle section', async ({ page }) => {
    writeSiteFile('site.toml', `${readSiteFile('site.toml')}\n[menu]\nmax_sections = 3\n`);
    await page.reload();
    const add = page.locator('.sidebar-new-section');
    await add.click();
    await fillNewContentDialog(page, 'Agenda');
    await expect(add).toBeDisabled();
    await expect(add).toHaveAttribute('title', /limité à 3 sections/);
  });

  test('une section sans _index.md s\'ouvre, se renomme et se supprime', async ({ page }) => {
    writeSiteFile('content/orpheline/page.md', '+++\ntitle = "Page"\n+++\n');
    await page.reload();
    await clickSection(page, 'orpheline');
    await waitForEditor(page);
    await expect(page.locator('#page-title')).toHaveValue('orpheline');
    await page.fill('#page-title', 'Retrouvée');
    await page.locator('.btn-save').click();
    await expect(page.locator('.sidebar-section-label', { hasText: 'Retrouvée' })).toBeVisible();
    expect(readSiteFile('content/orpheline/_index.md')).toContain('title = "Retrouvée"');

    await page.locator('.frontmatter-form .btn-icon-danger').click();
    await page.locator('.confirm-dialog:visible .btn-danger').click();
    await expect.poll(() => siteFileExists('content/orpheline')).toBe(false);
  });

  test('refuser la suppression ne supprime pas', async ({ page }) => {
    await clickSection(page, 'À propos');
    await waitForEditor(page);

    // Refuser la suppression via le ConfirmDialog
    await page.locator('.frontmatter-form .btn-icon-danger').click();
    await page.locator('.confirm-dialog:visible button:has-text("Annuler")').click();

    await page.waitForTimeout(300);

    // La section existe toujours
    expect(siteFileExists('content/a-propos/_index.md')).toBe(true);
  });
});
