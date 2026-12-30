// status-bar.js — Barre du haut de l'éditeur : messages, publication et son état.
import { postJSON, request } from './http.js';
import { refreshSnapshots } from './page.js';

const REFRESH_MS = 10_000; // le site a pu être publié ou modifié ailleurs
const MESSAGE_MS = 2000;

const { path } = document.getElementById('edit').dataset;
const status = document.querySelector('.status-text');
export const { dataset: texts } = status;

// --- Messages ---

let messageTimer;

export function showStatus(text, { error = false, duration = 0 } = {}) {
  clearTimeout(messageTimer);
  status.textContent = text;
  status.hidden = !text;
  status.classList.toggle('error', error);
  if (duration) messageTimer = setTimeout(() => showStatus(''), duration);
}

// Message donné par l'adresse (?ok=…) : il ne revient pas au rechargement.
if (new URLSearchParams(location.search).has('ok')) {
  history.replaceState(null, '', path ? `?path=${encodeURIComponent(path)}` : location.pathname);
  if (path) messageTimer = setTimeout(() => showStatus(''), 2 * MESSAGE_MS);
}

/** Message court, après une action réussie. */
export const confirmDone = (text) => showStatus(text, { duration: MESSAGE_MS });

// --- État de la publication, écrit par le serveur : pastilles, compteur, dates ---

const shown = new Map(); // dernier état reçu, pour ne remplacer que ce qui change
let savedAt = '';
let lastRefresh = 0;
let refreshTimer;

export async function refreshState() {
  clearTimeout(refreshTimer);
  const refresh = ++lastRefresh;
  try {
    const response = await request(`/admin/edit/state?${new URLSearchParams({ path, saved: savedAt })}`);
    const page = new DOMParser().parseFromString(await response.text(), 'text/html');
    if (refresh !== lastRefresh || document.querySelector('.dragging')) return;
    for (const part of page.querySelectorAll('[data-live]')) {
      const { live } = part.dataset;
      const current = document.querySelector(live === 'tree' ? '.content-tree' : `[data-live="${live}"]`);
      if (!current || shown.get(live) === part.innerHTML) continue;
      shown.set(live, part.innerHTML);
      current.innerHTML = part.innerHTML;
      if (live === 'tree') document.dispatchEvent(new Event('bascule:tree'));
    }
  } catch {
    // L'ancien état reste affiché.
  } finally {
    if (refresh === lastRefresh) refreshTimer = setTimeout(refreshState, REFRESH_MS);
  }
}
refreshTimer = setTimeout(refreshState, REFRESH_MS);

export function pageSaved() {
  savedAt = Date.now();
  confirmDone(texts.saved);
  refreshState();
}

// --- Publication ---

let mayPublish = async () => true;

/** `check` est appelé avant de publier ; il rend false pour y renoncer. */
export function beforePublishing(check) {
  mayPublish = check;
}

document.getElementById('publish').addEventListener('click', async () => {
  if (!(await mayPublish())) return;
  showStatus(texts.publishing);
  try {
    await postJSON('/api/build', {});
    confirmDone(texts.published);
    refreshSnapshots(); // un snapshot est pris avant de publier
  } catch (e) {
    showStatus(`${texts.publishError} : ${e.message}`, { duration: 3000 });
  }
  refreshState();
  await showProblems();
});

/** Erreurs dans les fichiers du site : elles n'empêchent pas de publier, ou expliquent l'échec. */
async function showProblems() {
  const response = await request('/admin/edit/problems').catch(() => null);
  const list = (await response?.text())?.trim();
  if (!list) return;
  const dialog = document.getElementById('problems-dialog');
  dialog.querySelector('.problems-list').innerHTML = list;
  if (!document.querySelector('dialog[open]')) dialog.showModal();
}
