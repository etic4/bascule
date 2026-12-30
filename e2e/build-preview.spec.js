// build-preview.spec.js — Tests E2E du build Bascule et de la prévisualisation
import { test, expect } from './helpers.js';
import { TEST_DIR } from './env.js';
import { resetContent, loginViaUI, clickSection, clickPage, waitForEditor, publishSite } from './helpers.js';
import fs from 'fs';

const TEMPLATES = `${TEST_DIR}/templates`;

test.describe('Build & Preview', () => {
  test.beforeEach(async ({ page }) => {
    resetContent();
    await loginViaUI(page);
  });

  test('POST /api/build génère le dossier public/', async () => {
    // Le build à la sauvegarde n'est pas automatique — c'est un appel
    // explicite à /api/build qui produit public/. On teste cette chaîne
    // via l'API pour éviter de dépendre d'un comportement UI qui n'existe pas.
    await publishSite();
    expect(fs.existsSync(`${TEST_DIR}/public`)).toBe(true);
    expect(fs.existsSync(`${TEST_DIR}/public/index.html`)).toBe(true);
  });

  test('publier montre les erreurs du site sans être bloqué', async ({ page }) => {
    const dialog = page.locator('#problems-dialog');
    await page.goto('/admin/edit?path=articles/premier-article.md');
    await waitForEditor(page);
    await page.locator('#publish').click();
    await expect(page.locator('.status-text')).toHaveText('Site publié');
    await expect(dialog).toBeHidden();

    fs.writeFileSync(`${TEST_DIR}/content/articles/deuxieme-article.md`, '+++\ntitle = "Deux"\n+++\n\n[lien](@/articles/premier-articl)\n');
    await page.locator('#publish').click();
    await expect(dialog).toBeVisible();
    await expect(dialog).toContainText('écrire @/articles/premier-article');
    expect(fs.existsSync(`${TEST_DIR}/public/articles/deuxieme-article/index.html`)).toBe(true);
    await dialog.getByRole('link', { name: 'content/articles/deuxieme-article.md' }).click();
    await expect(page.locator('#page-title')).toHaveValue('Deux');
  });

  test("l'aperçu suit la page, son template et les modifications non enregistrées", async ({ page }) => {
    fs.writeFileSync(`${TEMPLATES}/articles-page.html`,
      '<!DOCTYPE html><html><head><title>x</title></head><body><p id="modele">ARTICLE {{ page.title }}</p>{{ page.content|safe }}<div style="height:3000px"></div></body></html>');
    await clickSection(page, 'Articles');
    await clickPage(page, 'Premier article');
    await waitForEditor(page);
    await page.locator('.status-bar button').filter({ hasText: 'Aperçu de page' }).click();

    const frame = page.frameLocator('.preview-panel iframe');
    await expect(frame.locator('#modele')).toHaveText('ARTICLE Premier article');

    // Une frappe met l'aperçu à jour sans revenir en haut de la page.
    await frame.locator('body').evaluate(() => window.scrollTo(0, 500));
    await page.locator('.ProseMirror').click();
    await page.keyboard.type('Ajout ');
    await expect(frame.locator('body')).toContainText('Ajout');
    await expect.poll(() => frame.locator('body').evaluate(() => window.scrollY)).toBe(500);

    // Une section utilise le template des sections.
    await page.locator('.ProseMirror').press('Control+s');
    await expect(page.locator('.status-text')).toContainText('Sauvegardé');
    await clickSection(page, 'À propos');
    await expect(frame.locator('h1')).toHaveText('À propos');
    await expect(frame.locator('#modele')).toHaveCount(0);
  });

  test("l'aperçu signale une erreur de template", async ({ page }) => {
    fs.writeFileSync(`${TEMPLATES}/page.html`, '{% if %}');
    await clickSection(page, 'Articles');
    await clickPage(page, 'Premier article');
    await waitForEditor(page);
    await page.locator('.status-bar button').filter({ hasText: 'Aperçu de page' }).click();
    await expect(page.locator('.preview-error')).toContainText('Aperçu impossible');
    await expect(page.locator('.preview-panel iframe')).toHaveCount(0);
  });
});
