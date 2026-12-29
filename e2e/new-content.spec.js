// new-content.spec.js — Tests E2E de la création de contenu (menu contextuel + dialogue)
import { test, expect } from './helpers.js';
import { resetContent, loginViaUI, waitForSidebar, clickSection, apiGet, addContent, readSiteFile, openEditor, fillNewContentDialog } from './helpers.js';

test.describe('Création de contenu — Menu contextuel et dialogue', () => {
  test.beforeEach(async ({ page }) => {
    resetContent();
    await loginViaUI(page);
  });

  // --- Menu contextuel ---

  test('cliquer sur + ouvre un menu contextuel', async ({ page }) => {
    const section = page.locator('.sidebar-section-title:has-text("Articles")');
    await section.hover();
    await section.locator('.sidebar-section-add').click();
    const menu = page.locator('.sidebar-context-menu');
    await expect(menu).toBeVisible();
    await expect(menu.getByRole('button')).toHaveCount(2);
    await expect(menu.getByRole('button').nth(0)).toContainText('Nouvelle page');
    await expect(menu.getByRole('button').nth(1)).toContainText('Nouvelle sous-section');
  });

  test('le menu se ferme au clic extérieur', async ({ page }) => {
    const section = page.locator('.sidebar-section-title:has-text("Articles")');
    await section.hover();
    await section.locator('.sidebar-section-add').click();
    await expect(page.locator('.sidebar-context-menu')).toBeVisible();

    // Cliquer ailleurs
    await page.click('.sidebar-header');
    await expect(page.locator('.sidebar-context-menu')).toBeHidden();
  });

  // --- Dialogue nouvelle page ---

  test('menu "Nouvelle page" ouvre le dialogue', async ({ page }) => {
    await addContent(page, 'Articles', 'Nouvelle page');
    const dialog = page.locator('.dialog:visible');
    await expect(dialog).toBeVisible();
    await expect(dialog.locator('h2')).toHaveText('Nouvelle page');
  });

  test('le dialogue n\'a pas de sélecteur de section', async ({ page }) => {
    await addContent(page, 'Articles', 'Nouvelle page');
    await expect(page.locator('.dialog:visible select')).toHaveCount(0);
  });

  test('le titre est le premier champ du dialogue', async ({ page }) => {
    await addContent(page, 'Articles', 'Nouvelle page');
    const dialog = page.locator('.dialog:visible');
    const firstInput = dialog.locator('input[type="text"]').first();
    // Le label du premier champ devrait être "Titre"
    await expect(dialog.locator('.form-group').first().locator('label')).toContainText('Titre');
    await firstInput.fill('Test');
    await expect(firstInput).toHaveValue('Test');
  });

  test('le slug est auto-généré depuis le titre', async ({ page }) => {
    await addContent(page, 'Articles', 'Nouvelle page');
    const dialog = page.locator('.dialog:visible');
    await dialog.locator('input[type="text"]').first().fill('Mon Bel Article');
    // Le slug devrait être auto-calculé
    await expect(dialog.locator('input[type="text"]').nth(1)).toHaveValue('mon-bel-article');
  });

  test('le slug gère les accents et caractères spéciaux', async ({ page }) => {
    await addContent(page, 'Articles', 'Nouvelle page');
    const dialog = page.locator('.dialog:visible');
    await dialog.locator('input[type="text"]').first().fill('À propos de l\'été');
    await expect(dialog.locator('input[type="text"]').nth(1)).toHaveValue('a-propos-de-lete');
  });

  test('créer une nouvelle page dans une section', async ({ page }) => {
    await addContent(page, 'Articles', 'Nouvelle page');
    const dialog = page.locator('.dialog:visible');
    await dialog.locator('input[type="text"]').first().fill('Nouveau Sujet');
    await dialog.locator('button:has-text("Créer")').click();
    await expect(page.locator('.dialog-overlay:visible')).toHaveCount(0);

    // Vérifier via l'API que la page existe
    const content = await apiGet('/content');
    const articles = content.find(s => s.name === 'articles');
    const pages = articles.children.filter(c => !c.is_section);
    const newPage = pages.find(p => p.name === 'nouveau-sujet');
    expect(newPage).toBeDefined();
    expect(newPage.title).toBe('Nouveau Sujet');
  });

  test('validation — titre requis', async ({ page }) => {
    await addContent(page, 'Articles', 'Nouvelle page');
    const dialog = page.locator('.dialog:visible');
    // Ne rien remplir, cliquer Créer
    await dialog.locator('button:has-text("Créer")').click();
    // Erreur affichée
    await expect(dialog).toContainText('requis');
    await expect(dialog).toBeVisible();
  });

  test('annuler ferme le dialogue', async ({ page }) => {
    await addContent(page, 'Articles', 'Nouvelle page');
    await expect(page.locator('.dialog:visible')).toBeVisible();
    await page.click('.dialog:visible button:has-text("Annuler")');
    await expect(page.locator('.dialog-overlay:visible')).toHaveCount(0);
  });

  test('cliquer sur l\'overlay ferme le dialogue', async ({ page }) => {
    await addContent(page, 'Articles', 'Nouvelle page');
    await expect(page.locator('.dialog:visible')).toBeVisible();
    await page.locator('.dialog-overlay:visible').click({ position: { x: 10, y: 10 } });
    await expect(page.locator('.dialog-overlay:visible')).toHaveCount(0);
  });

  // --- Sous-sections ---

  test('menu "Nouvelle sous-section" ouvre le dialogue', async ({ page }) => {
    await addContent(page, 'Articles', 'Nouvelle sous-section');
    const dialog = page.locator('.dialog:visible');
    await expect(dialog).toBeVisible();
    await expect(dialog.locator('h2')).toHaveText('Nouvelle sous-section');
  });

  test('créer une sous-section', async ({ page }) => {
    await addContent(page, 'Articles', 'Nouvelle sous-section');
    const dialog = page.locator('.dialog:visible');
    await dialog.locator('input[type="text"]').first().fill('Actualités');
    await expect(dialog.locator('input[type="text"]').nth(1)).toHaveValue('actualites');
    await dialog.locator('button:has-text("Créer")').click();
    await expect(page.locator('.dialog-overlay:visible')).toHaveCount(0);

    // Vérifier via l'API
    const content = await apiGet('/content');
    const articles = content.find(s => s.name === 'articles');
    const sub = articles.children.find(c => c.is_section && c.name === 'actualites');
    expect(sub).toBeDefined();
    expect(sub.title).toBe('Actualités');
  });

  test('la sous-section apparaît dans la sidebar', async ({ page }) => {
    // Créer la sous-section
    await addContent(page, 'Articles', 'Nouvelle sous-section');
    const dialog = page.locator('.dialog:visible');
    await dialog.locator('input[type="text"]').first().fill('Actualités');
    await dialog.locator('button:has-text("Créer")').click();
    await expect(page.locator('.dialog-overlay:visible')).toHaveCount(0);

    // Ouvrir Articles
    await clickSection(page, 'Articles');
    await expect(page.locator('.sidebar-subsection-title:has-text("Actualités")')).toBeVisible();
  });

  test('le + sur une sous-section ne propose que Nouvelle page', async ({ page }) => {
    // Créer d'abord une sous-section
    await addContent(page, 'Articles', 'Nouvelle sous-section');
    const dialog = page.locator('.dialog:visible');
    await dialog.locator('input[type="text"]').first().fill('Actualités');
    await dialog.locator('button:has-text("Créer")').click();
    await expect(page.locator('.dialog-overlay:visible')).toHaveCount(0);

    // Ouvrir Articles pour voir la sous-section
    await clickSection(page, 'Articles');

    // Cliquer sur le + de la sous-section
    const sub = page.locator('.sidebar-subsection-title:has-text("Actualités")');
    await sub.locator('.sidebar-section-add').click();
    const menu = page.locator('.sidebar-context-menu');
    await expect(menu).toBeVisible();
    // Seule "Nouvelle page" doit être proposée
    await expect(menu.getByRole('button')).toHaveCount(1);
    await expect(menu.getByRole('button').first()).toContainText('Nouvelle page');
  });

  test('un slug déjà pris bloque la création', async ({ page }) => {
    await addContent(page, 'Articles', 'Nouvelle page');
    const dialog = page.locator('.dialog:visible');
    const [title, slug] = [dialog.locator('input[type="text"]').nth(0), dialog.locator('input[type="text"]').nth(1)];
    await title.fill('Premier article');
    await expect(dialog).toContainText('existe déjà');
    await expect(dialog.getByRole('button', { name: 'Créer' })).toBeDisabled();
    await slug.fill('autre-adresse');
    await title.fill('Premier article bis');
    await expect(slug).toHaveValue('autre-adresse'); // choisi à la main
    await dialog.getByRole('button', { name: 'Créer' }).click();
    await expect(page.locator('.dialog-overlay:visible')).toHaveCount(0);
    expect(readSiteFile('content/articles/autre-adresse.md')).toContain('title = "Premier article bis"');
  });

  test('créer une page depuis l\'éditeur garde le texte en cours', async ({ page }) => {
    await openEditor(page);
    await page.locator('.ProseMirror').click();
    await page.keyboard.type('Pas encore enregistré');
    await addContent(page, 'Articles', 'Nouvelle page');
    await fillNewContentDialog(page, 'Depuis l’éditeur');
    expect(readSiteFile('content/articles/depuis-lediteur.md')).toContain('Depuis l’éditeur');
    await expect(page.locator('.ProseMirror')).toContainText('Pas encore enregistré');
  });

  test('icône info slug affiche un tooltip', async ({ page }) => {
    await addContent(page, 'Articles', 'Nouvelle page');
    const infoIcon = page.locator('.slug-info-icon');
    await expect(infoIcon).toBeVisible();
    // L'info-bulle est un attribut title
    const title = await infoIcon.getAttribute('title');
    expect(title).toContain('slug');
  });
});
