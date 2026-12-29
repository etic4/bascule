// http.js — Échanges avec le serveur sans quitter la page.

/**
 * Envoie une requête et rend la réponse. Lance une erreur avec le texte du
 * serveur et le statut HTTP. Une session fermée est signalée à page.js.
 */
export async function request(url, options) {
  const response = await fetch(url, options).catch(() => {
    throw new Error(document.documentElement.dataset.unreachable);
  });
  if (response.ok) return response;
  if (response.status === 401) document.dispatchEvent(new Event('bascule:session-lost'));
  let text = await response.text();
  if (response.headers.get('Content-Type')?.startsWith('application/json')) text = JSON.parse(text).error;
  throw Object.assign(new Error(text), { status: response.status });
}

/** Envoie un formulaire et rend le texte de la réponse. */
export async function send(url, body) {
  return (await request(url, { method: 'POST', body })).text();
}

/** Envoie des données en JSON. */
export function postJSON(url, data) {
  return request(url, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(data),
  });
}

/** Ajoute un fichier aux médias et rend { name, … }. */
export async function uploadMedia(file) {
  const body = new FormData();
  body.append('file', file);
  return (await request('/api/medias', { method: 'POST', body })).json();
}
