// conflict-reload.spec.js — Rechargement d'une page modifiée entre-temps
import { test, expect } from './helpers.js';
import { resetContent, loginViaUI, clickSection, clickPage, readBody, writePage } from './helpers.js';

const PAGE = 'articles/premier-article.md';

test('« Recharger » affiche la version de l\'autre utilisateur, sans l\'écraser ensuite', async ({ page }) => {
  resetContent();
  await loginViaUI(page);
  await clickSection(page, 'Articles');
  await clickPage(page, 'Premier article');
  const editor = page.locator('.editor-column .ProseMirror');
  await expect(editor).toContainText('Contenu du premier article');

  await writePage(PAGE, { title: 'Premier article', weight: 1 }, 'Version de Bob');
  await editor.click();
  await page.keyboard.type('perdu ');
  await page.keyboard.press('Control+s');
  await page.locator('.btn-reload').click();
  await expect(editor).toHaveText('Version de Bob');

  await editor.click();
  await page.keyboard.press('End');
  await page.keyboard.type(' complétée');
  await page.keyboard.press('Control+s');
  await expect(page.locator('.status-text')).toHaveText('Sauvegardé');
  expect(readBody(`content/${PAGE}`)).toBe('Version de Bob complétée');
});
