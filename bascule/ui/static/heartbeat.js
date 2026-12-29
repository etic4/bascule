// heartbeat.js — Garde la session ouverte, et la ferme après une longue inactivité.

// Assez court pour libérer la session dans les 5 minutes (délai du serveur) après
// la fermeture du navigateur, assez long pour rester régulier dans un onglet en
// arrière-plan, que le navigateur ralentit.
export const HEARTBEAT_MS = 60_000;

// Inactivité avant déconnexion, mesurée à l'horloge.
export const IDLE_LIMIT_MS = 60 * 60_000;

const ACTIVITY_KEY = 'bascule-activity';
const ACTIVITY_EVENTS = ['mousemove', 'keydown', 'click', 'scroll', 'touchstart'];

/**
 * Démarre les battements. `ping` retourne le statut HTTP de la réponse, `leave`
 * ferme la session et quitte la page. L'activité est partagée entre les onglets
 * par `storage` : travailler dans l'un ne laisse pas l'autre fermer la session.
 */
export function startHeartbeat({ ping, leave, target = window, storage = localStorage }) {
  let lastActivity = Date.now();
  const share = () => storage.setItem(ACTIVITY_KEY, String(lastActivity));
  const bump = () => {
    const resumed = Date.now() - lastActivity > HEARTBEAT_MS;
    lastActivity = Date.now();
    if (resumed) share(); // sans attendre : un autre onglet allait peut-être fermer la session
  };

  async function beat() {
    lastActivity = Math.max(lastActivity, Number(storage.getItem(ACTIVITY_KEY)));
    share();
    if (Date.now() - lastActivity > IDLE_LIMIT_MS) return leave();
    // Une panne passagère est ignorée : la session expirera d'elle-même.
    const status = await ping().catch(() => 0);
    if (status === 401) return leave();
    setTimeout(beat, HEARTBEAT_MS);
  }

  for (const name of ACTIVITY_EVENTS) target.addEventListener(name, bump, { passive: true });
  setTimeout(beat, HEARTBEAT_MS);
}
