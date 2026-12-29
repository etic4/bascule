// publish-status.spec.js — Tests E2E du statut de publication
//
// Vérifie le workflow "Enregistrer vs Publier" :
//   - badge d'état sur la page courante (publié / modifié / jamais publié)
//   - compteur sur le bouton Publier
//   - timestamps "Enregistré / Publié"
//   - renommage de "Brouillon" en "Ne pas publier"
import { test, expect } from './helpers.js';
import { resetContent, loginViaUI, clickSection, clickPage, waitForEditor, waitForStatus, apiGet } from './helpers.js';

test.describe('Publish status — badge, compteur, timestamps', () => {
  test.beforeEach(async ({ page }) => {
    resetContent();
    await loginViaUI(page);
  });

  test('badge "Jamais publié" ou "Modifié — non publié" tant que le site n\'a pas été construit', async ({ page }) => {
    await clickSection(page, 'Articles');
    await clickPage(page, 'Premier article');
    await waitForEditor(page);

    const badge = page.locator('[data-testid="publish-badge"]');
    await expect(badge).toBeVisible();
    // Le site test n'a jamais été publié (public/ n'existe pas) OU vient d'être
    // modifié. Dans les deux cas l'état ne doit pas être "published".
    await expect.poll(async () => badge.getAttribute('data-state'), { timeout: 5000 })
      .not.toBe('published');
  });

  test('badge passe à "Publié" après un clic sur Publier', async ({ page }) => {
    await clickSection(page, 'Articles');
    await clickPage(page, 'Premier article');
    await waitForEditor(page);

    // Publier le site
    await page.locator('[data-testid="publish-btn"]').click();
    // Attendre la confirmation backend (ssg.Build terminé).
    await waitForStatus(page, 'Site publié');

    // Vérifier que l'API reporte bien last_publish_at non null côté serveur.
    const status = await apiGet('/publish-status');
    expect(status.last_publish_at).toBeTruthy();

    // Le refresh event-driven de publishStatus doit ensuite faire passer
    // le badge à "published".
    const badge = page.locator('[data-testid="publish-badge"]');
    await expect.poll(async () => badge.getAttribute('data-state'), { timeout: 15000 })
      .toBe('published');
  });

  test('modifier une page après publication fait apparaître "Modifié — non publié"', async ({ page }) => {
    await clickSection(page, 'Articles');
    await clickPage(page, 'Premier article');
    await waitForEditor(page);

    // 1. Publier pour partir d'un état propre
    await page.locator('[data-testid="publish-btn"]').click();
    await waitForStatus(page, 'Site publié');
    const badge = page.locator('[data-testid="publish-badge"]');
    await expect.poll(async () => badge.getAttribute('data-state'), { timeout: 15000 })
      .toBe('published');

    // 2. Modifier puis sauvegarder (sans publier)
    const titleInput = page.locator('.frontmatter-form input[type="text"]').first();
    await titleInput.click();
    await titleInput.press('Control+a');
    await titleInput.type('Titre pour publish-status');
    await page.keyboard.press('Control+s');
    await waitForStatus(page, 'Sauvegardé');

    // 3. Le badge doit passer à "modifié"
    await expect.poll(async () => badge.getAttribute('data-state'), { timeout: 15000 })
      .toBe('modified');

    // 4. Le compteur pending doit afficher au moins 1
    const counter = page.locator('[data-testid="publish-pending-count"]');
    await expect(counter).toBeVisible();
    await expect(counter).toHaveText(/\d+/);
  });

  test('timestamps "Publié" et "Enregistré" s\'affichent', async ({ page }) => {
    await clickSection(page, 'Articles');
    await clickPage(page, 'Premier article');
    await waitForEditor(page);

    const ts = page.locator('[data-testid="publish-timestamps"]');
    await expect(ts).toBeVisible();

    // Publier puis vérifier que le timestamp "Publié" s'est mis à jour
    await page.locator('[data-testid="publish-btn"]').click();
    await waitForStatus(page, 'Site publié');
    await expect.poll(async () =>
      (await page.locator('[data-testid="pt-published"]').textContent())?.includes('Publié'),
      { timeout: 15000 }
    ).toBe(true);

    // Modifier + sauvegarder → le timestamp "Enregistré" apparaît
    const titleInput = page.locator('.frontmatter-form input[type="text"]').first();
    await titleInput.click();
    await titleInput.press('Control+a');
    await titleInput.type('Titre ts');
    await page.keyboard.press('Control+s');
    await waitForStatus(page, 'Sauvegardé');

    await expect(page.locator('[data-testid="pt-saved"]')).toBeVisible();
  });
});

test.describe('Sidebar — pastille et compteur d\'éléments non publiés', () => {
  test.beforeEach(async ({ page }) => {
    resetContent();
    await loginViaUI(page);
  });

  test('après publication propre, aucune pastille ni badge pending', async ({ page }) => {
    await clickSection(page, 'Articles');
    await clickPage(page, 'Premier article');
    await waitForEditor(page);

    // Partir d'un état publié propre
    await page.locator('[data-testid="publish-btn"]').click();
    await waitForStatus(page, 'Site publié');

    // Attendre que les indicateurs disparaissent (refresh event-driven ou polling)
    await expect.poll(async () =>
      page.locator('[data-testid="sidebar-page-dot"]').count(),
      { timeout: 15000 }
    ).toBe(0);
    await expect(page.locator('[data-testid="sidebar-pending-badge"]')).toHaveCount(0);
  });

  test('modifier une page fait apparaître pastille sur la page et badge sur la section', async ({ page }) => {
    await clickSection(page, 'Articles');
    await clickPage(page, 'Premier article');
    await waitForEditor(page);

    // Publier pour partir propre
    await page.locator('[data-testid="publish-btn"]').click();
    await waitForStatus(page, 'Site publié');
    await expect.poll(async () =>
      page.locator('[data-testid="sidebar-pending-badge"]').count(),
      { timeout: 15000 }
    ).toBe(0);

    // Modifier + enregistrer le Premier article
    const titleInput = page.locator('.frontmatter-form input[type="text"]').first();
    await titleInput.click();
    await titleInput.press('Control+a');
    await titleInput.type('Titre modifié A');
    await page.keyboard.press('Control+s');
    await waitForStatus(page, 'Sauvegardé');

    // Pastille sur la page modifiée — la page a un titre différent maintenant.
    // Cible la pastille par son voisinage dans la sidebar.
    await expect.poll(async () =>
      page.locator('[data-testid="sidebar-page-dot"]').count(),
      { timeout: 15000 }
    ).toBeGreaterThanOrEqual(1);

    // Badge avec "1" sur la section Articles
    const sectionBadge = page.locator('.sidebar-section-title:has-text("Articles") [data-testid="sidebar-pending-badge"]');
    await expect(sectionBadge).toBeVisible();
    await expect(sectionBadge).toHaveText('1');
  });

  test('modifier deux pages : le badge de section passe à 2, deux pastilles visibles', async ({ page }) => {
    await clickSection(page, 'Articles');
    await clickPage(page, 'Premier article');
    await waitForEditor(page);

    // Publier pour partir propre
    await page.locator('[data-testid="publish-btn"]').click();
    await waitForStatus(page, 'Site publié');
    await expect.poll(async () =>
      page.locator('[data-testid="sidebar-pending-badge"]').count(),
      { timeout: 15000 }
    ).toBe(0);

    // Modifier + enregistrer le Premier article
    let titleInput = page.locator('.frontmatter-form input[type="text"]').first();
    await titleInput.click();
    await titleInput.press('Control+a');
    await titleInput.type('Titre A');
    await page.keyboard.press('Control+s');
    await waitForStatus(page, 'Sauvegardé');

    // Naviguer vers Deuxième article et modifier aussi
    await clickPage(page, 'Deuxième article');
    await waitForEditor(page);
    titleInput = page.locator('.frontmatter-form input[type="text"]').first();
    await titleInput.click();
    await titleInput.press('Control+a');
    await titleInput.type('Titre B');
    await page.keyboard.press('Control+s');
    await waitForStatus(page, 'Sauvegardé');

    // Le badge de la section Articles doit afficher 2
    const sectionBadge = page.locator('.sidebar-section-title:has-text("Articles") [data-testid="sidebar-pending-badge"]');
    await expect.poll(async () => (await sectionBadge.textContent())?.trim(), { timeout: 15000 })
      .toBe('2');

    // Et il doit y avoir au moins deux pastilles
    await expect.poll(async () =>
      page.locator('[data-testid="sidebar-page-dot"]').count(),
      { timeout: 15000 }
    ).toBeGreaterThanOrEqual(2);
  });

  test('cliquer Publier nettoie badges et pastilles', async ({ page }) => {
    await clickSection(page, 'Articles');
    await clickPage(page, 'Premier article');
    await waitForEditor(page);

    // Modifier + enregistrer sans publier
    const titleInput = page.locator('.frontmatter-form input[type="text"]').first();
    await titleInput.click();
    await titleInput.press('Control+a');
    await titleInput.type('En attente');
    await page.keyboard.press('Control+s');
    await waitForStatus(page, 'Sauvegardé');

    await expect.poll(async () =>
      page.locator('[data-testid="sidebar-pending-badge"]').count(),
      { timeout: 15000 }
    ).toBeGreaterThanOrEqual(1);

    // Publier → tout doit disparaître
    await page.locator('[data-testid="publish-btn"]').click();
    await waitForStatus(page, 'Site publié');
    await expect.poll(async () =>
      page.locator('[data-testid="sidebar-pending-badge"]').count(),
      { timeout: 15000 }
    ).toBe(0);
    await expect(page.locator('[data-testid="sidebar-page-dot"]')).toHaveCount(0);
  });
});

test.describe('Renommage du flag "Brouillon" → "Ne pas publier"', () => {
  test.beforeEach(async ({ page }) => {
    resetContent();
    await loginViaUI(page);
  });

  test('le label est "Ne pas publier" (pas "Brouillon") et présent sur les pages', async ({ page }) => {
    await clickSection(page, 'Articles');
    await clickPage(page, 'Premier article');
    await waitForEditor(page);

    const toggle = page.locator('.draft-toggle');
    await expect(toggle).toBeVisible();
    await expect(toggle).toContainText('Ne pas publier');
    await expect(toggle).not.toContainText('Brouillon');
    // L'aide contextuelle est exposée en title="…" sur le label
    await expect(toggle).toHaveAttribute('title', /ne sera pas générée/i);
  });

  test('le toggle est absent sur les _index.md de section (comportement préservé)', async ({ page }) => {
    await clickSection(page, 'Articles');
    await waitForEditor(page);
    await expect(page.locator('.draft-toggle')).toHaveCount(0);
  });
});
