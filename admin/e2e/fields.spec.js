// fields.spec.js — Champs particuliers : tags, contenu lié, champs inconnus
import { test, expect, resetContent, loginViaUI, openContent, clickSection, clickPage, writeSiteFile, readSiteFile, apiPost, save } from './helpers.js';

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
    await apiPost('/build'); // relit les champs du site
    await page.reload();
    await page.locator('.sidebar-nav-item').nth(1).click();
  });

  test('« × » ne retire que le tag voulu', async ({ page }) => {
    test.fail(true, 'défaut connu, voir DEFAUTS.md');
    await openContent(page, 'Articles', 'Premier article');
    await page.locator('.btn-preferences').click();
    const chips = page.locator('.dialog .tag-chip');
    await expect(chips).toHaveCount(2);
    await chips.filter({ hasText: 'potager' }).locator('.tag-remove').click();
    await page.waitForTimeout(100);
    expect(await chips.count()).toBe(1);
  });

  test('ajouter et retirer des tags au clavier', async ({ page }) => {
    await openContent(page, 'Articles', 'Premier article');
    await page.locator('.btn-preferences').click();
    const dialog = page.locator('.dialog');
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
    const dialog = page.locator('.dialog');
    await dialog.locator('select').selectOption('a-propos');
    await dialog.getByRole('button', { name: 'Enregistrer' }).click();
    await expect(page.locator('.content-source-banner')).toContainText('Contenu lié à À propos');
    await expect(page.locator('.toolbar')).toHaveCount(0);
    await expect(page.locator('.editor-column .ProseMirror')).toHaveText('Page à propos.');
    await expect(page.locator('.editor-column .ProseMirror')).toHaveAttribute('contenteditable', 'false');
    await save(page);
    expect(readSiteFile(FILE)).toContain('content_source = "a-propos"');

    await page.getByRole('button', { name: 'Voir la source' }).click();
    await expect(page.locator('.frontmatter-form input[type="text"]')).toHaveValue('À propos');
  });
});
