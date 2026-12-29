import { ping } from "../api.js";
import { logout } from "./auth.svelte.js";
import { autoSaveIfDirty } from "./editor.svelte.js";

// Cadence du heartbeat. 60s est :
//   - assez court pour libérer la session ≤ TTL serveur (5 min) après fermeture
//   - assez long pour rester régulier sous le throttling Chrome des tabs en
//     arrière-plan (≈1 tick/min).
const HEARTBEAT_MS = 60_000;

// Inactivité GUI maximale avant auto-déconnexion (60 min, horloge réelle).
// Mesurée via Date.now() - lastActivity : indépendant du throttling timer.
const IDLE_LIMIT_MS = 60 * 60_000;

const ACTIVITY_EVENTS = [
  "mousemove",
  "keydown",
  "click",
  "scroll",
  "touchstart",
];

let intervalId = null;
let lastActivity = 0;

function bumpActivity() {
  lastActivity = Date.now();
}

async function tick() {
  if (Date.now() - lastActivity > IDLE_LIMIT_MS) {
    stopHeartbeat();
    await autoSaveIfDirty();
    await logout();
    return;
  }
  try {
    await ping();
  } catch (e) {
    if (e?.status === 401) {
      stopHeartbeat();
      await logout();
    }
    // Autres erreurs (réseau, 5xx) : swallow. La TTL serveur expirera
    // si les pings ne repartent pas — le prochain appel API donnera 401.
  }
}

export function startHeartbeat() {
  if (intervalId != null) return;
  lastActivity = Date.now();
  for (const evt of ACTIVITY_EVENTS) {
    window.addEventListener(evt, bumpActivity, { passive: true });
  }
  intervalId = setInterval(tick, HEARTBEAT_MS);
}

export function stopHeartbeat() {
  if (intervalId != null) {
    clearInterval(intervalId);
    intervalId = null;
  }
  for (const evt of ACTIVITY_EVENTS) {
    window.removeEventListener(evt, bumpActivity);
  }
}

// Exposé pour les tests uniquement.
export const __test = {
  get lastActivity() { return lastActivity; },
  setLastActivity(v) { lastActivity = v; },
  get isRunning() { return intervalId != null; },
  HEARTBEAT_MS,
  IDLE_LIMIT_MS,
};
