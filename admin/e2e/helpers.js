// helpers.js — Fonctions utilitaires pour les tests E2E
import { test as base, expect } from '@playwright/test';
import { resetTestContent } from './global-setup.js';
import { BASE_URL } from './env.js';

const API = `${BASE_URL}/api`;

// Fixture auto-logout : appelée pour chaque test (auto: true). Après le test,
// récupère le token depuis localStorage et appelle POST /api/logout pour
// libérer la session côté serveur — indispensable avec le verrou de session
// unique (sinon le test suivant se heurte à un 423 au login).
export const test = base.extend({
  autoLogout: [async ({ page }, use) => {
    await use();
    try {
      const token = await page.evaluate(
        () => localStorage.getItem('bascule-token')
      );
      if (token) {
        await fetch(`${API}/logout`, {
          method: 'POST',
          headers: { Authorization: `Bearer ${token}` },
        });
      }
    } catch {
      // page fermée, contexte détruit, ou fetch réseau en vol : on n'a plus
      // rien à nettoyer, silencieux.
    }
    // Le token module-level est désormais invalide — laisse apiLogin se
    // refaire au prochain test s'il en a besoin (ou loginViaUI le repeuple).
    authToken = null;
  }, { auto: true }],
});

export { expect };

/** Réinitialise le contenu test via le filesystem */
export function resetContent() {
  resetTestContent();
}

/** Token de session pour les appels API directs */
let authToken = null;

/** Connecte l'admin via l'API et retourne le token */
export async function apiLogin(username = 'admin', password = 'admin123') {
  const res = await fetch(`${API}/login`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ username, password }),
  });
  if (!res.ok) throw new Error(`API login failed: ${res.status}`);
  const data = await res.json();
  authToken = data.token;
  return data;
}

/** Connecte l'admin via le formulaire de login dans le navigateur */
export async function loginViaUI(page, username = 'admin', password = 'admin123') {
  await page.goto('/');
  await page.waitForSelector('#login-username', { timeout: 5000 });
  await page.fill('#login-username', username);
  await page.fill('#login-password', password);
  await page.click('button[type="submit"]');
  // Attendre que la sidebar se charge (= connecté)
  await waitForSidebar(page);
  // Partager le token UI avec les helpers apiGet/apiPost/apiDelete — le verrou
  // de session unique interdit de créer une deuxième session en parallèle.
  authToken = await page.evaluate(() => localStorage.getItem('bascule-token'));
}

/** Appel API direct (pour setup/vérification dans les tests) */
export async function apiGet(path) {
  if (!authToken) await apiLogin();
  const res = await fetch(`${API}${path}`, {
    headers: { 'Authorization': `Bearer ${authToken}` },
  });
  if (!res.ok) throw new Error(`API GET ${path}: ${res.status}`);
  return res.json();
}

export async function apiPost(path, body) {
  if (!authToken) await apiLogin();
  const res = await fetch(`${API}${path}`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      'Authorization': `Bearer ${authToken}`,
    },
    body: JSON.stringify(body),
  });
  if (!res.ok) throw new Error(`API POST ${path}: ${res.status}`);
  return res.json();
}

export async function apiDelete(path) {
  if (!authToken) await apiLogin();
  const res = await fetch(`${API}${path}`, {
    method: 'DELETE',
    headers: { 'Authorization': `Bearer ${authToken}` },
  });
  if (!res.ok) throw new Error(`API DELETE ${path}: ${res.status}`);
  return res.json();
}

/** Attend que la sidebar soit chargée et déplie l'arbre de contenu.
 *  L'arbre de contenu est collapsé par défaut (depuis d59a51f). Le helper
 *  le déplie explicitement pour que les tests qui s'appuient sur
 *  `.sidebar-section` voient les sections. */
export async function waitForSidebar(page) {
  await page.waitForSelector('.sidebar', { timeout: 5000 });
  if ((await page.locator('.sidebar-section').count()) === 0) {
    // Cible le bouton "Contenu" (deuxième .sidebar-nav-item) pour déplier l'arbre.
    await page.locator('.sidebar-nav-item').nth(1).click();
  }
  await page.waitForSelector('.sidebar-section', { timeout: 5000 });
}

/** Clique sur une section dans la sidebar */
export async function clickSection(page, sectionTitle) {
  await page.click(`.sidebar-section-title:has-text("${sectionTitle}")`);
}

/** Clique sur une page dans la sidebar */
export async function clickPage(page, pageTitle) {
  await page.click(`.sidebar-page:has-text("${pageTitle}")`);
}

/** Attend que l'éditeur ProseMirror soit prêt */
export async function waitForEditor(page) {
  await page.waitForSelector('.ProseMirror', { timeout: 5000 });
}

/** Récupère le texte du front matter (champ titre) */
export async function getFrontMatterTitle(page) {
  return page.inputValue('.frontmatter-form input[type="text"]');
}

/** Attend un message dans la barre de statut */
export async function waitForStatus(page, text) {
  await page.waitForSelector(`.status-bar:has-text("${text}")`, { timeout: 5000 });
}

/** Clique sur le "+" d'une section et choisit une action dans le menu contextuel */
export async function addContent(page, sectionTitle, action) {
  const section = page.locator(`.sidebar-section-title:has-text("${sectionTitle}")`);
  await section.locator('.sidebar-section-add').click();
  await page.locator('.sidebar-context-menu').waitFor({ state: 'visible' });
  await page.locator(`.sidebar-context-menu button:has-text("${action}")`).click();
}

/** Remplit le dialogue de création de contenu (titre → slug auto-généré) */
export async function fillNewContentDialog(page, title) {
  const dialog = page.locator('.dialog');
  await dialog.locator('input[type="text"]').first().fill(title);
  await dialog.locator('button:has-text("Créer")').click();
  await expect(page.locator('.dialog-overlay')).toHaveCount(0);
}
