// helpers.js — Fonctions utilitaires pour les tests E2E
import fs from 'fs';
import path from 'path';
import { test as base, expect } from '@playwright/test';
import { resetTestContent } from './global-setup.js';
import { BASE_URL, TEST_DIR } from './env.js';
import { pngSize } from './png.js';

const API = `${BASE_URL}/api`;

// Fixture auto-logout : appelée pour chaque test (auto: true). Après le test,
// récupère le cookie de session et appelle POST /admin/logout pour
// libérer la session côté serveur — indispensable avec le verrou de session
// unique (sinon le test suivant se heurte à un 423 au login).
export const test = base.extend({
  autoLogout: [async ({ page }, use) => {
    await use();
    try {
      const cookie = await sessionCookie(page);
      if (cookie) {
        await fetch(`${BASE_URL}/admin/logout`, {
          method: 'POST',
          headers: { Cookie: cookie },
          redirect: 'manual',
        });
      }
    } catch {
      // page fermée, contexte détruit, ou fetch réseau en vol : on n'a plus
      // rien à nettoyer, silencieux.
    }
    // Le cookie module-level est désormais invalide — laisse apiLogin se
    // refaire au prochain test s'il en a besoin (ou loginViaUI le repeuple).
    authCookie = null;
  }, { auto: true }],
});

export { expect };

/** Réinitialise le contenu test via le filesystem */
export function resetContent() {
  resetTestContent();
}

/** Cookie de session (« nom=valeur ») pour les appels API directs */
let authCookie = null;

/** Cookie de session du navigateur, ou null */
export async function sessionCookie(page) {
  const cookies = await page.context().cookies(BASE_URL);
  const cookie = cookies.find((c) => c.name.startsWith('bascule_session'));
  return cookie ? `${cookie.name}=${cookie.value}` : null;
}

/** Connecte l'admin via l'API et garde le cookie de session */
export async function apiLogin(username = 'admin', password = 'admin123') {
  const res = await fetch(`${BASE_URL}/admin/login`, {
    method: 'POST',
    body: new URLSearchParams({ username, password }),
    redirect: 'manual',
  });
  if (res.status !== 303) throw new Error(`API login failed: ${res.status}`);
  authCookie = res.headers.get('set-cookie').split(';')[0];
}

/** Remplit le formulaire de connexion et attend le tableau de bord */
export async function login(page, username = 'admin', password = 'admin123') {
  await page.goto('/');
  await page.waitForSelector('#login-username', { timeout: 5000 });
  await page.fill('#login-username', username);
  await page.fill('#login-password', password);
  await page.getByRole('button', { name: 'Se connecter' }).click();
  await page.waitForSelector('.user-menu-btn', { timeout: 5000 });
  // Partager le cookie du navigateur avec les helpers apiGet/apiPost/apiDelete — le verrou
  // de session unique interdit de créer une deuxième session en parallèle.
  authCookie = await sessionCookie(page);
}

/** Se connecte et déplie l'arbre de contenu */
export async function loginViaUI(page, username, password) {
  await login(page, username, password);
  await waitForSidebar(page);
}

/** Appel API direct (pour setup/vérification dans les tests) */
export async function apiGet(path) {
  if (!authCookie) await apiLogin();
  const res = await fetch(`${API}${path}`, {
    headers: { Cookie: authCookie },
  });
  if (!res.ok) throw new Error(`API GET ${path}: ${res.status}`);
  return res.json();
}

export async function apiPost(path, body) {
  if (!authCookie) await apiLogin();
  const res = await fetch(`${API}${path}`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Cookie: authCookie,
    },
    body: JSON.stringify(body),
  });
  if (!res.ok) throw new Error(`API POST ${path}: ${res.status}`);
  return res.json();
}

/** Crée une page comme le fait la barre latérale */
export async function createPage(section, title) {
  if (!authCookie) await apiLogin();
  const res = await fetch(`${BASE_URL}/admin/content`, {
    method: 'POST',
    headers: { Cookie: authCookie },
    body: new URLSearchParams({ type: 'page', parent: section, title }),
  });
  if (!res.ok) throw new Error(`création de ${title} : ${res.status}`);
}

export async function apiDelete(path) {
  if (!authCookie) await apiLogin();
  const res = await fetch(`${API}${path}`, {
    method: 'DELETE',
    headers: { Cookie: authCookie },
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
  // Bouton "Contenu" (deuxième .sidebar-nav-item). L'arbre reste déplié d'une page à l'autre.
  const content = page.locator('.sidebar-nav-item').nth(1);
  if ((await content.locator('.section-chevron.open').count()) === 0) await content.click();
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

/** Ouvre l'éditeur, encore dans la SPA, sur la page d'accueil du site */
export async function openSpa(page) {
  await page.goto('/?edit=_index.md');
  await waitForSidebar(page);
  await waitForEditor(page);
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
  await page.locator(`.sidebar-context-menu :is(a, button):has-text("${action}")`).click();
}

/** Remplit le dialogue de création de contenu (titre → slug auto-généré) */
export async function fillNewContentDialog(page, title) {
  const dialog = page.locator('.dialog:visible');
  await dialog.locator('input[type="text"]').first().fill(title);
  await dialog.locator('button:has-text("Créer")').click();
  await expect(page.locator('.dialog-overlay:visible')).toHaveCount(0);
}

// --- Fichiers du site ---

/** Lit un fichier du site de test, par exemple content/articles/_index.md */
export function readSiteFile(relPath) {
  return fs.readFileSync(path.join(TEST_DIR, relPath), 'utf8');
}

export function siteFileExists(relPath) {
  return fs.existsSync(path.join(TEST_DIR, relPath));
}

export function writeSiteFile(relPath, content) {
  const file = path.join(TEST_DIR, relPath);
  fs.mkdirSync(path.dirname(file), { recursive: true });
  fs.writeFileSync(file, content);
}

/** Dimensions d'une image PNG du site */
export function sitePngSize(relPath) {
  return pngSize(fs.readFileSync(path.join(TEST_DIR, relPath)));
}

/** Texte d'une page, sans son front matter */
export function readBody(relPath) {
  return readSiteFile(relPath).split('+++').slice(2).join('+++').trim();
}

/** Attend que le texte enregistré d'une page soit celui attendu */
export async function expectBody(relPath, expected) {
  await expect.poll(() => readBody(relPath)).toBe(expected);
}

// --- Parcours ---

/** Ouvre une page de l'administration depuis la barre latérale */
export async function openAdminPage(page, label) {
  await page.locator('.sidebar-sub-item', { hasText: label }).click();
  await expect(page.locator('.admin-page-title')).toContainText(label);
}

/** Ouvre une page du contenu et attend l'éditeur */
export async function openContent(page, sectionTitle, pageTitle) {
  await clickSection(page, sectionTitle);
  if (pageTitle) {
    await clickPage(page, pageTitle);
    await expect(page.locator('.frontmatter-form input[type="text"]')).toHaveValue(pageTitle);
  }
  await waitForEditor(page);
}

export async function save(page) {
  await page.keyboard.press('Control+s');
  await expect(page.locator('.status-text')).toHaveText('Sauvegardé');
}

/** Se déconnecte par le menu utilisateur */
export async function logoutViaUI(page) {
  await page.locator('.user-menu-btn').click();
  await page.locator('.user-dropdown').getByText('Déconnexion').click();
  await expect(page.locator('#login-username')).toBeVisible();
  authCookie = null;
}

/** Place la sélection sur un texte de l'éditeur */
export async function selectText(page, text) {
  await page.locator('.editor-column .ProseMirror').click();
  await page.evaluate((wanted) => {
    const root = document.querySelector('.editor-column .ProseMirror');
    const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
    for (let node = walker.nextNode(); node; node = walker.nextNode()) {
      const start = node.data.indexOf(wanted);
      if (start < 0) continue;
      const range = document.createRange();
      range.setStart(node, start);
      range.setEnd(node, start + wanted.length);
      const selection = window.getSelection();
      selection.removeAllRanges();
      selection.addRange(range);
      return;
    }
    throw new Error(`texte introuvable : ${wanted}`);
  }, text);
  // ProseMirror lit la sélection du navigateur de façon asynchrone.
  await page.waitForTimeout(50);
}

/** Bouton visible de la barre d'outils, par le début de son infobulle */
export function toolbarButton(page, title) {
  return page.locator(`.toolbar:not(.toolbar-measure) button[title^="${title}"]`);
}
