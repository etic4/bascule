// snapshots.spec.js — Historique : consultation, restauration, snapshot sur demande
import { test, expect } from './helpers.js';
import { resetContent, loginViaUI, clickSection, clickPage, apiGet, apiPost, apiDelete } from './helpers.js';

const PAGE = 'articles/premier-article.md';

async function saveVersion(title, body) {
  await apiPost('/content/write', { path: PAGE, front_matter: { title, weight: 1 }, body });
  return apiPost('/snapshots', {});
}

async function openPage(page) {
  await clickSection(page, 'Articles');
  await clickPage(page, 'Nouveau titre');
  await expect(page.locator('.editor-column .ProseMirror')).toContainText('Texte récent');
}

test.describe('Historique', () => {
  test.beforeEach(async ({ page }) => {
    resetContent();
    await loginViaUI(page);
  });

  test('montre une ancienne version sans rien modifier, puis la restaure', async ({ page }) => {
    await saveVersion('Ancien titre', 'Texte ancien');
    await saveVersion('Nouveau titre', 'Texte récent');
    await page.reload();
    await page.locator('.sidebar-nav-item').nth(1).click();
    await openPage(page);

    await page.getByTestId('history-btn').click();
    const dialog = page.locator('.history-dialog');
    await expect(dialog.locator('.ProseMirror')).toHaveText('Texte récent');
    await dialog.locator('.history-version').nth(1).click();
    await expect(dialog.locator('.ProseMirror')).toHaveText('Texte ancien');
    await expect(dialog.locator('.history-fields')).toContainText('Ancien titre');
    await expect(dialog.locator('.ProseMirror')).toHaveAttribute('contenteditable', 'false');
    expect((await apiGet(`/content/read?path=${PAGE}`)).body).toContain('Texte récent');

    // Annuler ne restaure pas.
    await dialog.getByRole('button', { name: 'Restaurer cette version' }).click();
    await page.locator('.confirm-dialog').getByRole('button', { name: 'Annuler' }).click();
    expect((await apiGet(`/content/read?path=${PAGE}`)).body).toContain('Texte récent');

    await dialog.getByRole('button', { name: 'Restaurer cette version' }).click();
    await page.locator('.confirm-dialog').getByRole('button', { name: 'Restaurer' }).click();
    await expect(dialog).toHaveCount(0);
    await expect(page.locator('.editor-column .ProseMirror')).toContainText('Texte ancien');
    await expect(page.locator('.status-text')).toContainText('Page restaurée');
    await expect(page.locator('.sidebar-page', { hasText: 'Ancien titre' })).toBeVisible();
    expect((await apiGet(`/content/read?path=${PAGE}`)).body).toContain('Texte ancien');
  });

  test('prévient que les modifications non enregistrées seront perdues', async ({ page }) => {
    await saveVersion('Nouveau titre', 'Texte récent');
    await page.reload();
    await page.locator('.sidebar-nav-item').nth(1).click();
    await openPage(page);
    await page.locator('.editor-column .ProseMirror').click();
    await page.keyboard.type('brouillon ');

    await page.getByTestId('history-btn').click();
    await page.getByRole('button', { name: 'Restaurer cette version' }).click();
    await expect(page.locator('.confirm-message')).toContainText('modifications non enregistrées seront perdues');
    // Échap ferme la confirmation, puis l'historique ; le texte en cours reste là.
    await page.keyboard.press('Escape');
    await expect(page.locator('.confirm-dialog')).toHaveCount(0);
    await page.keyboard.press('Escape');
    await expect(page.locator('.history-dialog')).toHaveCount(0);
    await expect(page.locator('.editor-column .ProseMirror')).toContainText('brouillon');
  });

  test('restaure une page supprimée depuis la page Historique', async ({ page }) => {
    await saveVersion('Nouveau titre', 'Texte récent');
    await apiDelete(`/content/${PAGE}`);
    await apiPost('/snapshots', {});
    await page.locator('.sidebar-sub-item', { hasText: 'Historique' }).click();
    const entry = page.locator('.snapshot-entry').first();
    await entry.locator('.snapshot-toggle').click();
    await expect(entry.locator('.change-status')).toHaveText('supprimé');
    await entry.locator('.change-path').click();
    await expect(page.locator('.history-dialog .ProseMirror')).toHaveText('Texte récent');
    await page.getByRole('button', { name: 'Restaurer cette version' }).click();
    await page.locator('.confirm-dialog').getByRole('button', { name: 'Restaurer' }).click();
    await expect(page.locator('.snapshot-message')).toContainText('restauré');
    expect((await apiGet(`/content/read?path=${PAGE}`)).body).toContain('Texte récent');
  });

  test('prend un snapshot nommé et y remet tout le site', async ({ page }) => {
    await page.locator('.sidebar-sub-item', { hasText: 'Historique' }).click();
    await page.locator('.snapshot-form input').fill('avant refonte');
    await page.locator('.snapshot-form button').click();
    await expect(page.locator('.snapshot-message')).toHaveText('Snapshot enregistré');
    const entry = page.locator('.snapshot-entry').first();
    await expect(entry.locator('.snapshot-label')).toHaveText('avant refonte');

    await apiPost('/content/page', { section: 'articles', slug: 'en-trop', title: 'En trop', weight: 9 });
    await entry.locator('.snapshot-restore').click();
    await page.locator('.confirm-dialog').getByRole('button', { name: 'Restaurer' }).click();
    await expect(page.locator('.snapshot-message')).toContainText('Site remis dans');
    await expect(page.locator('.snapshot-entry').first().locator('.snapshot-label')).toHaveText('Restauration');
    const articles = (await apiGet('/content')).find((n) => n.name === 'articles');
    expect(articles.children.map((c) => c.path)).not.toContain('articles/en-trop.md');
  });

  test('la barre latérale prend un snapshot et signale les échecs', async ({ page }) => {
    const box = page.locator('.sidebar-snapshot');
    await saveVersion('Nouveau titre', 'Texte récent');
    await page.reload();
    await expect(box.locator('.sidebar-snapshot-last')).toHaveText(/^Dernier snapshot : (à l'instant|il y a \d+ s)$/);
    await box.getByRole('button').click();
    await expect(box).toContainText('Rien de nouveau depuis le dernier snapshot');

    await page.route('**/api/snapshots/status', (route) => route.fulfill({
      json: { last: null, error: 'disque plein', error_at: '2026-12-29T12:00:00Z' },
    }));
    await page.reload();
    await expect(box.locator('.sidebar-snapshot-error')).toContainText('disque plein');

    await page.unroute('**/api/snapshots/status');
    await page.route('**/api/snapshots/status', (route) => route.fulfill({ status: 503, json: { error: 'x' } }));
    await page.reload();
    await expect(box).toContainText('Historique indisponible');
    await expect(box.getByRole('button')).toHaveCount(0);
  });
});
