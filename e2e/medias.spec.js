// medias.spec.js — Médiathèque : envoi, recherche, aperçu, retouche, suppression
import { test, expect, resetContent, loginViaUI, openAdminPage, readSiteFile, siteFileExists, writeSiteFile, sitePngSize } from './helpers.js';
import { makePng } from './png.js';

const item = (page, name) => page.locator('.media-item', { has: page.locator(`.media-name[title="${name}"]`) });

test.describe('Médias', () => {
  test.beforeEach(async ({ page }) => {
    resetContent();
    await loginViaUI(page);
  });

  test('envoyer des fichiers, chercher, prévisualiser, supprimer', async ({ page }) => {
    await openAdminPage(page, 'Médias');
    await expect(page.locator('.medias-empty')).toHaveText('Aucun média');
    await page.locator('#medias input[type="file"]').setInputFiles([
      { name: 'Été à la mer.png', mimeType: 'image/png', buffer: makePng(120, 80) },
      { name: 'notes.txt', mimeType: 'text/plain', buffer: Buffer.from('bonjour') },
    ]);
    await expect(page.locator('.media-item:visible')).toHaveCount(2);
    expect(readSiteFile('medias/notes.txt')).toBe('bonjour');
    const image = page.locator('.media-item', { has: page.locator('.media-dims') });
    await expect(image.locator('.media-dims')).toHaveText('120×80');
    const name = await image.locator('.media-name').textContent();
    expect(siteFileExists(`medias/${name}`)).toBe(true);

    await page.getByPlaceholder('Rechercher…').fill('NOTES');
    await expect(page.locator('.media-item:visible')).toHaveCount(1);
    await expect(item(page, 'notes.txt').getByTitle('Prévisualiser')).toHaveCount(0);
    await page.getByPlaceholder('Rechercher…').fill('');

    await image.getByTitle('Prévisualiser').click();
    await expect(page.locator('.media-lightbox img')).toBeVisible();
    await page.locator('.media-lightbox').click();
    await expect(page.locator('.media-lightbox')).toBeHidden();

    page.once('dialog', (d) => d.dismiss());
    await item(page, 'notes.txt').locator('.btn-danger').click();
    await expect(page.locator('.media-item:visible')).toHaveCount(2);
    page.once('dialog', (d) => d.accept());
    await page.getByPlaceholder('Rechercher…').fill('notes');
    await item(page, 'notes.txt').locator('.btn-danger').click();
    await expect(page.locator('.medias-empty')).toBeVisible(); // la recherche est gardée
    await page.getByPlaceholder('Rechercher…').fill('');
    await expect(page.locator('.media-item:visible')).toHaveCount(1);
    expect(siteFileExists('medias/notes.txt')).toBe(false);
  });

  test('copier le chemin d\'un média', async ({ page, context }) => {
    await context.grantPermissions(['clipboard-read', 'clipboard-write']);
    writeSiteFile('medias/photo.png', makePng(120, 80));
    await openAdminPage(page, 'Médias');
    await item(page, 'photo.png').getByTitle('Chemin copié').click();
    await expect(page.locator('.medias-status')).toHaveText('Chemin copié');
    expect(await page.evaluate(() => navigator.clipboard.readText())).toBe('/medias/photo.png');
  });

  test('redimensionner et tourner une copie sans toucher à l\'original', async ({ page }) => {
    writeSiteFile('medias/photo.png', makePng(120, 80));
    await openAdminPage(page, 'Médias');
    await item(page, 'photo.png').getByTitle('Modifier l\'image').click();
    const dialog = page.locator('.image-editor-dialog');
    await dialog.getByLabel('Largeur').fill('60');
    await expect(dialog.getByLabel('Hauteur')).toHaveValue('40'); // proportions conservées
    await dialog.getByTitle('Rotation 90°').click();
    await dialog.getByRole('button', { name: 'Copie' }).click();
    await expect(dialog).toBeHidden();
    await expect(item(page, 'photo-edit.png')).toBeVisible();
    const { width, height } = sitePngSize('medias/photo-edit.png');
    expect([width, height].sort()).toEqual([40, 60]);
    expect(sitePngSize('medias/photo.png')).toEqual({ width: 120, height: 80 });
  });

  test('recadrer et remplacer l\'original', async ({ page }) => {
    writeSiteFile('medias/photo.png', makePng(400, 200));
    await openAdminPage(page, 'Médias');
    await item(page, 'photo.png').getByTitle('Modifier l\'image').click();
    const dialog = page.locator('.image-editor-dialog');
    await dialog.getByTitle('Recadrer').click();
    const box = await dialog.locator('.crop-image').boundingBox();
    const handle = await dialog.locator('.crop-handle.se').boundingBox();
    await page.mouse.move(handle.x + 6, handle.y + 6);
    await page.mouse.down();
    await page.mouse.move(handle.x + 6 - box.width / 2, handle.y + 6 - box.height / 2, { steps: 5 });
    await page.mouse.up();

    page.once('dialog', (d) => d.accept());
    await dialog.getByRole('button', { name: 'Remplacer' }).click();
    await expect(dialog).toBeHidden();
    const { width, height } = sitePngSize('medias/photo.png');
    expect(Math.abs(width - 200)).toBeLessThanOrEqual(3);
    expect(Math.abs(height - 100)).toBeLessThanOrEqual(3);

    // La liste, l'aperçu et une nouvelle retouche montrent la nouvelle image.
    const shownWidth = (locator) => expect.poll(() => locator.evaluate((img) => img.complete && img.naturalWidth)).toBe(width);
    await shownWidth(item(page, 'photo.png').locator('img'));
    await item(page, 'photo.png').getByTitle('Prévisualiser').click();
    await shownWidth(page.locator('.media-lightbox img'));
    await page.locator('.media-lightbox').click();
    await item(page, 'photo.png').getByTitle('Modifier l\'image').click();
    await shownWidth(dialog.locator('.preview-image'));
  });

  test('un média déjà supprimé ailleurs est signalé', async ({ page }) => {
    writeSiteFile('medias/photo.png', makePng(120, 80));
    await openAdminPage(page, 'Médias');
    await expect(item(page, 'photo.png')).toBeVisible();
    resetContent();
    page.once('dialog', (d) => d.accept());
    await item(page, 'photo.png').locator('.btn-danger').click();
    await expect(page.locator('.medias-page > .form-error')).toHaveText('fichier introuvable');
  });

  test('Échap ferme l\'éditeur d\'image sans rien enregistrer', async ({ page }) => {
    writeSiteFile('medias/photo.png', makePng(120, 80));
    await openAdminPage(page, 'Médias');
    await item(page, 'photo.png').getByTitle('Modifier l\'image').click();
    await page.locator('.image-editor-dialog').getByTitle('Retourner horizontalement').click();
    await page.keyboard.press('Escape');
    await expect(page.locator('.image-editor-dialog')).toBeHidden();
    expect(siteFileExists('medias/photo-edit.png')).toBe(false);
  });
});
