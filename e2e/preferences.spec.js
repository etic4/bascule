// preferences.spec.js — Thème, couleur et langue, conservés après rechargement
import { test, expect, resetContent, loginViaUI, openAdminPage } from './helpers.js';

const hasAccent = (page, color) => expect(page.locator('html')).toHaveCSS('--accent', new RegExp(`^${color}$`, 'i'));

test.describe('Préférences', () => {
  test.beforeEach(async ({ page }) => {
    resetContent();
    await loginViaUI(page);
    await openAdminPage(page, 'Préférences');
  });

  test('changer de thème', async ({ page }) => {
    const html = page.locator('html');
    await expect(page.locator('.theme-card.active')).toHaveText('Bascule');
    await hasAccent(page, '#c2185b');

    for (const [name, className, color] of [['Shadcn', 'theme-shadcn', '#c75300'], ['Classique', 'theme-classique', '#2563eb']]) {
      await page.locator('.theme-card', { hasText: name }).click();
      await expect(page.locator('.theme-card.active')).toHaveText(name);
      await expect(html).toHaveClass(new RegExp(className));
      await hasAccent(page, color);
    }
    await page.reload();
    await expect(html).toHaveClass(/theme-classique/);
    await hasAccent(page, '#2563eb');
  });

  test('choisir une couleur, propre à chaque thème, puis la réinitialiser', async ({ page }) => {
    await page.locator('.accent-preset[title="#0277BD"]').click();
    await hasAccent(page, '#0277bd');
    await page.locator('.theme-card', { hasText: 'Shadcn' }).click();
    await hasAccent(page, '#c75300');
    await page.locator('.theme-card', { hasText: 'Bascule' }).click();
    await hasAccent(page, '#0277bd');

    await page.locator('.accent-custom input').fill('#336699');
    await hasAccent(page, '#336699');
    await page.reload();
    await hasAccent(page, '#336699');

    await page.getByRole('button', { name: 'Réinitialiser' }).click();
    await hasAccent(page, '#c2185b');
  });

  test('passer en anglais', async ({ page }) => {
    await page.locator('.pref-select').selectOption('en');
    await expect(page.locator('.sidebar-sub-item', { hasText: 'Users' })).toBeVisible();
    await expect(page.locator('html')).toHaveAttribute('lang', 'en');
    await page.reload();
    await expect(page.locator('.sidebar-sub-item', { hasText: 'Users' })).toBeVisible();
    await expect(page.locator('html')).toHaveAttribute('lang', 'en');
  });
});
