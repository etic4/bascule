// api.js — appels fetch vers le backend Go
const API_BASE = '/api';

/** Injecté par le store auth — retourne le token courant */
let tokenGetter = () => null;

/** Appelé par le store auth pour fournir l'accès au token */
export function setTokenGetter(fn) {
  tokenGetter = fn;
}

// Chemins qui ne doivent PAS déclencher le refresh /api/git/status
// (éviter boucles, éviter refresh inutiles).
const REFRESH_EXCLUDED_PATHS = /^\/(login|logout|setup|me|git\/status|ping)/;

let _gitStatusStore = null;
async function triggerGitStatusRefresh() {
  try {
    if (!_gitStatusStore) {
      const mod = await import('./stores/gitStatus.svelte.js');
      _gitStatusStore = mod.gitStatus;
    }
    _gitStatusStore.refresh({ trackPush: true });
  } catch {
    // noyer toute erreur : le refresh est un nice-to-have, pas bloquant.
  }
}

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
  const token = tokenGetter();
  if (token) {
    headers['Authorization'] = `Bearer ${token}`;
  }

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
    triggerGitStatusRefresh();
    triggerPublishStatusRefresh();
  }

  if (!text) return null;
  return JSON.parse(text);
}

// --- Auth ---

export function login(username, password) {
  return request('POST', '/login', { username, password });
}

export function logout() {
  return request('POST', '/logout');
}

export function getMe() {
  return request('GET', '/me');
}

export function ping() {
  return request('POST', '/ping');
}

// --- Setup ---

export function getSetupStatus() {
  return request('GET', '/setup/status');
}

export function setupFirstUser(username, password) {
  return request('POST', '/setup', { username, password });
}

// --- Password ---

export function changePassword(currentPassword, newPassword) {
  return request('PUT', '/me/password', { current_password: currentPassword, new_password: newPassword });
}

// --- Users (admin) ---

export function listUsers() {
  return request('GET', '/users');
}

export function createUser(username, password, role) {
  return request('POST', '/users', { username, password, role });
}

export function deleteUser(username) {
  return request('DELETE', `/users/${encodeURIComponent(username)}`);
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

  const headers = {};
  const token = tokenGetter();
  if (token) {
    headers['Authorization'] = `Bearer ${token}`;
  }

  const res = await fetch(`${API_BASE}/medias`, {
    method: 'POST',
    headers,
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
  // Upload ne passe pas par request() — on trigger manuellement le refresh.
  triggerGitStatusRefresh();
  return JSON.parse(text);
}

export function deleteMedia(filename) {
  return request('DELETE', `/medias/${encodeURIComponent(filename)}`);
}

export function editMedia(filename, options) {
  return request('POST', `/medias/${encodeURIComponent(filename)}/edit`, options);
}

// --- Activity ---

export function getActivity() {
  return request('GET', '/activity');
}

// --- Snapshots ---

export function getSnapshotStatus() {
  return request('GET', '/snapshots/status');
}

export function listSnapshots(limit) {
  return request('GET', `/snapshots?limit=${limit}`);
}

/** Snapshots où ce fichier a changé. path part de la racine du site (content/…). */
export function listFileSnapshots(path) {
  return request('GET', `/snapshots?path=${encodeURIComponent(path)}`);
}

export function createSnapshot(name = '') {
  return request('POST', '/snapshots', { name });
}

export function getSnapshotChanges(id) {
  return request('GET', `/snapshots/${id}/changes`);
}

/** Lit une page telle qu'elle était, sans la restaurer. */
export function readSnapshotPage(id, path) {
  return request('GET', `/snapshots/${id}/page?path=${encodeURIComponent(path)}`);
}

export function restoreFile(id, path) {
  return request('POST', `/snapshots/${id}/restore-file`, { path });
}

export function restoreSite(id) {
  return request('POST', `/snapshots/${id}/restore-site`);
}

// --- Git status ---

export function getGitStatus() {
  return request('GET', '/git/status');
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
  const headers = { 'Content-Type': 'application/json' };
  const token = tokenGetter();
  if (token) {
    headers['Authorization'] = `Bearer ${token}`;
  }
  const res = await fetch(`${API_BASE}/preview`, {
    method: 'POST',
    headers,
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

export function previewSiteBuild(path, frontMatter, body) {
  return request('POST', '/preview-build', { path, front_matter: frontMatter, body });
}

