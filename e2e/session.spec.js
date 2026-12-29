// session.spec.js — Connexion et déconnexion
import { BASE_URL } from './env.js';
import { test, expect, resetContent, loginViaUI, logoutViaUI, openContent, sessionCookie, save, readBody } from './helpers.js';

test.describe('Session', () => {
  test.beforeEach(() => resetContent());

  test('un mauvais mot de passe est refusé, puis le bon est accepté', async ({ page }) => {
    await page.goto('/');
    await expect(page.locator('.login-title')).toHaveText('Connexion');
    const submit = page.getByRole('button', { name: 'Se connecter' });
    await page.fill('#login-username', 'admin');
    await page.fill('#login-password', 'faux');
    await submit.click();
    await expect(page.locator('.login-error')).toHaveText('Identifiants invalides');
    await expect(page.locator('.sidebar')).toHaveCount(0);

    await page.fill('#login-password', 'admin123');
    await submit.click();
    await expect(page.locator('.sidebar')).toBeVisible();
  });

  test('la session survit au rechargement, pas à la déconnexion', async ({ page }) => {
    await loginViaUI(page);
    await expect(page.locator('.user-menu-btn')).toContainText('admin');
    // Le JavaScript de la page n'a pas accès à la session
    expect(await page.evaluate(() => document.cookie + JSON.stringify(localStorage))).not.toMatch(/session|token/);
    await page.reload();
    await expect(page.locator('.sidebar')).toBeVisible();

    await logoutViaUI(page);
    await page.reload();
    await expect(page.locator('#login-username')).toBeVisible();
    await expect(page.locator('.sidebar')).toHaveCount(0);
  });

  test('le texte en cours survit à l\'expiration de la session', async ({ page }) => {
    await page.clock.install();
    await loginViaUI(page);
    await openContent(page, 'Articles', 'Premier article');
    await page.locator('.editor-column .ProseMirror').click();
    await page.keyboard.type('Brouillon. ');
    await fetch(`${BASE_URL}/admin/logout`, { method: 'POST', headers: { Cookie: await sessionCookie(page) }, redirect: 'manual' });

    await page.clock.runFor(61_000); // battement suivant
    await page.fill('#login-username', 'admin');
    await page.fill('#login-password', 'faux');
    await page.getByRole('button', { name: 'Se connecter' }).click();
    await expect(page.locator('.login-error')).toHaveText('Identifiants invalides');
    await page.fill('#login-password', 'admin123');
    await page.getByRole('button', { name: 'Se connecter' }).click();
    await expect(page.locator('.editor-column .ProseMirror')).toContainText('Brouillon.');
    await save(page);
    expect(readBody('content/articles/premier-article.md')).toContain('Brouillon.');
  });
});
