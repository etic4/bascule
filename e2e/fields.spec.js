// fields.spec.js — Champs particuliers : tags, contenu lié, champs inconnus
import { test, expect, addContent, waitForSidebar, resetContent, loginViaUI, openContent, clickSection, clickPage, writeSiteFile, readSiteFile, publishSite, save } from './helpers.js';
import { makePng } from './png.js';

const FILE = 'content/articles/premier-article.md';

test.describe('Champs', () => {
  test.beforeEach(async ({ page }) => {
    resetContent();
    writeSiteFile(FILE, `+++
title = "Premier article"
weight = 1
note = 4.5
tags = ["jardin", "potager"]

[extra]
couleur = "vert"
+++

Contenu du premier article.
`);
    await loginViaUI(page);
    await publishSite(); // relit les champs du site
    await page.reload();
  });

  // Le serveur garde les champs lus à la publication : les tests suivants auraient ceux d'ici.
  test.afterEach(async () => {
    resetContent();
    await publishSite();
  });

  test('« × » ne retire que le tag voulu', async ({ page }) => {
    await openContent(page, 'Articles', 'Premier article');
    await page.locator('.btn-preferences').click();
    const chips = page.locator('.dialog:visible .tag-chip');
    await expect(chips).toHaveCount(2);
    await chips.filter({ hasText: 'potager' }).locator('.tag-remove').click();
    await page.waitForTimeout(100);
    expect(await chips.count()).toBe(1);
  });

  test('ajouter et retirer des tags au clavier', async ({ page }) => {
    await openContent(page, 'Articles', 'Premier article');
    await page.locator('.btn-preferences').click();
    const dialog = page.locator('.dialog:visible');
    await expect(dialog.locator('.tag-chip')).toHaveCount(2);
    await dialog.locator('.tag-input').click();
    await page.keyboard.press('Backspace');
    await expect(dialog.locator('.tag-chip')).toHaveCount(1);
    await expect(dialog.locator('.tags-suggestions')).toContainText('potager');
    await dialog.locator('.tag-input').fill('fleurs');
    await page.keyboard.press('Enter');
    await expect(dialog.locator('.tag-chip')).toHaveCount(2);
    await dialog.getByRole('button', { name: 'Enregistrer' }).click();
    await save(page);
    expect(readSiteFile(FILE)).toMatch(/tags = \[\s*"jardin",\s*"fleurs"\s*\]/);
  });

  test('enregistrer conserve les champs que l\'interface ne connaît pas', async ({ page }) => {
    await openContent(page, 'Articles', 'Premier article');
    await page.locator('.frontmatter-form input[type="text"]').fill('Titre changé');
    await save(page);
    const file = readSiteFile(FILE);
    expect(file).toContain('title = "Titre changé"');
    expect(file).toMatch(/^weight = 1$/m);
    expect(file).toMatch(/^note = 4\.5$/m);
    expect(file).toMatch(/\[extra\]\s+couleur = "vert"/);
  });

  test('une page liée affiche le contenu de sa source, sans éditeur', async ({ page }) => {
    await openContent(page, 'Articles', 'Premier article');
    await page.locator('.btn-preferences').click();
    const dialog = page.locator('.dialog:visible');
    await dialog.locator('select').selectOption('a-propos');
    await dialog.getByRole('button', { name: 'Enregistrer' }).click();
    await expect(page.locator('.content-source-banner')).toContainText('Contenu lié à À propos');
    await expect(page.locator('.toolbar:visible')).toHaveCount(0);
    await expect(page.locator('.editor-column .ProseMirror')).toHaveText('Page à propos.');
    await expect(page.locator('.editor-column .ProseMirror')).toHaveAttribute('contenteditable', 'false');
    await save(page);
    expect(readSiteFile(FILE)).toContain('content_source = "a-propos"');

    await page.getByRole('link', { name: 'Voir la source' }).click();
    await expect(page.locator('.frontmatter-form input[type="text"]')).toHaveValue('À propos');
  });

  test('choisir une image et une date', async ({ page }) => {
    writeSiteFile('medias/photo.png', makePng(400, 200));
    writeSiteFile('content/articles/_schema.toml', '[fields.photo]\ntype = "image"\nhelp = "En haut de la page"\n\n[fields.date]\ntype = "date"\n');
    await publishSite();
    await openContent(page, 'Articles', 'Premier article');
    await page.locator('.btn-preferences').click();
    const dialog = page.locator('#settings-dialog');
    await expect(dialog).toContainText('En haut de la page');
    await dialog.locator('input[type="date"]').fill('2026-03-04');
    await dialog.getByRole('button', { name: 'Choisir une image' }).click();
    const picker = page.locator('.media-picker-dialog');
    await picker.locator('.media-picker-item').click();
    await picker.getByRole('button', { name: 'Insérer' }).click();
    await expect(dialog.locator('[data-field="photo"]')).toHaveValue('photo.png');
    await dialog.getByRole('button', { name: 'Enregistrer' }).click();
    await save(page);
    expect(readSiteFile(FILE)).toContain('photo = "photo.png"');
    expect(readSiteFile(FILE)).toContain('date = "2026-03-04"');
  });

  test('l\'image de la page est visible au-dessus du texte', async ({ page }) => {
    writeSiteFile('medias/photo 1.png', makePng(400, 200));
    writeSiteFile('content/articles/_schema.toml', '[fields.photo]\ntype = "image"\nlabel = "Couverture"\n');
    await publishSite();
    await openContent(page, 'Articles', 'Premier article');
    const box = page.getByRole('group', { name: 'Couverture' });
    await expect(box.locator('img')).toBeHidden();
    await box.getByRole('button', { name: 'Ajouter une image' }).click();
    const picker = page.locator('.media-picker-dialog');
    await picker.locator('.media-picker-item').click();
    await picker.getByRole('button', { name: 'Insérer' }).click();
    await expect(box.locator('img')).toBeVisible();
    await expect.poll(() => box.locator('img').evaluate((img) => img.naturalWidth)).toBe(400);
    await save(page);
    expect(readSiteFile(FILE)).toContain('photo = "photo 1.png"');

    // Le dialogue change aussi la miniature ; une image absente est signalée.
    await page.locator('.btn-preferences').click();
    const dialog = page.locator('#settings-dialog');
    await dialog.locator('[data-field="photo"]').fill('absente.png');
    await dialog.getByRole('button', { name: 'Enregistrer' }).click();
    await expect(box).toContainText('Image introuvable : absente.png');

    await box.getByRole('button', { name: 'Retirer' }).click();
    await expect(box.getByRole('button', { name: 'Ajouter une image' })).toBeFocused();
    await save(page);
    expect(readSiteFile(FILE)).not.toContain('photo =');
  });

  test('choisir les champs d\'une nouvelle page', async ({ page }) => {
    writeSiteFile('content/articles/_schema.toml', `[fields.lieu]
required = true
[fields.niveau]
type = "select"
default = "facile"
options = [{ value = "facile", label = "Facile" }, { value = "dur", label = "Difficile" }]
[fields.auteur]
label = "Auteur"
`);
    await publishSite();
    await addContent(page, 'Articles', 'Nouvelle page');
    const dialog = page.locator('#content-dialog');
    const field = (name) => dialog.locator(`[data-new="${name}"]`);
    await expect(field('niveau').locator('select')).toHaveValue('facile');
    await expect(field('auteur')).toBeHidden();
    await dialog.locator('#content-title').fill('Choisie');

    // Un champ obligatoire, ou ajouté, doit être rempli.
    await dialog.getByRole('button', { name: 'Créer' }).click();
    await expect(field('lieu').locator('input')).toBeFocused();
    await field('lieu').locator('input').fill('Lyon');
    await dialog.getByRole('button', { name: '+ Auteur' }).click();
    await expect(field('auteur').locator('input')).toBeFocused();
    await dialog.getByRole('button', { name: 'Créer' }).click();
    await expect(dialog).toBeVisible();
    await field('auteur').getByRole('button', { name: 'Retirer ce champ' }).click();
    await expect(field('auteur')).toBeHidden();

    await field('niveau').locator('select').selectOption({ label: 'Difficile' });
    await dialog.getByRole('button', { name: '+ Tags' }).click();
    await page.keyboard.type('fleurs');
    await page.keyboard.press('Enter');
    await expect(dialog.locator('.tag-chip')).toHaveCount(1);
    await dialog.getByRole('button', { name: '+ Ne pas publier' }).click();
    await expect(field('draft').locator('input')).toBeChecked();
    await dialog.getByRole('button', { name: 'Créer' }).click();
    await expect(dialog).toBeHidden();
    const file = readSiteFile('content/articles/choisie.md');
    expect(file).toContain('lieu = "Lyon"');
    expect(file).toContain('niveau = "dur"');
    expect(file).toContain('draft = true');
    expect(file).toMatch(/tags = \[\s*"fleurs"\s*\]/);
    expect(file).not.toContain('auteur');
  });

  test('changer le tri et la pagination d\'une section qui n\'en a pas', async ({ page }) => {
    writeSiteFile('content/articles/_index.md', '+++\ntitle = "Articles"\nweight = 10\n+++\n');
    await publishSite();
    await page.goto('/admin/edit?path=articles/_index.md');
    const settings = page.locator('.btn-preferences');
    const dialog = page.locator('#settings-dialog');
    const perList = dialog.locator('[data-field="paginate_by"]');
    const apply = dialog.getByRole('button', { name: 'Enregistrer' });
    await settings.click();
    await expect(perList).toHaveValue('');
    await perList.fill('0');
    await apply.click();
    await expect(perList).toBeFocused(); // au moins 1
    await perList.fill('5');
    await dialog.locator('[data-field="sort_by"]').selectOption({ label: 'De la plus récente à la plus ancienne' });
    await apply.click();
    await save(page);
    let file = readSiteFile('content/articles/_index.md');
    expect(file).toContain('sort_by = "date"');
    expect(file).toMatch(/^paginate_by = 5$/m);

    await settings.click();
    await perList.fill('');
    await dialog.locator('[data-field="sort_by"]').selectOption('');
    await apply.click();
    await save(page);
    file = readSiteFile('content/articles/_index.md');
    expect(file).not.toMatch(/sort_by|paginate_by/);
  });

  test('choisir le tri d\'une nouvelle section, depuis n\'importe quelle page', async ({ page }) => {
    await page.goto('/admin/');
    await waitForSidebar(page);
    await page.locator('.sidebar-new-section').click();
    const dialog = page.locator('#content-dialog');
    await dialog.locator('#content-title').fill('Carnet');
    await dialog.getByRole('button', { name: '+ Tri' }).click();
    await dialog.locator('[data-field="sort_by"]').selectOption({ label: 'De la plus récente à la plus ancienne' });
    await dialog.getByRole('button', { name: 'Créer' }).click();
    await expect(dialog).toBeHidden();
    expect(readSiteFile('content/carnet/_index.md')).toContain('sort_by = "date"');
  });

  test('un champ obligatoire vide empêche d\'enregistrer', async ({ page }) => {
    writeSiteFile('content/articles/_schema.toml', '[fields.lieu]\nrequired = true\n\n[fields.themes]\ntype = "tags"\nrequired = true\n');
    await publishSite();
    await openContent(page, 'Articles', 'Premier article');
    const title = page.locator('#page-title');
    const before = readSiteFile(FILE);
    await title.fill('');
    await page.keyboard.press('Control+s');
    await expect(title).toBeFocused();
    await title.fill('Autre titre');
    await page.keyboard.press('Control+s');
    const dialog = page.locator('#settings-dialog');
    await expect(dialog).toBeVisible();
    await expect(dialog.locator('[data-field="lieu"]')).toBeFocused();
    expect(readSiteFile(FILE)).toBe(before);

    await dialog.locator('[data-field="lieu"]').fill('Lyon');
    await dialog.getByRole('button', { name: 'Enregistrer' }).click();
    await expect(dialog.locator('#field-themes')).toBeFocused();
    await page.keyboard.type('fête');
    await page.keyboard.press('Enter');
    await dialog.getByRole('button', { name: 'Enregistrer' }).click();
    await expect(dialog).toBeHidden();
    await save(page);
    expect(readSiteFile(FILE)).toContain('lieu = "Lyon"');
    expect(readSiteFile(FILE)).toContain('title = "Autre titre"');
  });
});
