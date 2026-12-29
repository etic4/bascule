// page.js — Commun à toutes les pages : session, menu utilisateur, snapshots.
import './content.js';
import { showError } from './forms.js';
import { startHeartbeat } from './heartbeat.js';
import { request } from './http.js';

/** `beforeLeaving` est appelé avant de quitter la page ; il rend l'adresse de la connexion. */
export const session = { beforeLeaving: async () => '/admin/login' };
let left = false;

async function leave() {
  if (left) return;
  left = true;
  const login = await session.beforeLeaving();
  await fetch('/admin/logout', { method: 'POST' }).catch(() => {});
  location.href = login;
}

startHeartbeat({ ping: async () => (await fetch('/api/ping', { method: 'POST' })).status, leave });
document.addEventListener('bascule:session-lost', leave); // une requête a été refusée (http.js)

// Pour les dates écrites par le serveur
document.cookie = `bascule_tz=${encodeURIComponent(Intl.DateTimeFormat().resolvedOptions().timeZone)}; path=/; max-age=31536000; samesite=lax`;

// --- Menu utilisateur : ouvert et fermé par le navigateur (popover), placé sous le bouton ---

const userMenu = document.getElementById('user-menu');
userMenu.addEventListener('beforetoggle', () => {
  const { bottom, right } = document.querySelector('.user-menu-btn').getBoundingClientRect();
  userMenu.style.top = `${bottom + 4}px`;
  userMenu.style.right = `${document.documentElement.clientWidth - right}px`;
});

// --- Mot de passe ---

const passwordDialog = document.getElementById('password-dialog');
const passwordForm = passwordDialog.querySelector('form');
const passwordChanged = passwordDialog.querySelector('.success-msg');

passwordForm.addEventListener('submit', async (e) => {
  if (e.defaultPrevented) return; // les deux mots de passe diffèrent
  e.preventDefault();
  try {
    await request('/api/me/password', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(Object.fromEntries(new FormData(passwordForm))),
    });
  } catch (error) {
    return showError(passwordForm, error.status === 422 ? passwordForm.dataset.wrong : error.message);
  } finally {
    delete passwordForm.dataset.sent;
  }
  passwordForm.hidden = true;
  passwordChanged.hidden = false;
  setTimeout(() => passwordDialog.close(), 1500);
});

passwordDialog.addEventListener('close', () => {
  passwordForm.reset();
  passwordForm.hidden = false;
  passwordChanged.hidden = true;
  showError(passwordForm, '');
});

// --- Couleur d'accentuation, montrée pendant qu'on la choisit ---

document.querySelector('.accent-custom input')?.addEventListener('input', (e) => {
  document.documentElement.style.setProperty('--accent', e.target.value);
});

// --- État des snapshots, en bas de la barre latérale ---

const SNAPSHOT_POLL_MS = 30_000;
const MESSAGE_MS = 4000;
let pollTimer;

async function updateSnapshots(url, options) {
  clearTimeout(pollTimer);
  try {
    const response = await fetch(url, options);
    if (response.ok) {
      const before = document.querySelector('.sidebar-snapshot').dataset.last;
      document.querySelector('.sidebar-snapshot').outerHTML = await response.text();
      const { last } = document.querySelector('.sidebar-snapshot').dataset;
      if (last !== before) document.dispatchEvent(new Event('bascule:snapshot'));
    }
    else if (options) throw new Error(response.statusText);
  } finally {
    const message = document.querySelector('.sidebar-snapshot-message');
    pollTimer = setTimeout(refreshSnapshots, message ? MESSAGE_MS : SNAPSHOT_POLL_MS);
  }
}

// Sans réponse, l'ancien état reste affiché.
export const refreshSnapshots = () => updateSnapshots('/admin/snapshot-status').catch(() => {});

document.querySelector('.sidebar').addEventListener('click', async (e) => {
  const button = e.target.closest('.sidebar-snapshot button');
  if (!button) return;
  button.disabled = true;
  try {
    await updateSnapshots('/admin/snapshots', { method: 'POST' });
  } catch {
    button.disabled = false;
    button.insertAdjacentHTML('afterend', '<div class="sidebar-snapshot-message" role="status"></div>');
    button.nextElementSibling.textContent = button.dataset.error;
    pollTimer = setTimeout(refreshSnapshots, MESSAGE_MS);
  }
});

pollTimer = setTimeout(refreshSnapshots, SNAPSHOT_POLL_MS);
