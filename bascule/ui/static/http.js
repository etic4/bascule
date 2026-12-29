// http.js — Envoi d'une modification sans quitter la page.

/** Envoie un formulaire et rend la réponse. Lance une erreur avec le texte du serveur. */
export async function send(url, body) {
  const response = await fetch(url, { method: 'POST', body });
  if (response.status === 401) location.href = '/admin/login';
  const text = await response.text();
  if (!response.ok) throw new Error(text);
  return text;
}
