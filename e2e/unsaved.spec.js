// unsaved.spec.js — Rien ne doit se perdre en quittant une page modifiée
import { test, expect, resetContent, loginViaUI, openContent, clickPage, readBody, expectBody, siteFileExists, readSiteFile, writeSiteFile } from './helpers.js';

const FILE = 'content/articles/premier-article.md';
const titleField = (page) => page.locator('.frontmatter-form input[type="text"]');

test.describe('Modifications non enregistrées', () => {
  test.beforeEach(async ({ page }) => {
    resetContent();
    await loginViaUI(page);
    await openContent(page, 'Articles', 'Premier article');
    await page.locator('.editor-column .ProseMirror').click();
    await page.keyboard.press('Control+Home');
    await page.keyboard.type('Neuf. ');
  });

  test('rester sur la page garde le texte', async ({ page }) => {
    await clickPage(page, 'Deuxième article');
    await expect(page.locator('.confirm-dialog:visible')).toContainText('Vous avez des modifications non enregistrées.');
    await page.getByRole('button', { name: 'Rester sur cette page' }).click();
    await expect(page.locator('.confirm-dialog:visible')).toHaveCount(0);
    await expect(titleField(page)).toHaveValue('Premier article');
    await expect(page.locator('.editor-column .ProseMirror')).toContainText('Neuf.');
  });

  test('abandonner ouvre l\'autre page sans enregistrer', async ({ page }) => {
    await clickPage(page, 'Deuxième article');
    await page.getByRole('button', { name: 'Abandonner les modifications' }).click();
    await expect(titleField(page)).toHaveValue('Deuxième article');
    expect(readBody(FILE)).toBe('Contenu du premier article.');
  });

  test('enregistrer et continuer', async ({ page }) => {
    await clickPage(page, 'Deuxième article');
    await page.getByRole('button', { name: 'Enregistrer et continuer' }).click();
    await expect(titleField(page)).toHaveValue('Deuxième article');
    await expectBody(FILE, 'Neuf. Contenu du premier article.');
  });

  test('ce qui est tapé pendant un enregistrement est aussi enregistré', async ({ page }) => {
    let first = true;
    await page.route('**/api/content/write', async (route) => {
      if (first) {
        first = false;
        await new Promise((resolve) => setTimeout(resolve, 1500));
      }
      await route.continue();
    });
    await page.keyboard.press('Control+s');
    await page.keyboard.type('Puis. ');
    await clickPage(page, 'Deuxième article');
    await page.getByRole('button', { name: 'Enregistrer et continuer' }).click();
    await expect(titleField(page)).toHaveValue('Deuxième article');
    await expectBody(FILE, 'Neuf. Puis. Contenu du premier article.');
  });

  test('un conflit empêche de quitter ou de publier, sans perdre le texte', async ({ page }) => {
    writeSiteFile(FILE, '+++\ntitle = "Premier article"\n+++\n\nVersion de Bob\n');
    await clickPage(page, 'Deuxième article');
    await page.getByRole('button', { name: 'Enregistrer et continuer' }).click();
    await expect(page.locator('.btn-reload')).toBeVisible();
    await page.getByTestId('publish-btn').click();
    await page.getByRole('button', { name: 'Enregistrer et publier' }).click();
    await expect(page.locator('.confirm-dialog:visible')).toHaveCount(0);
    await expect(page.locator('.btn-reload')).toBeVisible();
    await expect(titleField(page)).toHaveValue('Premier article');
    await expect(page.locator('.editor-column .ProseMirror')).toContainText('Neuf.');
    expect(readBody(FILE)).toBe('Version de Bob');
    expect(siteFileExists('public')).toBe(false);
  });

  test('publier propose d\'enregistrer d\'abord', async ({ page }) => {
    await page.getByTestId('publish-btn').click();
    await page.getByRole('button', { name: 'Annuler', exact: true }).click();
    expect(siteFileExists('public')).toBe(false);
    await page.getByTestId('publish-btn').click();
    await page.getByRole('button', { name: 'Enregistrer et publier' }).click();
    await expect(page.locator('.status-text')).toHaveText('Site publié');
    await expectBody(FILE, 'Neuf. Contenu du premier article.');
    expect(readSiteFile('public/articles/premier-article/index.html')).toContain('Neuf.');
  });
});
