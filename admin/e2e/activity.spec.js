// activity.spec.js — Journal d'activité
import { test, expect } from './helpers.js';
import { resetContent, loginViaUI, apiPost } from './helpers.js';

test('le journal montre les modifications et ouvre la page concernée', async ({ page }) => {
  resetContent();
  await loginViaUI(page);
  await apiPost('/content/page', { section: 'articles', slug: 'journal', title: 'Page du journal', weight: 9 });
  await page.reload();

  const entry = page.locator('.activity-entry').first();
  await expect(entry.locator('.activity-message')).toHaveText('Création page articles/journal');
  await expect(entry.locator('.activity-meta')).toHaveText('par admin · < 1 min');
  await entry.locator('.activity-file-link').click();
  await expect(page.locator('.ProseMirror')).toBeVisible();
});
