// sidebar.spec.js — Tests E2E de la navigation sidebar
import { test, expect } from './helpers.js';
import { resetContent, loginViaUI, waitForSidebar, clickSection } from './helpers.js';

test.describe('Sidebar — Navigation', () => {
  test.beforeEach(async ({ page }) => {
    resetContent();
    await loginViaUI(page);
  });

  test('affiche l\'entrée "Contenu" dans la navigation', async ({ page }) => {
    // Depuis le refactor en menus dépliants, "Contenu" est un bouton nav,
    // plus un titre dans .sidebar-header.
    await expect(page.locator('.sidebar-nav-item').filter({ hasText: 'Contenu' })).toBeVisible();
  });

  test('affiche les sections triées par poids', async ({ page }) => {
    // .sidebar-home a aussi la classe .sidebar-section-title depuis l'ajout
    // de la page d'accueil au tree — on l'exclut pour ne compter que les
    // vraies sections de contenu.
    const sections = page.locator('.sidebar-section-title:not(.sidebar-home)');
    await expect(sections).toHaveCount(2);
    // Articles (weight:1) avant À propos (weight:99)
    await expect(sections.nth(0)).toContainText('Articles');
    await expect(sections.nth(1)).toContainText('À propos');
  });

  test('déplier une section affiche ses pages', async ({ page }) => {
    // Cliquer sur "Articles" pour déplier (toggle + select)
    await clickSection(page, 'Articles');
    // Utiliser un locateur basé sur le contenu plutôt que :first-child
    const articleSection = page.locator('.sidebar-section:has(.sidebar-section-title:has-text("Articles"))');
    const pages = articleSection.locator('.sidebar-page');
    await expect(pages).toHaveCount(2);
    await expect(pages.nth(0)).toContainText('Premier article');
    await expect(pages.nth(1)).toContainText('Deuxième article');
  });

  test('section sans pages ne montre aucune page enfant', async ({ page }) => {
    await clickSection(page, 'À propos');
    await page.waitForTimeout(200);
    const aboutSection = page.locator('.sidebar-section:has(.sidebar-section-title:has-text("À propos"))');
    await expect(aboutSection.locator('.sidebar-page')).toHaveCount(0);
  });

  test('cliquer sur une section la marque active', async ({ page }) => {
    await clickSection(page, 'Articles');
    const btn = page.locator('.sidebar-section-title:has-text("Articles")');
    await expect(btn).toHaveClass(/active/);
  });

  test('cliquer sur une page la marque active', async ({ page }) => {
    // D'abord déplier la section
    await clickSection(page, 'Articles');
    // Puis cliquer sur la page
    const pageBtn = page.locator('.sidebar-page:has-text("Premier article")');
    await pageBtn.click();
    await expect(pageBtn).toHaveClass(/active/);
  });

  test('replier une section masque ses pages', async ({ page }) => {
    // Déplier
    await clickSection(page, 'Articles');
    const articleSection = page.locator('.sidebar-section:has(.sidebar-section-title:has-text("Articles"))');
    await expect(articleSection.locator('.sidebar-page:visible')).not.toHaveCount(0);
    // Replier (re-cliquer sur le titre)
    await clickSection(page, 'Articles');
    await expect(articleSection.locator('.sidebar-page:visible')).toHaveCount(0);
  });

  test('chaque section a un bouton + visible au hover', async ({ page }) => {
    const section = page.locator('.sidebar-section-title:has-text("Articles")');
    await section.hover();
    await expect(section.locator('.sidebar-section-add')).toBeVisible();
  });
});
