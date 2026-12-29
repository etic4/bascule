// page-history.js — Dialogue des versions d'un fichier : les lire, en restaurer une.
import { parseMarkdown } from './editor/markdown.js';
import { createReadOnlyEditor } from './editor/setup.js';
import { setError } from './forms.js';
import { postJSON, request } from './http.js';

const dialog = document.getElementById('history-dialog');
const { dataset: texts } = dialog;
const error = dialog.querySelector('.form-error');
const message = dialog.querySelector('.history-empty');
const body = dialog.querySelector('.history-body');
const versions = dialog.querySelector('.history-versions');
const preview = dialog.querySelector('.history-preview');
const restore = dialog.querySelector('form');

let file; // { path, dirty, onRestored }
let selected; // bouton de la version affichée
let view = null;

/**
 * `path` part de la racine du site (content/…). `snapshot` est la version à
 * montrer d'abord, la plus récente par défaut. `dirty` : la page a des
 * modifications non enregistrées, que la restauration ferait perdre.
 */
export async function openHistory({ path, snapshot, dirty = false, onRestored }) {
  file = { path, dirty, onRestored };
  selected = null;
  dialog.querySelector('h2').textContent = texts.title.replace('{path}', path.replace(/^content\//, ''));
  setError(error, '');
  setError(message, texts.loading);
  body.hidden = restore.hidden = true;
  dialog.showModal();
  try {
    versions.innerHTML = await read(`/admin/history/versions?${new URLSearchParams({ path })}`);
  } catch (e) {
    setError(message, '');
    return setError(error, e.message);
  }
  const version = versions.querySelector(`[data-id="${snapshot}"]`) ?? versions.querySelector('[data-id]');
  setError(message, version ? '' : versions.textContent);
  body.hidden = !version;
  if (version) select(version);
}

const read = async (url) => (await request(url)).text();

async function select(version) {
  selected = version;
  for (const button of versions.children) {
    button.classList.toggle('active', button === version);
    button.ariaPressed = String(button === version);
  }
  const { id, confirm, confirmDirty } = version.dataset;
  restore.hidden = !confirm;
  restore.dataset.confirm = file.dirty ? confirmDirty : confirm;

  view?.destroy();
  view = null;
  setError(error, '');
  preview.replaceChildren(Object.assign(message.cloneNode(), { textContent: texts.loading, hidden: false }));
  try {
    const html = await read(`/admin/snapshots/${id}/version?${new URLSearchParams({ path: file.path })}`);
    if (selected !== version) return; // une autre version a été choisie entre-temps
    preview.innerHTML = html;
    const text = preview.querySelector('[data-body]');
    if (text) view = createReadOnlyEditor(text, parseMarkdown(text.dataset.body));
  } catch (e) {
    if (selected !== version) return;
    preview.replaceChildren();
    setError(error, e.message);
  }
}

versions.addEventListener('click', (e) => {
  const version = e.target.closest('[data-id]');
  if (version) select(version);
});

restore.addEventListener('submit', async (e) => {
  if (e.defaultPrevented) return; // la question est posée
  e.preventDefault();
  const button = restore.querySelector('button');
  button.disabled = true;
  setError(error, '');
  try {
    await postJSON(`/api/snapshots/${selected.dataset.id}/restore-file`, { path: file.path });
    file.onRestored();
  } catch (e) {
    setError(error, e.message);
  }
  button.disabled = false;
  delete restore.dataset.sent;
});
