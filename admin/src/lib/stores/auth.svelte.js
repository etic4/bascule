/** État d'authentification */
import { login as apiLogin, logout as apiLogout, getMe, getSetupStatus } from '../api.js';

let user = $state(null);       // { username, role } ou null
let anonymous = $state(false); // accès sans compte
let loading = $state(true);    // vérification initiale en cours
let error = $state(null);
let needsSetup = $state(false);

export function getAuthState() {
  return {
    get user() { return user; },
    get loading() { return loading; },
    get error() { return error; },
    get isAuthenticated() { return !!user; },
    get isAdmin() { return user?.role === 'admin'; },
    get needsSetup() { return needsSetup; },
    get hasAccount() { return !!user && !anonymous; },
  };
}

/** Connexion */
export async function login(username, password) {
  error = null;
  try {
    const result = await apiLogin(username, password);
    user = { username: result.username, role: result.role };
  } catch (e) {
    error = typeof e === 'string' ? e : e.message || 'Erreur de connexion';
    throw e;
  }
}

/** Déconnexion */
export async function logout() {
  try {
    await apiLogout();
  } catch (_) {
    // ignorer les erreurs de logout
  }
  user = null;
}

/** Vérifie la session au démarrage */
export async function checkSession() {
  loading = true;
  try {
    const status = await getSetupStatus();
    if (status.setup_required) {
      needsSetup = true;
      loading = false;
      return;
    }
  } catch (_) {
    // si l'endpoint n'existe pas, continuer normalement
  }

  try {
    const me = await getMe();
    user = { username: me.username, role: me.role };
  } catch (_) {
    // pas de session, ou session expirée
  } finally {
    loading = false;
  }
}

/** Appelé après le setup pour basculer vers le login */
export function setupCompleted() {
  needsSetup = false;
}

/** Continuer sans créer d'utilisateur (accès anonyme) */
export function skipAuth() {
  user = { username: 'anonymous', role: 'admin' };
  anonymous = true;
  needsSetup = false;
}

/** Après la création du premier compte, qui ouvre aussi la session */
export function loggedInBySetup(username, role) {
  user = { username, role };
  needsSetup = false;
}
