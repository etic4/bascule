// page.js — Commun à toutes les pages : session, menu utilisateur, snapshots.
import { startHeartbeat } from './heartbeat.js';

startHeartbeat({
  ping: async () => (await fetch('/api/ping', { method: 'POST' })).status,
  leave: async () => {
    await fetch('/admin/logout', { method: 'POST' }).catch(() => {});
    location.href = '/';
  },
});

// Pour les dates écrites par le serveur
document.cookie = `bascule_tz=${encodeURIComponent(Intl.DateTimeFormat().resolvedOptions().timeZone)}; path=/; max-age=31536000; samesite=lax`;

// --- Menu utilisateur : ouvert et fermé par le navigateur (popover), placé sous le bouton ---

const userMenu = document.getElementById('user-menu');
userMenu.addEventListener('beforetoggle', () => {
  const { bottom, right } = document.querySelector('.user-menu-btn').getBoundingClientRect();
  userMenu.style.top = `${bottom + 4}px`;
  userMenu.style.right = `${document.documentElement.clientWidth - right}px`;
});

// --- État des snapshots, en bas de la barre latérale ---

const SNAPSHOT_POLL_MS = 30_000;
const MESSAGE_MS = 4000;
let pollTimer;

async function updateSnapshots(url, options) {
  clearTimeout(pollTimer);
  try {
    const response = await fetch(url, options);
    if (response.ok) document.querySelector('.sidebar-snapshot').outerHTML = await response.text();
    else if (options) throw new Error(response.statusText);
  } finally {
    const message = document.querySelector('.sidebar-snapshot-message');
    pollTimer = setTimeout(refreshSnapshots, message ? MESSAGE_MS : SNAPSHOT_POLL_MS);
  }
}

// Sans réponse, l'ancien état reste affiché.
const refreshSnapshots = () => updateSnapshots('/admin/snapshot-status').catch(() => {});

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
