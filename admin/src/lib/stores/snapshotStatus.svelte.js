import { createSnapshot, getSnapshotStatus } from "../api.js";

// Les snapshots automatiques sont pris au plus tôt 2 min après une modification.
const POLL_INTERVAL_MS = 60 * 1000;

let state = $state({
  last: null,          // dernier snapshot, ou null s'il n'y en a pas
  error: "",           // raison de l'échec de la dernière tentative
  errorAt: null,
  unavailable: false,  // l'historique n'a pas pu être ouvert au démarrage
});

let intervalId = null;

async function refresh() {
  try {
    const data = await getSnapshotStatus();
    if (!data) return;
    state.last = data.last || null;
    state.error = data.error || "";
    state.errorAt = data.error_at || null;
    state.unavailable = false;
  } catch (e) {
    // Les autres erreurs sont silencieuses : l'UI conserve l'ancien état.
    if (e?.status === 503) state.unavailable = true;
  }
}

/** Prend un snapshot. Retourne false si rien n'avait changé depuis le dernier. */
async function take(name = "") {
  const previous = state.last?.id;
  try {
    const snap = await createSnapshot(name);
    return snap.id !== previous;
  } finally {
    await refresh();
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

export const snapshotStatus = {
  get last() { return state.last; },
  get error() { return state.error; },
  get errorAt() { return state.errorAt; },
  get unavailable() { return state.unavailable; },
  refresh,
  take,
  startPolling,
  stop,
};
