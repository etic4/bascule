/** État d'authentification */
import { login as apiLogin, logout as apiLogout, getMe, getSetupStatus, setTokenGetter } from '../api.js';

let user = $state(null);       // { username, role } ou null
let token = $state(null);      // token de session
let loading = $state(true);    // vérification initiale en cours
let error = $state(null);
let needsSetup = $state(false);

const TOKEN_KEY = 'margadmin-token';

// Connecter le getter de token à api.js
setTokenGetter(() => token);

export function getAuthState() {
  return {
    get user() { return user; },
    get token() { return token; },
    get loading() { return loading; },
    get error() { return error; },
    get isAuthenticated() { return !!user; },
    get isAdmin() { return user?.role === 'admin'; },
    get needsSetup() { return needsSetup; },
    get hasToken() { return !!token; },
  };
}

/** Retourne le token courant (utilisé par api.js) */
export function getToken() {
  return token;
}

/** Connexion */
export async function login(username, password) {
  error = null;
  try {
    const result = await apiLogin(username, password);
    token = result.token;
    user = { username: result.username, role: result.role };
    localStorage.setItem(TOKEN_KEY, token);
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
  token = null;
  user = null;
  localStorage.removeItem(TOKEN_KEY);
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

  const savedToken = localStorage.getItem(TOKEN_KEY);
  if (!savedToken) {
    loading = false;
    return;
  }
  token = savedToken;
  try {
    const me = await getMe();
    user = { username: me.username, role: me.role };
  } catch (_) {
    // token invalide/expiré
    token = null;
    localStorage.removeItem(TOKEN_KEY);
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
  needsSetup = false;
}

/** Auto-login avec un token retourné par le setup */
export function loginWithToken(newToken, username, role) {
  token = newToken;
  user = { username, role };
  localStorage.setItem(TOKEN_KEY, token);
  needsSetup = false;
}
