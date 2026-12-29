import { getPublishStatus } from "../api.js";

// 10s : compromis entre réactivité (détecter une publication faite par un
// autre éditeur) et coût (walks sub-ms, cf. bench sur un site de documentation).
const POLL_INTERVAL_MS = 10 * 1000;

let state = $state({
  lastPublishAt: null,   // ISO string ou null si jamais publié
  pendingCount: 0,
  pendingPaths: [],      // [{ path, mod_time }]
  loading: false,
});

let intervalId = null;

async function refresh() {
  state.loading = true;
  try {
    const data = await getPublishStatus();
    if (!data) return;
    state.lastPublishAt = data.last_publish_at || null;
    state.pendingCount = data.pending_count || 0;
    state.pendingPaths = data.pending_paths || [];
  } catch {
    // Silencieux — l'UI conserve l'ancien état.
  } finally {
    state.loading = false;
  }
}

function stop() {
  if (intervalId != null) {
    clearInterval(intervalId);
    intervalId = null;
  }
}

function startPolling() {
  if (intervalId != null) {
    return stop;
  }
  refresh();
  intervalId = setInterval(refresh, POLL_INTERVAL_MS);
  return stop;
}

// Utilitaires pour consommation par l'UI.
function isPending(path) {
  if (!path) return false;
  return state.pendingPaths.some((p) => p.path === path);
}

// Compte les pages en attente dans le sous-arbre d'un nœud de content-tree.
// Pour une section : inclut son propre _index.md + pages + sous-sections (récursif).
// Pour une page : 1 si en attente, 0 sinon.
function pendingCountInSubtree(node) {
  if (!node) return 0;
  if (!node.is_section) {
    return isPending(node.path) ? 1 : 0;
  }
  let count = 0;
  const indexPath = node.path.replace(/\/$/, "") + "/_index.md";
  if (isPending(indexPath)) count += 1;
  for (const child of node.children ?? []) {
    count += pendingCountInSubtree(child);
  }
  return count;
}

export const publishStatus = {
  get lastPublishAt() { return state.lastPublishAt; },
  get pendingCount() { return state.pendingCount; },
  get pendingPaths() { return state.pendingPaths; },
  get loading() { return state.loading; },
  isPending,
  pendingCountInSubtree,
  refresh,
  startPolling,
  stop,
};
