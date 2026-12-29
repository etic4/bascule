// server-pages.spec.js — Pages générées par le serveur, sous /admin/
import { test, expect, resetContent, login, apiPost, openAdminPage } from './helpers.js';

const fold = (page, key) => page.locator(`[data-fold="${key}"]`);

test.describe('Pages du serveur', () => {
  test.beforeEach(async ({ page }) => {
    resetContent();
    await login(page);
  });

  test('la barre latérale garde son état d\'une page à l\'autre', async ({ page }) => {
    await expect(fold(page, 'menu:admin')).toBeVisible();
    await expect(fold(page, 'menu:content')).toBeHidden();
    await page.locator('.sidebar-nav-item', { hasText: 'Contenu' }).click();
    await expect(fold(page, 'menu:content')).toBeVisible();
    await expect(page.locator('.sidebar-section')).not.toHaveCount(0);

    const { x, y, width } = await page.locator('.sidebar').boundingBox();
    expect(Math.round(width)).toBe(256);
    await page.mouse.move(x + width - 2, y + 300);
    await page.mouse.down();
    await page.mouse.move(x + 319, y + 300);
    await page.mouse.up();

    await page.reload();
    await expect(fold(page, 'menu:content')).toBeVisible();
    await expect.poll(async () => Math.round((await page.locator('.sidebar').boundingBox()).width)).toBe(321);

    await page.locator('.sidebar-toggle').click();
    await page.reload();
    await expect(page.locator('.sidebar')).not.toHaveClass(/open/);
  });

  test('cliquer une section la déplie et ouvre l\'éditeur', async ({ page }) => {
    await page.locator('.sidebar-nav-item', { hasText: 'Contenu' }).click();
    await page.locator('.sidebar-section-title', { hasText: 'Articles' }).click();
    await expect(page.locator('.frontmatter-form input[type="text"]')).toHaveValue('Articles');
    await expect(page).toHaveURL('/');
    await page.goto('/admin/');
    await expect(fold(page, 'articles')).toBeVisible();
  });

  test('le menu « + » propose une page ou une sous-section', async ({ page }) => {
    await page.locator('.sidebar-nav-item', { hasText: 'Contenu' }).click();
    const add = page.locator('.sidebar-section-title', { hasText: 'Articles' }).locator('.sidebar-section-add');
    const menu = page.locator('.sidebar-context-menu');
    await add.click();
    await expect(menu.locator('a:visible')).toHaveCount(2);
    await page.keyboard.press('Escape');
    await expect(menu).toBeHidden();
    await expect(page).toHaveURL('/admin/');
    await add.click();
    await menu.locator('a').first().click();
    await expect(page.locator('.dialog')).toBeVisible();
  });

  test('prendre un snapshot sans quitter la page', async ({ page }) => {
    await apiPost('/content/page', { section: 'articles', slug: 'neuve', title: 'Neuve', weight: 1 });
    const status = page.locator('.sidebar-snapshot');
    await status.getByRole('button').click();
    await expect(status).toContainText('Snapshot enregistré');
    await status.getByRole('button').click();
    await expect(status).toContainText('Rien de nouveau');
    await expect(status.locator('.sidebar-snapshot-message')).toHaveCount(0, { timeout: 6000 });
  });

  test('les dialogues se ferment par Échap ou en cliquant à côté', async ({ page }) => {
    const dialog = page.locator('#password-dialog');
    for (const close of [() => page.keyboard.press('Escape'), () => page.mouse.click(5, 5), () => dialog.getByText('Annuler').click()]) {
      await page.locator('.user-menu-btn').click();
      await page.getByRole('button', { name: 'Changer le mot de passe' }).click();
      await page.fill('#cp-current', 'x');
      await expect(page.locator('.user-dropdown')).toBeHidden();
      await close();
      await expect(dialog).toBeHidden();
      await expect(page.locator('#cp-current')).toHaveValue('');
    }
  });

  test('l\'historique suit les snapshots sans refermer ce qui est ouvert', async ({ page }) => {
    await apiPost('/content/page', { section: 'articles', slug: 'neuve', title: 'Neuve', weight: 1 });
    await apiPost('/snapshots', {});
    await openAdminPage(page, 'Historique');
    const entries = page.locator('.snapshot-entry');
    const count = await entries.count();
    const toggle = entries.first().locator('.snapshot-toggle');
    await toggle.click();
    await expect(page.locator('.change-path')).toHaveText('content/articles/neuve.md');
    await expect(toggle).toHaveAttribute('aria-expanded', 'true');

    await apiPost('/content/page', { section: 'articles', slug: 'autre', title: 'Autre', weight: 1 });
    await page.locator('.sidebar-snapshot').getByRole('button').click();
    await expect(entries).toHaveCount(count + 1);
    await expect(entries.nth(1).locator('.change-path')).toHaveText('content/articles/neuve.md');
    await entries.nth(1).locator('.snapshot-toggle').click();
    await expect(page.locator('.change-path')).toHaveCount(0);
  });

  test('se déconnecter par le menu utilisateur', async ({ page }) => {
    await page.locator('.user-menu-btn').click();
    await page.getByRole('button', { name: 'Déconnexion' }).click();
    await expect(page.locator('#login-username')).toBeVisible();
    await page.goto('/admin/');
    await expect(page.locator('#login-username')).toBeVisible();
  });

  test('sur petit écran, la barre latérale s\'ouvre par-dessus la page', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 844 });
    await page.goto('/admin/');
    const link = page.locator('.sidebar-sub-item', { hasText: 'Activité' });
    await expect(link).not.toBeInViewport();
    await page.locator('.sidebar-toggle').click();
    await expect(link).toBeInViewport();
    await page.locator('.sidebar-overlay').click({ position: { x: 350, y: 400 } });
    await expect(link).not.toBeInViewport();
  });
});
