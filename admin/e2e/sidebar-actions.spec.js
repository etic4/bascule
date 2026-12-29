// sidebar-actions.spec.js — Réordonner, redimensionner, petits écrans
import { test, expect, resetContent, loginViaUI, clickSection, clickPage, readSiteFile, waitForSidebar } from './helpers.js';

const weight = (path) => Number(readSiteFile(path).match(/^weight = (\d+)$/m)[1]);
const titles = (page, selector) => page.locator(selector).evaluateAll((els) =>
  els.map((el) => el.textContent.replace(/[⠿›\d]/g, '').trim()));

test.describe('Barre latérale', () => {
  test.beforeEach(async ({ page }) => {
    resetContent();
    await loginViaUI(page);
  });

  test('glisser une section change l\'ordre du menu', async ({ page }) => {
    test.fail(true, 'défaut connu, voir DEFAUTS.md');
    expect(await titles(page, '.sidebar-section-label')).toEqual(['Articles', 'À propos']);
    const about = page.locator('.sidebar-section-title', { hasText: 'À propos' });
    await about.dragTo(page.locator('.sidebar-section-title', { hasText: 'Articles' }), { targetPosition: { x: 40, y: 2 } });
    await expect.poll(() => titles(page, '.sidebar-section-label')).toEqual(['À propos', 'Articles']);
    await expect.poll(() => weight('content/a-propos/_index.md') < weight('content/articles/_index.md')).toBe(true);
  });

  test('glisser une page change son rang dans la section', async ({ page }) => {
    await clickSection(page, 'Articles');
    await page.locator('.sidebar-page', { hasText: 'Deuxième article' })
      .dragTo(page.locator('.sidebar-page', { hasText: 'Premier article' }), { targetPosition: { x: 40, y: 2 } });
    await expect.poll(() => titles(page, '.sidebar-section .sidebar-page')).toEqual(['Deuxième article', 'Premier article']);
    await expect.poll(() => weight('content/articles/deuxieme-article.md') < weight('content/articles/premier-article.md')).toBe(true);
    expect(readSiteFile('content/articles/premier-article.md')).toContain('Contenu du premier article.');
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
    await waitForSidebar(page);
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
