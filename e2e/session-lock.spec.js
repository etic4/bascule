// session-lock.spec.js — Verrou global « une seule session active »
import { test, expect } from './helpers.js';
import { resetContent, loginViaUI } from './helpers.js';

test.describe('Verrou de session unique', () => {
  test.beforeEach(() => {
    resetContent();
  });

  test('un second login (autre contexte) est refusé avec 423 et message explicite', async ({ page, browser }) => {
    // Contexte A : login normal → sidebar visible, session active côté serveur.
    await loginViaUI(page);

    // Contexte B : navigateur isolé (cookies + localStorage vides).
    const ctxB = await browser.newContext();
    const pageB = await ctxB.newPage();
    try {
      await pageB.goto('/');
      await pageB.waitForSelector('#login-username');
      await pageB.fill('#login-username', 'admin');
      await pageB.fill('#login-password', 'admin123');

      // Le submit doit produire un 423 — on le surveille avant de cliquer.
      const responsePromise = pageB.waitForResponse(
        (r) => r.url().endsWith('/admin/login') && r.request().method() === 'POST'
      );
      await pageB.click('button[type="submit"]');
      const response = await responsePromise;
      expect(response.status()).toBe(423);

      // Le LoginScreen affiche le message verrou (clé i18n `login_locked`).
      const error = pageB.locator('.login-error');
      await expect(error).toBeVisible();
      await expect(error).toContainText('session est déjà ouverte');
      await expect(error).toContainText('admin');

      // La sidebar ne doit PAS apparaître dans le contexte B.
      await expect(pageB.locator('.sidebar')).toHaveCount(0);
    } finally {
      await ctxB.close();
    }
  });
});
