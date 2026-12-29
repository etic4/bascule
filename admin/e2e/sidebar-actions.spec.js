// sidebar-actions.spec.js — Réordonner, redimensionner, petits écrans
import { test, expect, resetContent, loginViaUI, clickSection, clickPage, readSiteFile, writeSiteFile, openSpa, waitForEditor } from './helpers.js';

const weight = (path) => Number(readSiteFile(path).match(/^weight = (\d+)$/m)[1]);
const titles = (page, selector) => page.locator(selector).evaluateAll((els) =>
  els.map((el) => el.textContent.replace(/[⠿›\d]/g, '').trim()));

const drag = (page, from, to, y) => from.dragTo(to, { targetPosition: { x: 40, y } });

// La barre latérale est écrite deux fois tant que l'éditeur est dans la SPA.
for (const [name, open] of [['pages du serveur', () => {}], ['éditeur', openSpa]]) {
  test.describe(`Réordonner — ${name}`, () => {
    test.beforeEach(async ({ page }) => {
      resetContent();
      await loginViaUI(page);
      await open(page);
    });

    test('glisser une section change l\'ordre du menu', async ({ page }) => {
      const section = (title) => page.locator('.sidebar-section-title', { hasText: title });
      expect(await titles(page, '.sidebar-section-label')).toEqual(['Articles', 'À propos']);
      await drag(page, section('À propos'), section('Articles'), 2);
      await expect.poll(() => titles(page, '.sidebar-section-label')).toEqual(['À propos', 'Articles']);
      expect(weight('content/a-propos/_index.md')).toBeLessThan(weight('content/articles/_index.md'));
      await page.reload();
      await expect.poll(() => titles(page, '.sidebar-section-label')).toEqual(['À propos', 'Articles']);
    });

    test('glisser une page change son rang, sans toucher aux sous-sections', async ({ page }) => {
      writeSiteFile('content/articles/archives/_index.md', '+++\ntitle = "Archives"\nweight = 1\n+++\n');
      await page.reload();
      await clickSection(page, 'Articles');
      await waitForEditor(page);
      if (name === 'pages du serveur') await page.goto('/admin/');
      const item = (title) => page.locator('.sidebar-page', { hasText: title });
      await drag(page, item('Deuxième article'), item('Premier article'), 2);
      await expect.poll(() => titles(page, '.sidebar-section .sidebar-page')).toEqual(['Deuxième article', 'Premier article']);
      expect(weight('content/articles/deuxieme-article.md')).toBeLessThan(weight('content/articles/premier-article.md'));
      expect(weight('content/articles/archives/_index.md')).toBe(1);
      expect(readSiteFile('content/articles/premier-article.md')).toContain('Contenu du premier article.');

      // En bas de la liste, et sans effet hors de sa liste
      await drag(page, item('Deuxième article'), item('Premier article'), 25);
      await expect.poll(() => titles(page, '.sidebar-section .sidebar-page')).toEqual(['Premier article', 'Deuxième article']);
      await drag(page, item('Premier article'), page.locator('.sidebar-section-title', { hasText: 'À propos' }), 20);
      expect(await titles(page, '.sidebar-section .sidebar-page')).toEqual(['Premier article', 'Deuxième article']);
      await expect(page.locator('.dragging, .drop-before, .drop-after')).toHaveCount(0);
    });
  });
}

test.describe('Barre latérale de l\'éditeur', () => {
  test.beforeEach(async ({ page }) => {
    resetContent();
    await loginViaUI(page);
    await openSpa(page);
  });

  test('la largeur choisie est conservée après rechargement', async ({ page }) => {
    const sidebar = page.locator('.sidebar');
    const width = async () => Math.round((await sidebar.boundingBox()).width);
    await expect.poll(width).toBe(256);
    const box = await sidebar.boundingBox();
    await page.locator('.sidebar-resize-handle').hover();
    await page.mouse.down();
    await page.mouse.move(box.x + box.width + 60, 300, { steps: 5 });
    await page.mouse.up();
    await expect.poll(width).toBeGreaterThan(300);
    const chosen = await width();
    await page.reload();
    await expect.poll(width).toBe(chosen);
  });

  test('sur petit écran, elle s\'ouvre à la demande et se ferme au choix d\'une page', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 800 });
    const overlay = page.locator('.sidebar-overlay');
    const toggle = page.locator('.sidebar-toggle');
    await expect(overlay).toHaveCount(0);
    await toggle.click();
    await expect(overlay).toBeVisible();
    await clickSection(page, 'Articles');
    await expect(overlay).toHaveCount(0);
    await toggle.click();
    await clickPage(page, 'Premier article');
    await expect(overlay).toHaveCount(0);
    await expect(page.locator('.editor-column .ProseMirror')).toContainText('Contenu du premier article.');
    await toggle.click();
    await overlay.click({ position: { x: 380, y: 400 } });
    await expect(overlay).toHaveCount(0);
  });
});
