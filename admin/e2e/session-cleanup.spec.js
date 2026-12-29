// session-cleanup.spec.js — Arrêt des pollings au logout
import { test, expect } from './helpers.js';
import { resetContent, loginViaUI, openEditor } from './helpers.js';

const TRACKED = /\/(api\/ping|admin\/snapshot-status|admin\/edit\/state)(\?|$)/;

test.describe('Arrêt des pollings au logout', () => {
  test.beforeEach(() => {
    resetContent();
  });

  // une période de 10 s, puis 12 s d'attente → on augmente le timeout par défaut (15 s → 45 s).
  test('aucune requête périodique après logout', async ({ page }) => {
    test.setTimeout(45_000);
    const requests = [];
    page.on('request', (req) => {
      if (TRACKED.test(req.url())) {
        requests.push({ url: req.url(), at: Date.now() });
      }
    });

    await loginViaUI(page);
    await openEditor(page);

    // L'état de publication est demandé toutes les 10 s : attendre une demande
    // pour confirmer qu'elles ont bien lieu avant la déconnexion.
    await expect.poll(
      () => requests.filter((r) => r.url.includes('/admin/edit/state')).length,
      { timeout: 13_000 },
    ).toBeGreaterThanOrEqual(1);

    // Logout via l'UI : menu utilisateur → Déconnexion.
    await page.locator('.user-menu-btn').click();
    await page.locator('.user-dropdown button', { hasText: 'Déconnexion' }).click();

    await page.waitForSelector('#login-username', { timeout: 5_000 });

    const logoutAt = Date.now();

    // Fenêtre d'observation > 10 s : si les demandes continuaient,
    // on en observerait au moins une.
    await page.waitForTimeout(12_000);

    const afterLogout = requests.filter((r) => r.at > logoutAt);
    expect(
      afterLogout,
      `requêtes inattendues après logout : ${JSON.stringify(afterLogout)}`
    ).toEqual([]);
  });
});
