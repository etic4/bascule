/** État d'authentification */
import { login as apiLogin, logout as apiLogout, getMe } from '../api.js';

let user = $state(null);       // { username, role } ou null
let loading = $state(true);    // vérification initiale en cours

export function getAuthState() {
  return {
    get user() { return user; },
    get loading() { return loading; },
    get isAuthenticated() { return !!user; },
    get isAdmin() { return user?.role === 'admin'; },
  };
}

/** Connexion, quand la session a expiré pendant l'édition */
export async function login(username, password) {
  await apiLogin(username, password);
  user = await getMe();
}

/** Ferme la session sans quitter la page : le texte en cours y reste. */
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
    user = await getMe();
  } catch (_) {
    // pas de session, ou session expirée
  } finally {
    loading = false;
  }
}
