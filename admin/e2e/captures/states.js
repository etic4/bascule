// states.js — Écrans et états à capturer. Chaque état part de l'accueil de l'administration.
import { expect } from '@playwright/test';

const editor = (page) => page.locator('.editor-column .ProseMirror');
const tool = (page, title) => page.locator(`.toolbar:not(.toolbar-measure) button[title^="${title}"]`);

export async function login(page) {
  await page.fill('#login-username', 'admin');
  await page.fill('#login-password', 'admin123');
  await page.click('button[type="submit"]');
  await expect(page.locator('.user-menu-btn')).toBeVisible();
}

async function openSidebar(page) {
  if ((await page.locator('.sidebar-toggle').isVisible()) && page.viewportSize().width <= 768) {
    await page.locator('.sidebar-toggle').click();
    await expect(page.locator('.sidebar-overlay')).toBeVisible();
  }
}

// Par numéro d'ordre ou par icône plutôt que par libellé, pour marcher aussi en anglais.
const ADMIN = { activity: /Activité|activity/i, history: /Historique|History/, medias: /Médias|Media/, users: /Utilisateurs|Users/, preferences: /Préférences|Preferences/ };

async function admin(page, name) {
  await openSidebar(page);
  await page.locator('.sidebar-sub-item', { hasText: ADMIN[name] }).click();
  await expect(page.locator('.admin-page-title')).toBeVisible();
}

export async function tree(page) {
  await openSidebar(page);
  if (!(await page.locator('.sidebar-section').count())) await page.locator('.sidebar-nav-item').nth(1).click();
  await expect(page.locator('.sidebar-section').first()).toBeVisible();
}

export async function open(page, section, title) {
  await tree(page);
  await page.locator('.sidebar-section-title', { hasText: section }).click();
  if (title) {
    await expect(page.locator('.frontmatter-form')).toBeVisible();
    await openSidebar(page);
    await page.locator('.sidebar-page', { hasText: title }).click();
    await expect(page.locator('.frontmatter-form input[type="text"]')).toHaveValue(title);
  }
  await expect(editor(page)).toBeVisible();
}

const semis = (page) => open(page, 'Journal', 'Semis de printemps');
const type = async (page, text) => { await editor(page).click({ position: { x: 5, y: 5 } }); await page.keyboard.type(text); };
const media = (page, name) => page.locator('.media-item', { hasText: name });

async function image(page) {
  await semis(page);
  await editor(page).locator('img.pm-image').click();
  await expect(page.locator('.pm-image-edit-btn')).toBeVisible();
}

async function callout(page) {
  await semis(page);
  await editor(page).locator('.callout').hover();
  await page.locator('.pm-callout-edit-btn').click();
  await expect(page.locator('.callout-editor-dialog')).toBeVisible();
}

async function linkDialog(page, mode) {
  await semis(page);
  await editor(page).locator('strong').first().dblclick();
  await tool(page, 'Lien').click();
  if (mode) await page.locator('.link-mode-btn').nth(mode).click();
}

async function snapshot(page) {
  await admin(page, 'history');
  await expect(page.locator('.snapshot-entry').first()).toBeVisible();
}

/** Activité et snapshots à montrer. */
export async function seed(page) {
  await open(page, 'Journal', 'Première récolte');
  await type(page, 'Mise à jour. ');
  await page.keyboard.press('Control+s');
  await expect(page.locator('.status-text')).toBeVisible();
  if (!(await page.locator('.sidebar-snapshot').count())) return; // margo
  await page.locator('.sidebar-snapshot button').click();
  await expect(page.locator('.sidebar-snapshot-message')).toBeVisible();
}

export const MAIN = {
  'tableau-de-bord': async () => {},
  'medias': async (p) => { await admin(p, 'medias'); await expect(p.locator('.media-item')).toHaveCount(4); },
  'preferences': (p) => admin(p, 'preferences'),
  'editeur': semis,
  'reglages-page': async (p) => { await semis(p); await p.locator('.btn-preferences').click(); },
};

export const HISTORY = {
  'historique': snapshot,
  'historique-page': async (p) => { await semis(p); await p.getByTestId('history-btn').click(); await expect(p.locator('.history-version-date').first()).toBeVisible(); },
};

export const ADMIN_PAGES = {
  ...MAIN,
  'activite': async (p) => { await admin(p, 'activity'); await expect(p.locator('.activity-entry').first()).toBeVisible(); },
  'utilisateurs': async (p) => { await admin(p, 'users'); await expect(p.locator('.user-row')).toBeVisible(); },
  'menu-utilisateur': (p) => p.locator('.user-menu-btn').click(),
  'mot-de-passe': async (p) => { await p.locator('.user-menu-btn').click(); await p.locator('.user-dropdown button').first().click(); },
  'medias-recherche-vide': async (p) => { await admin(p, 'medias'); await p.locator('.medias-search').fill('zzz'); },
  'medias-apercu': async (p) => { await admin(p, 'medias'); await media(p, 'potager').locator('.media-thumb-btn').click(); },
  'retouche-image': async (p) => { await admin(p, 'medias'); await media(p, 'potager').getByTitle('Modifier').click(); },
  'recadrage': async (p) => { await admin(p, 'medias'); await media(p, 'potager').getByTitle('Modifier').click(); await p.locator('.image-editor-dialog').getByTitle('Recadrer').click(); },
  ...HISTORY,
  'historique-details': async (p) => { await snapshot(p); await p.locator('.snapshot-entry button').first().click(); },
  'historique-restaurer-site': async (p) => { await snapshot(p); await p.getByRole('button', { name: 'Restaurer le site' }).first().click(); },
};

export const EDITOR = {
  'arborescence': async (p) => { await open(p, 'Informations'); await p.locator('.sidebar-subsection-title').first().click(); await expect(p.locator('.sidebar-subsection-page')).toBeVisible(); },
  'menu-ajouter': async (p) => { await tree(p); await p.locator('.sidebar-section-title', { hasText: 'Journal' }).locator('.sidebar-section-add').click(); await expect(p.locator('.sidebar-context-menu')).toBeVisible(); },
  'nouvelle-page': async (p) => {
    await EDITOR['menu-ajouter'](p);
    await p.locator('.sidebar-context-menu button').first().click();
    await p.locator('.dialog input[type="text"]').first().fill('Semis');
    await expect(p.locator('.dialog .form-error')).toBeVisible();
  },
  'editeur-bas-de-page': async (p) => { await semis(p); await editor(p).locator('hr').scrollIntoViewIfNeeded(); },
  'tags-suggestions': async (p) => { await semis(p); await p.locator('.btn-preferences').click(); await p.locator('.tag-input').click(); },
  'surligneur': async (p) => { await semis(p); await tool(p, 'Surligner').click(); },
  'lien-externe': (p) => linkDialog(p),
  'lien-interne': async (p) => { await linkDialog(p, 1); await p.locator('.link-section-item').first().click(); },
  'lien-ancre': (p) => linkDialog(p, 2),
  'info-bulle-lien': async (p) => { await semis(p); await editor(p).locator('a').click(); await expect(p.locator('.link-tooltip')).toBeVisible(); },
  'encadre': callout,
  'encadre-degrade': async (p) => { await callout(p); await p.locator('.callout-toggle input').check(); await p.locator('.callout-gradient-controls').scrollIntoViewIfNeeded(); },
  'image-selectionnee': image,
  'image-affichage': async (p) => { await image(p); await p.locator('.pm-image-edit-btn').click(); await expect(p.locator('.image-editor-dialog')).toBeVisible(); },
  'choisir-image': async (p) => { await semis(p); await tool(p, 'Image').click(); await p.locator('.media-picker-item').first().click(); },
  'apercu': async (p) => { await semis(p); await p.locator('.status-bar .btn').first().click(); await expect(p.frameLocator('iframe').locator('h1')).toBeVisible(); },
  'modifications-non-enregistrees': async (p) => { await semis(p); await type(p, 'x'); await p.locator('.sidebar-page', { hasText: 'récolte' }).click(); await expect(p.locator('.confirm-dialog')).toBeVisible(); },
  'publier-sans-enregistrer': async (p) => { await semis(p); await type(p, 'x'); await p.getByTestId('publish-btn').click(); await expect(p.locator('.confirm-dialog')).toBeVisible(); },
  'supprimer-page': async (p) => { await semis(p); await p.locator('.frontmatter-form .btn-icon-danger').click(); await expect(p.locator('.confirm-dialog')).toBeVisible(); },
  'contenu-lie': async (p) => { await open(p, 'Informations', 'Accès'); await expect(editor(p)).toContainText('radis'); },
  'brouillon': (p) => open(p, 'Journal', 'Idées pour l’automne'),
};

export const MOBILE = {
  ...MAIN,
  ...HISTORY,
  'barre-laterale': tree,
  'barre-outils': async (p) => { await semis(p); await p.locator('.toolbar-compact .toolbar-menu-trigger').nth(1).click(); },
};

export const LOGGED_OUT = {
  'connexion': async () => {},
  'connexion-refusee': async (p) => { await p.fill('#login-username', 'admin'); await p.fill('#login-password', 'faux'); await p.click('button[type="submit"]'); await expect(p.locator('.login-error')).toBeVisible(); },
};

export const NO_ACCOUNT = {
  'bienvenue': async (p) => { await expect(p.locator('.welcome-actions')).toBeVisible(); },
  'premier-compte': async (p) => { await p.locator('.welcome-actions button').first().click(); await expect(p.locator('#setup-username')).toBeVisible(); },
};
