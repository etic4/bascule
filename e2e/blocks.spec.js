// blocks.spec.js — Mise en forme, encadrés et images dans l'éditeur
import { test, expect, resetContent, loginViaUI, openContent, writeSiteFile, siteFileExists, expectBody, readBody, save, selectText, toolbarButton } from './helpers.js';
import { makePng } from './png.js';

const FILE = 'content/articles/premier-article.md';
const editor = (page) => page.locator('.editor-column .ProseMirror');

test.describe('Blocs', () => {
  test.beforeEach(async ({ page }) => {
    resetContent();
    writeSiteFile('medias/photo.png', makePng(400, 200));
    await loginViaUI(page);
    await openContent(page, 'Articles', 'Premier article');
  });

  test('aligner un paragraphe, puis annuler l\'alignement', async ({ page }) => {
    await selectText(page, 'premier');
    await toolbarButton(page, 'Centrer').click();
    await expect(toolbarButton(page, 'Centrer')).toHaveClass(/active/);
    await save(page);
    await expectBody(FILE, '<p style="text-align: center">Contenu du premier article.</p>');
    await toolbarButton(page, 'Centrer').click();
    await save(page);
    await expectBody(FILE, 'Contenu du premier article.');
  });

  test('souligner, passer en code et numéroter', async ({ page }) => {
    await selectText(page, 'premier');
    await toolbarButton(page, 'Souligné').click();
    await selectText(page, 'article');
    await toolbarButton(page, 'Code').click();
    await toolbarButton(page, 'Liste numérotée').click();
    await save(page);
    await expectBody(FILE, '1. Contenu du ++premier++ `article`.');
  });

  test('surligner puis retirer le surlignage', async ({ page }) => {
    await selectText(page, 'premier');
    await toolbarButton(page, 'Surligner').click();
    await page.locator('.color-preset[title="#bfdbfe"]:visible').click();
    await expect(editor(page).locator('mark')).toHaveCSS('background-color', 'rgb(191, 219, 254)');
    await save(page);
    expect(readBody(FILE)).toContain('#bfdbfe');
    await selectText(page, 'premier');
    await toolbarButton(page, 'Surligner').click();
    await page.locator('.color-remove:visible').click();
    await save(page);
    await expectBody(FILE, 'Contenu du premier article.');
  });

  test('créer un encadré, changer ses couleurs, le retirer', async ({ page }) => {
    await selectText(page, 'premier');
    await toolbarButton(page, 'Encadré').click();
    const callout = editor(page).locator('.callout');
    await expect(callout).toHaveText('Contenu du premier article.');
    const dialog = page.locator('.callout-editor-dialog');
    const openDialog = async () => {
      await callout.hover();
      await page.locator('.pm-callout-edit-btn').click();
      await expect(dialog).toBeVisible();
    };
    await openDialog();
    await dialog.locator('.color-preset[title="#dcfce7"]').click();
    await dialog.locator('.color-preset[title="#991b1b"]').click();
    await dialog.locator('.color-preset[title="#22c55e"]').click();
    await dialog.getByRole('button', { name: 'Enregistrer' }).click();
    await expect(callout).toHaveCSS('background-color', 'rgb(220, 252, 231)');
    await expect(callout).toHaveCSS('color', 'rgb(153, 27, 27)');
    await save(page);
    for (const color of ['#dcfce7', '#991b1b', '#22c55e']) expect(readBody(FILE)).toContain(color);

    await openDialog();
    await dialog.getByLabel('Dégradé').check();
    await dialog.getByRole('button', { name: 'Choisir une image' }).click();
    const picker = page.locator('.media-picker-dialog');
    await picker.locator('.media-picker-item').click();
    await picker.getByRole('button', { name: 'Insérer' }).click();
    await dialog.getByRole('button', { name: 'Enregistrer' }).click();
    await expect(callout).toHaveCSS('background-image', /linear-gradient.*photo\.png/);
    await save(page);
    expect(readBody(FILE)).toContain('/medias/photo.png');

    await openDialog();
    await dialog.getByRole('button', { name: 'Encadré' }).click();
    await expect(callout).toHaveCount(0);
    await save(page);
    await expectBody(FILE, 'Contenu du premier article.');
  });

  test('insérer une image, régler son affichage, puis la recadrer', async ({ page }) => {
    await editor(page).click();
    await page.keyboard.press('Control+End');
    await toolbarButton(page, 'Image').click();
    const picker = page.locator('.media-picker-dialog');
    await expect(picker.getByRole('button', { name: 'Insérer' })).toBeDisabled();
    await picker.locator('.media-picker-item').click();
    await picker.getByPlaceholder('Texte alternatif').fill('Un dégradé');
    await picker.getByRole('button', { name: 'Insérer' }).click();
    const image = editor(page).locator('img.pm-image');
    await expect(image).toHaveAttribute('alt', 'Un dégradé');
    await save(page);
    await expectBody(FILE, 'Contenu du premier article.![Un dégradé](/medias/photo.png)');

    // Le crayon et la poignée n'apparaissent que sur l'image sélectionnée.
    const dialog = page.locator('.image-editor-dialog');
    await image.click();
    await page.locator('.pm-image-edit-btn').click();
    await dialog.getByLabel('Largeur d\'affichage').fill('150px');
    await dialog.getByTitle('Retourner horizontalement').click();
    await dialog.getByRole('button', { name: 'Appliquer' }).click();
    await expect(image).toHaveCSS('width', '150px');
    await save(page);
    expect(readBody(FILE)).toContain('150px');
    expect(readBody(FILE)).toContain('scaleX(-1)');

    await image.click();
    await page.locator('.pm-image-edit-btn').click();
    await dialog.getByRole('button', { name: 'Modifier l\'image' }).click();
    await dialog.getByRole('spinbutton', { name: 'Largeur' }).fill('100');
    await dialog.getByRole('button', { name: 'Copie' }).click();
    await expect(image).toHaveAttribute('src', '/medias/photo-edit.png');
    expect(siteFileExists('medias/photo-edit.png')).toBe(true);
  });

  test('étirer une image par sa poignée', async ({ page }) => {
    await editor(page).click();
    await toolbarButton(page, 'Image').click();
    const picker = page.locator('.media-picker-dialog');
    await picker.locator('input[type="file"]').setInputFiles({ name: 'autre.png', mimeType: 'image/png', buffer: makePng(300, 100) });
    // Le fichier envoyé est présélectionné.
    await expect(picker.locator('.media-picker-item.selected')).toContainText('autre.png');
    await picker.getByRole('button', { name: 'Insérer' }).click();
    const image = editor(page).locator('img.pm-image');
    await image.click();
    await expect(page.locator('.pm-image-resize-handle')).toBeVisible();
    const box = await page.locator('.pm-image-resize-handle').boundingBox();
    const x = box.x + box.width / 2, y = box.y + box.height / 2;
    await page.mouse.move(x, y);
    await page.mouse.down();
    await page.mouse.move(x - 100, y, { steps: 5 });
    await page.mouse.up();
    await expect.poll(() => image.evaluate((el) => el.offsetWidth)).toBeLessThan(220);
    await save(page);
    expect(readBody(FILE)).toMatch(/\d+px/);
  });

  test('une image collée est envoyée dans les médias', async ({ page }) => {
    await editor(page).click();
    const data = makePng(50, 50).toString('base64');
    const paste = () => editor(page).evaluate((el, base64) => {
      const bytes = Uint8Array.from(atob(base64), (c) => c.charCodeAt(0));
      const clipboardData = new DataTransfer();
      clipboardData.items.add(new File([bytes], 'collage.png', { type: 'image/png' }));
      el.dispatchEvent(new ClipboardEvent('paste', { clipboardData, bubbles: true, cancelable: true }));
    }, data);
    await paste();
    await expect(editor(page).locator('img.pm-image')).toHaveAttribute('src', '/medias/collage.png');
    // Une autre image du même nom ne remplace pas la première.
    await paste();
    await expect(editor(page).locator('img.pm-image[src="/medias/collage-2.png"]')).toBeVisible();
    await expect(editor(page).locator('img.pm-image')).toHaveCount(2);
    expect(siteFileExists('medias/collage.png')).toBe(true);
  });

  test('la barre d\'outils devient compacte quand la place manque', async ({ page }) => {
    await expect(page.locator('.toolbar-compact')).toBeHidden();
    await page.setViewportSize({ width: 800, height: 700 });
    const toolbar = page.locator('.toolbar-compact');
    await expect(toolbar).toBeVisible();
    await selectText(page, 'premier');
    await toolbar.getByRole('button', { name: 'Style' }).click();
    await toolbar.locator('.toolbar-dropdown:visible').getByText('Gras').click();
    await expect(toolbar.locator('.toolbar-dropdown:visible')).toBeHidden();
    await save(page);
    await expectBody(FILE, 'Contenu du **premier** article.');
  });
});
