// integration.spec.js — Tests d'intégration E2E (flux complets cross-composants)
import { test, expect } from './helpers.js';
import { resetContent, loginViaUI, waitForSidebar, clickSection, clickPage, waitForEditor, apiGet, addContent } from './helpers.js';

test.describe('Intégration — Flux complets', () => {
  test.beforeEach(async ({ page }) => {
    resetContent();
    await loginViaUI(page);
  });

  test('flux complet : créer sous-section + page + éditer + build', async ({ page }) => {
    // 1. Créer une sous-section "projets" dans "Articles"
    await addContent(page, 'Articles', 'Nouvelle sous-section');
    let dialog = page.locator('.dialog:visible');
    await dialog.locator('input[type="text"]').first().fill('Projets');
    await dialog.locator('button:has-text("Créer")').click();
    await expect(page.locator('.dialog-overlay:visible')).toHaveCount(0);

    // 2. Ouvrir Articles pour voir la sous-section
    await clickSection(page, 'Articles');
    await expect(page.locator('.sidebar-subsection-title:has-text("Projets")')).toBeVisible();

    // 3. Créer une page "Mon Projet" dans la sous-section
    const subSection = page.locator('.sidebar-subsection-title:has-text("Projets")');
    await subSection.locator('.sidebar-section-add').click();
    await page.locator('.sidebar-context-menu').waitFor({ state: 'visible' });
    await page.locator('.sidebar-context-menu button:has-text("Nouvelle page")').click();

    dialog = page.locator('.dialog:visible');
    await dialog.locator('input[type="text"]').first().fill('Mon Projet');
    await dialog.locator('button:has-text("Créer")').click();
    await expect(page.locator('.dialog-overlay:visible')).toHaveCount(0);

    // 4. Ouvrir la sous-section et naviguer vers la page
    await page.locator('.sidebar-subsection-title:has-text("Projets")').click();
    await clickPage(page, 'Mon Projet');
    await waitForEditor(page);

    // 5. Éditer le contenu
    await page.locator('.ProseMirror').click();
    await page.keyboard.type('Description de mon projet.');

    // 6. Sauvegarder
    await page.keyboard.press('Control+s');
    await expect(page.locator('.status-bar')).toContainText('Sauvegardé', { timeout: 3000 });

    // 7. Vérifier via l'API
    const file = await apiGet('/content/read?path=articles/projets/mon-projet.md');
    expect(file.front_matter.title).toBe('Mon Projet');
    expect(file.body).toContain('Description de mon projet');
  });

  test('la sidebar reflète les modifications du front matter après sauvegarde', async ({ page }) => {
    // Charger un article
    await clickSection(page, 'Articles');
    await clickPage(page, 'Premier article');
    await waitForEditor(page);

    // Modifier le titre dans le front matter
    const titleInput = page.locator('.frontmatter-form input[type="text"]').first();
    await titleInput.click();
    await titleInput.press('Control+a');
    await titleInput.type('Article Renommé');

    // Sauvegarder
    await page.keyboard.press('Control+s');
    await expect(page.locator('.status-bar')).toContainText('Sauvegardé', { timeout: 5000 });

    // Recharger pour rafraîchir la sidebar
    await page.reload();
    await waitForSidebar(page);

    // La sidebar affiche le nouveau titre
    await expect(page.locator('.sidebar-page:has-text("Article Renommé")')).toBeVisible();
  });

  test('créer plusieurs pages et vérifier l\'ordre par poids', async ({ page }) => {
    // Créer page dans Articles via menu +
    await addContent(page, 'Articles', 'Nouvelle page');
    const dialog = page.locator('.dialog:visible');
    await dialog.locator('input[type="text"]').first().fill('Page C');
    await dialog.locator('button:has-text("Créer")').click();
    await expect(page.locator('.dialog-overlay:visible')).toHaveCount(0);

    // Vérifier l'arbre via l'API
    const content = await apiGet('/content');
    const articles = content.find(s => s.name === 'articles');
    const pages = articles.children.filter(c => !c.is_section);
    expect(pages).toHaveLength(3);
    // Triées par weight : 1, 2, 30 (auto-weight)
    expect(pages[0].title).toBe('Premier article');
    expect(pages[1].title).toBe('Deuxième article');
    expect(pages[2].title).toBe('Page C');
  });

  test('l\'API retourne [] (pas null) pour une section sans pages', async ({ page }) => {
    const content = await apiGet('/content');
    const about = content.find(s => s.name === 'a-propos');
    expect(about.children).toEqual([]);
    expect(about.children).not.toBeNull();
  });

  test('navigation rapide entre fichiers ne corrompt pas le contenu', async ({ page }) => {
    await clickSection(page, 'Articles');

    // Naviguer rapidement entre les pages
    await clickPage(page, 'Premier article');
    await page.waitForTimeout(100);
    await clickPage(page, 'Deuxième article');
    await page.waitForTimeout(100);
    await clickPage(page, 'Premier article');
    await waitForEditor(page);

    // Le contenu affiché correspond au bon fichier
    await expect(page.locator('.ProseMirror')).toContainText('premier article');
    await expect(page.locator('.frontmatter-form input[type="text"]').first()).toHaveValue('Premier article');
  });

  test('le titre de la page est correct', async ({ page }) => {
    await expect(page).toHaveTitle('Bascule');
  });

  test('l\'état initial ne montre pas de bouton Supprimer/Sauvegarder', async ({ page }) => {
    // Sans fichier sélectionné, pas de bouton Supprimer ni Sauvegarder
    await expect(page.locator('.frontmatter-form .btn-icon-danger')).toHaveCount(0);
    await expect(page.locator('.frontmatter-form .btn-save')).toHaveCount(0);
  });

  test('sélectionner un fichier affiche les boutons d\'action', async ({ page }) => {
    await clickSection(page, 'Articles');
    await clickPage(page, 'Premier article');
    await waitForEditor(page);

    await expect(page.locator('.frontmatter-form .btn-icon-danger')).toBeVisible();
    await expect(page.locator('.frontmatter-form .btn-save')).toBeVisible();
  });
});
