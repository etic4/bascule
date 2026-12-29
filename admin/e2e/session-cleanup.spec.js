// session-cleanup.spec.js — Arrêt des pollings au logout
import { test, expect } from './helpers.js';
import { resetContent, loginViaUI, waitForSidebar } from './helpers.js';

const TRACKED = /\/api\/(ping|snapshots\/status|publish-status)(\?|$)/;

test.describe('Arrêt des pollings au logout', () => {
  test.beforeEach(() => {
    resetContent();
  });

  // 2 × 12 s d'attente → on augmente le timeout par défaut (15 s → 45 s).
  test('aucune requête ping/snapshots/publish-status après logout', async ({ page }) => {
    test.setTimeout(45_000);
    const requests = [];
    page.on('request', (req) => {
      if (TRACKED.test(req.url())) {
        requests.push({ url: req.url(), at: Date.now() });
      }
    });

    await loginViaUI(page);
    await waitForSidebar(page);

    // publishStatus tick toutes les 10 s. On laisse le polling tourner 12 s
    // pour confirmer qu'il est bien périodique (au moins 2 requêtes : appel
    // initial + un tick) AVANT de tester le cleanup au logout.
    await page.waitForTimeout(12_000);
    const publishBefore = requests.filter((r) => r.url.includes('/api/publish-status'));
    expect(
      publishBefore.length,
      `polling publishStatus inactif avant logout (observed: ${publishBefore.length})`
    ).toBeGreaterThanOrEqual(2);

    // Logout via l'UI : menu utilisateur → Déconnexion.
    await page.locator('.user-menu-btn').click();
    await page.locator('.user-dropdown button', { hasText: 'Déconnexion' }).click();

    // LoginScreen réapparaît = auth state a basculé → $effect cleanup a tourné.
    await page.waitForSelector('#login-username', { timeout: 5_000 });

    const logoutAt = Date.now();

    // Fenêtre d'observation > 10 s : si les pollings étaient encore actifs,
    // au moins un tick publishStatus serait observé.
    await page.waitForTimeout(12_000);

    const afterLogout = requests.filter((r) => r.at > logoutAt);
    expect(
      afterLogout,
      `requêtes inattendues après logout : ${JSON.stringify(afterLogout)}`
    ).toEqual([]);
  });
});
