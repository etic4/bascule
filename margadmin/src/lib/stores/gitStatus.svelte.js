import { getGitStatus } from "../api.js";

// Intervalle du polling filet-de-sécurité (5 min).
// Le vrai feedback utilisateur vient du refresh event-driven dans request().
const POLL_INTERVAL_MS = 5 * 60 * 1000;

let state = $state({
  enabled: false,
  hasRemote: false,
  hasUpstream: false,
  lastCommitAt: null,
  lastPushAt: null,
  lastPushError: "",
  lastPushErrorAt: null,
  lastFetchError: "",
  lastFetchErrorAt: null,
  ahead: 0,
  loading: false,
});

const PUSH_POLL_INTERVAL_MS = 2 * 1000;
const PUSH_POLL_WINDOW_MS = 30 * 1000;
const PUSH_POLL_MAX_FOLLOWUPS = 15;

let intervalId = null;
let pushTimerId = null;
let pushGeneration = 0;
let pushFollowupCount = 0;
let pushDeadline = 0;
let latestRequestId = 0;

function shouldFollowPush(data) {
  return !!(
    data &&
    data.enabled &&
    data.hasRemote &&
    data.hasUpstream &&
    (data.ahead || 0) > 0 &&
    !data.lastPushError
  );
}

async function fetchAndApply(trackingGeneration = null) {
  const requestId = ++latestRequestId;
  state.loading = true;
  try {
    const data = await getGitStatus();
    if (!data) return { success: false, data: null };
    if (trackingGeneration !== null && trackingGeneration !== pushGeneration) {
      return { success: false, data: null };
    }
    // A slower response must not overwrite a newer refresh.
    if (requestId === latestRequestId) {
      state.enabled = !!data.enabled;
      state.hasRemote = !!data.hasRemote;
      state.hasUpstream = !!data.hasUpstream;
      state.lastCommitAt = data.lastCommitAt || null;
      state.lastPushAt = data.lastPushAt || null;
      state.lastPushError = data.lastPushError || "";
      state.lastPushErrorAt = data.lastPushErrorAt || null;
      state.lastFetchError = data.lastFetchError || "";
      state.lastFetchErrorAt = data.lastFetchErrorAt || null;
      state.ahead = data.ahead || 0;
    }
    return { success: true, data };
  } catch {
    // Silencieux — l'UI conserve l'ancien état. 401 est géré par le wrapper request().
    return { success: false, data: null };
  } finally {
    if (requestId === latestRequestId) {
      state.loading = false;
    }
  }
}

function schedulePushFollowup(generation) {
  const remainingMs = pushDeadline - Date.now();
  if (
    generation !== pushGeneration ||
    pushTimerId !== null ||
    pushFollowupCount >= PUSH_POLL_MAX_FOLLOWUPS ||
    remainingMs <= 0
  ) {
    return;
  }
  pushTimerId = setTimeout(async () => {
    pushTimerId = null;
    if (generation !== pushGeneration) return;
    pushFollowupCount += 1;
    const result = await fetchAndApply(generation);
    if (generation !== pushGeneration) return;
    if (!result.success || !shouldFollowPush(result.data)) return;
    schedulePushFollowup(generation);
  }, Math.min(PUSH_POLL_INTERVAL_MS, remainingMs));
}

function beginPushTracking() {
  if (pushTimerId !== null) {
    clearTimeout(pushTimerId);
    pushTimerId = null;
  }
  pushGeneration += 1;
  pushFollowupCount = 0;
  pushDeadline = Date.now() + PUSH_POLL_WINDOW_MS;
  return pushGeneration;
}

async function refresh({ trackPush = false } = {}) {
  if (!trackPush) {
    await fetchAndApply();
    return;
  }

  const generation = beginPushTracking();
  // Toujours effectuer le refresh immédiat, puis suivre le push si nécessaire.
  const result = await fetchAndApply(generation);
  if (generation !== pushGeneration) return;
  if (!result.success || !shouldFollowPush(result.data)) return;
  schedulePushFollowup(generation);
}

function stop() {
  if (intervalId != null) {
    clearInterval(intervalId);
    intervalId = null;
  }
  // Invalide aussi les requêtes de suivi déjà en vol.
  beginPushTracking();
}

function startPolling() {
  // Idempotent : plusieurs montages de Sidebar ne doublent pas le polling.
  if (intervalId != null) {
    return stop;
  }
  refresh();
  intervalId = setInterval(refresh, POLL_INTERVAL_MS);
  return stop;
}

export const gitStatus = {
  get enabled() { return state.enabled; },
  get hasRemote() { return state.hasRemote; },
  get hasUpstream() { return state.hasUpstream; },
  get lastCommitAt() { return state.lastCommitAt; },
  get lastPushAt() { return state.lastPushAt; },
  get lastPushError() { return state.lastPushError; },
  get lastPushErrorAt() { return state.lastPushErrorAt; },
  get lastFetchError() { return state.lastFetchError; },
  get lastFetchErrorAt() { return state.lastFetchErrorAt; },
  get ahead() { return state.ahead; },
  get loading() { return state.loading; },
  refresh,
  startPolling,
  stop,
};
