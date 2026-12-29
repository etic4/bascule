// api.js — appels fetch vers le backend Go
const API_BASE = '/api';

// Chemins qui ne doivent PAS déclencher le refresh /api/publish-status
// (éviter boucles, éviter refresh inutiles).
const REFRESH_EXCLUDED_PATHS = /^\/(me|ping)/;

let _publishStatusStore = null;
async function triggerPublishStatusRefresh() {
  try {
    if (!_publishStatusStore) {
      const mod = await import('./stores/publishStatus.svelte.js');
      _publishStatusStore = mod.publishStatus;
    }
    _publishStatusStore.refresh();
  } catch {
    // noyer toute erreur.
  }
}

async function request(method, path, body) {
  const headers = { 'Content-Type': 'application/json' };
  const opts = { method, headers };
  if (body !== undefined) {
    opts.body = JSON.stringify(body);
  }
  const res = await fetch(`${API_BASE}${path}`, opts);
  const text = await res.text();
  if (!res.ok) {
    let message = text;
    let data = null;
    try {
      data = JSON.parse(text);
      message = data.error || text;
    } catch {}
    // Objet avec toString() pour rétro-compatibilité (les catch existants utilisent e comme string)
    const err = { status: res.status, message, data, toString() { return message; } };
    throw err;
  }

  // Refresh event-driven après toute mutation réussie (hors exclusions).
  if (method !== 'GET' && !REFRESH_EXCLUDED_PATHS.test(path)) {
    triggerPublishStatusRefresh();
  }

  if (!text) return null;
  return JSON.parse(text);
}

// --- Auth ---

/** Lance le message de la page de connexion si elle refuse. */
export async function login(username, password) {
  const res = await fetch('/admin/login', {
    method: 'POST',
    body: new URLSearchParams({ username, password }),
    redirect: 'manual', // connecté : le serveur renvoie vers le tableau de bord
  });
  if (res.type === 'opaqueredirect') return;
  const page = new DOMParser().parseFromString(await res.text(), 'text/html');
  throw page.querySelector('.login-error')?.textContent ?? res.statusText;
}

export function logout() {
  return fetch('/admin/logout', { method: 'POST', redirect: 'manual' });
}

export function getMe() {
  return request('GET', '/me');
}

export function ping() {
  return request('POST', '/ping');
}

// --- Password ---

export function changePassword(currentPassword, newPassword) {
  return request('PUT', '/me/password', { current_password: currentPassword, new_password: newPassword });
}

// --- Site info ---

export function getSiteInfo() {
  return request('GET', '/site-info');
}

// --- Contenu ---

export function listContent() {
  return request('GET', '/content');
}

export function readFile(path) {
  return request('GET', `/content/read?path=${encodeURIComponent(path)}`);
}

export function writeFile(path, frontMatter, body, expectedHash = '') {
  const payload = { path, front_matter: frontMatter, body };
  if (expectedHash) payload.expected_hash = expectedHash;
  return request('POST', '/content/write', payload);
}

export function createSection(slug, title, weight, parent = '') {
  return request('POST', '/content/section', { slug, title, weight, parent });
}

export function createPage(section, slug, title, weight) {
  return request('POST', '/content/page', { section, slug, title, weight });
}

export function checkSlug(section, slug) {
  return request('GET', `/content/check-slug?section=${encodeURIComponent(section)}&slug=${encodeURIComponent(slug)}`);
}

export function deleteContent(path) {
  // Encoder chaque segment du chemin individuellement (préserver les /)
  const encoded = path.split('/').map(encodeURIComponent).join('/');
  return request('DELETE', `/content/${encoded}`);
}

// --- Reorder ---

export async function reorderItems(items) {
  // items: [{path, weight}]
  const results = await Promise.allSettled(
    items.map(async ({ path, weight }) => {
      const file = await readFile(path);
      const updatedFm = { ...file.front_matter, weight };
      return writeFile(path, updatedFm, file.body);
    })
  );
  const failed = results.filter(r => r.status === 'rejected');
  if (failed.length > 0) {
    throw failed[0].reason;
  }
}

// --- Medias ---

export async function listMedias() {
  return request('GET', '/medias');
}

export async function uploadMedia(file) {
  const formData = new FormData();
  formData.append('file', file);

  const res = await fetch(`${API_BASE}/medias`, {
    method: 'POST',
    body: formData,
  });
  const text = await res.text();
  if (!res.ok) {
    try {
      const err = JSON.parse(text);
      throw err.error || text;
    } catch (e) {
      if (typeof e === 'string') throw e;
      throw text;
    }
  }
  return JSON.parse(text);
}

export function deleteMedia(filename) {
  return request('DELETE', `/medias/${encodeURIComponent(filename)}`);
}

export function editMedia(filename, options) {
  return request('POST', `/medias/${encodeURIComponent(filename)}/edit`, options);
}

// --- Snapshots ---

export function getSnapshotStatus() {
  return request('GET', '/snapshots/status');
}

/** Snapshots où ce fichier a changé. path part de la racine du site (content/…). */
export function listFileSnapshots(path) {
  return request('GET', `/snapshots?path=${encodeURIComponent(path)}`);
}

export function createSnapshot(name = '') {
  return request('POST', '/snapshots', { name });
}

/** Lit une page telle qu'elle était, sans la restaurer. */
export function readSnapshotPage(id, path) {
  return request('GET', `/snapshots/${id}/page?path=${encodeURIComponent(path)}`);
}

export function restoreFile(id, path) {
  return request('POST', `/snapshots/${id}/restore-file`, { path });
}

// --- Publish status ---

export function getPublishStatus() {
  return request('GET', '/publish-status');
}

// --- Build ---

export function buildSite() {
  return request('POST', '/build').then(r => r.output);
}

export async function previewPage(path, frontMatter, markdown) {
  const res = await fetch(`${API_BASE}/preview`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ path, front_matter: frontMatter, markdown }),
  });
  if (!res.ok) {
    const text = await res.text();
    try {
      const err = JSON.parse(text);
      throw err.error || text;
    } catch (e) {
      if (typeof e === 'string') throw e;
      throw text;
    }
  }
  return res.text();
}

