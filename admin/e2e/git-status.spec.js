// git-status.spec.js — Tests E2E de l'affichage du statut git dans la sidebar
import { test, expect } from './helpers.js';
import { resetContent } from './helpers.js';

async function login(page) {
  await page.goto('/');
  await page.waitForSelector('#login-username', { timeout: 5000 });
  await page.fill('#login-username', 'admin');
  await page.fill('#login-password', 'admin123');
  await page.click('button[type="submit"]');
  // Attendre la sidebar elle-même (pas les sections, qui sont collapsed par défaut).
  await page.waitForSelector('.sidebar', { timeout: 5000 });
}

async function mockGitStatus(page, overrides = {}) {
  const status = {
    enabled: true,
    hasRemote: true,
    hasUpstream: true,
    lastCommitAt: '2026-12-26T05:00:00Z',
    lastPushAt: '2026-12-26T05:00:00Z',
    lastPushError: '',
    lastPushErrorAt: null,
    lastFetchError: '',
    lastFetchErrorAt: null,
    ahead: 0,
    ...overrides,
  };
  await page.route('**/api/git/status', async route => {
    await route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify(status),
    });
  });
  await page.reload();
  await page.waitForSelector('.sidebar', { timeout: 5000 });
}

test.describe('Sidebar — Git status', () => {
  test.beforeEach(async ({ page }) => {
    resetContent();
    await login(page);
  });

  test('affiche "Sauvegardé le …" sur un site versionné', async ({ page }) => {
    const sync = page.locator('.sidebar-sync');
    await expect(sync).toBeVisible();
    await expect(sync.locator('.sidebar-sync-save')).toContainText(/^Sauvegardé le \d{2}\/\d{2}\/\d{2} à \d{2}:\d{2}$/);
  });

  test('n\'affiche pas le bloc synchro distante sans remote configuré', async ({ page }) => {
    // Le site E2E est versionné mais sans remote : hasRemote = false côté API.
    // Le bloc .sidebar-sync-remote ne doit pas apparaître.
    await expect(page.locator('.sidebar-sync')).toBeVisible();
    await expect(page.locator('.sidebar-sync-remote')).toHaveCount(0);
  });

  test('conserve l\'erreur de pull visible même avec des commits en avance', async ({ page }) => {
    await mockGitStatus(page, {
      ahead: 2,
      lastFetchError: 'Modifications locales à committer ou stasher',
      lastFetchErrorAt: '2026-12-26T05:05:00Z',
    });

    const pullError = page.locator('.sidebar-sync-fetch-error');
    await expect(pullError).toBeVisible();
    await expect(pullError).toContainText('Dernière synchronisation au login impossible');
    await expect(pullError).toContainText('Modifications locales à committer ou stasher');
    await expect(pullError).toContainText('Reconnectez-vous pour réessayer');
    await expect(pullError.locator('span')).toHaveAttribute('title', /Erreur depuis le .* : Modifications locales à committer ou stasher/);
    await expect(page.locator('.sidebar-sync')).not.toContainText('en cours de synchro');
  });

  test('affiche simultanément les erreurs sanitisées de push et de pull', async ({ page }) => {
    await mockGitStatus(page, {
      ahead: 1,
      lastPushError: 'Erreur réseau — remote injoignable',
      lastPushErrorAt: '2026-12-26T05:04:00Z',
      lastFetchError: 'Conflit local — intervention manuelle requise',
      lastFetchErrorAt: '2026-12-26T05:05:00Z',
    });

    const pushError = page.locator('.sidebar-sync-push-error');
    const pullError = page.locator('.sidebar-sync-fetch-error');
    await expect(pushError).toBeVisible();
    await expect(pushError).toContainText('Dernière synchronisation distante en erreur');
    await expect(pushError).toContainText('Erreur réseau — remote injoignable');
    await expect(pullError).toBeVisible();
    await expect(pullError).toContainText('Conflit local — intervention manuelle requise');
    await expect(pullError).toContainText('Reconnectez-vous pour réessayer');
    await expect(pushError.locator('span')).toHaveAttribute('title', /Erreur réseau — remote injoignable/);
    await expect(pullError.locator('span')).toHaveAttribute('title', /Conflit local — intervention manuelle requise/);
  });
});
