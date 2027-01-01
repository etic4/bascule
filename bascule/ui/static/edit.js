// edit.js — Page de l'éditeur : le fichier ouvert, son enregistrement, et ce qui
// évite de perdre du texte.
import { editCallout } from './callout-dialog.js';
import { anchorSyncPlugin } from './editor/anchor-sync-plugin.js';
import { parseMarkdown, serializeMarkdown } from './editor/markdown.js';
import { createEditor, createReadOnlyEditor, insertCallout, insertImage, linkPlugin, updateImageNode } from './editor/setup.js';
import { postJSON, request } from './http.js';
import { editImage } from './image-editor.js';
import { editLink, showLinkTooltip } from './links.js';
import { pickImage } from './media-picker.js';
import { setupFields } from './page-fields.js';
import { openHistory } from './page-history.js';
import { session } from './page.js';
import { setupPreview } from './preview.js';
import { beforePublishing, pageSaved, showStatus, texts } from './status-bar.js';
import { setupToolbar } from './toolbar.js';
import { Selection } from './vendor/prosemirror.js';

const DRAFT_KEY = 'bascule-draft'; // texte gardé pendant une reconnexion, propre à l'onglet

const { path } = document.getElementById('edit').dataset;
const element = (id) => document.getElementById(id);
const saveButton = document.querySelector('.btn-save');
const reloadButton = document.querySelector('.btn-reload');

// --- Le fichier ouvert ---

const file = JSON.parse(element('page-file').textContent);
let { front_matter: frontMatter, body, hash } = file;
let saved = { frontMatter: JSON.stringify(frontMatter), body }; // dans le fichier
let saving = null; // enregistrement en cours
let leaving = false; // on quitte la page exprès

const draft = JSON.parse(sessionStorage.getItem(DRAFT_KEY));
if (draft?.path === path) {
  ({ frontMatter, body, hash } = draft);
  sessionStorage.removeItem(DRAFT_KEY);
}

const isDirty = () => body !== saved.body || JSON.stringify(frontMatter) !== saved.frontMatter;

function changed() {
  saveButton.disabled = !!saving || !isDirty();
  preview.update();
}

function setFrontMatter(fields) {
  const before = frontMatter.content_source;
  frontMatter = fields;
  if (fields.content_source !== before) showText();
  changed();
}

const preview = setupPreview(element('preview-toggle'), document.querySelector('.preview-panel'),
  () => ({ path, front_matter: frontMatter, markdown: body }));
const fieldsAreFilled = setupFields({ get: () => frontMatter, set: setFrontMatter });

// --- Le texte : l'éditeur, ou le texte d'une autre page si celle-ci y est liée ---

let view = null;
let sourceView = null;

const updateToolbar = setupToolbar(() => view, {
  link: () => editLink(view),
  image: async () => {
    const image = await pickImage();
    if (image) insertImage(view, image.src, image.alt);
  },
});

function openEditor() {
  // L'éditeur réécrit le Markdown à sa façon : ce n'est pas une modification.
  const rewrite = (markdown) => serializeMarkdown(parseMarkdown(markdown));
  saved.body = rewrite(saved.body);
  const doc = parseMarkdown(body);
  body = serializeMarkdown(doc);

  view = createEditor(element('editor').firstElementChild, doc, (state) => {
    body = serializeMarkdown(state.doc);
    changed();
  }, updateToolbar, [linkPlugin((link) => showLinkTooltip(view, link)), anchorSyncPlugin()], {
    onImageEdit: changeImage,
    onCalloutEdit: changeCallout,
    blockLabels: Object.fromEntries([...document.querySelectorAll('#toolbar [data-style]')].map((b) => [b.dataset.style, b.textContent])),
  });
  view.focus();
  view.dispatch(view.state.tr.setSelection(Selection.atStart(view.state.doc)));
}

function showText() {
  const { content_source: source } = frontMatter;
  view?.destroy();
  sourceView?.destroy();
  view = sourceView = null;
  for (const id of ['editor', 'toolbar', 'toolbar-compact']) element(id).classList.toggle('source-shown', !!source);
  element('source-notice').hidden = element('source-banner').hidden = !source;
  element('source').hidden = element('source-empty').hidden = true;
  if (source) showSource(source);
  else openEditor();
}

async function showSource(name) {
  const banner = element('source-banner');
  const label = banner.querySelector('span');
  const link = banner.querySelector('a');
  label.textContent = banner.dataset.text.replace('{source}', name);
  link.removeAttribute('href');
  const response = await request(`/admin/edit/source?of=${encodeURIComponent(name)}`).catch(() => null);
  if (!response || frontMatter.content_source !== name) return; // page disparue, ou autre choix entre-temps
  const source = await response.json();
  label.textContent = banner.dataset.text.replace('{source}', source.title);
  link.href = source.url;
  element('source').hidden = !source.body;
  element('source-empty').hidden = !!source.body;
  if (source.body) sourceView = createReadOnlyEditor(element('source'), parseMarkdown(source.body));
}

async function changeImage({ src, pos, attrs }) {
  const image = new Image();
  image.src = src;
  const size = await image.decode().then(
    () => ({ width: image.naturalWidth, height: image.naturalHeight }),
    () => ({ width: 800, height: 600 }),
  );
  const changes = await editImage({ name: src.replace(/^\/medias\//, ''), src, ...size }, attrs);
  if (!changes) return;
  updateImageNode(view, pos, changes.name
    ? { src: `/medias/${changes.name}`, width: null, cssFilter: null, cssTransform: null }
    : changes);
}

async function changeCallout({ pos, attrs }) {
  const changes = await editCallout(attrs);
  const node = view.state.doc.nodeAt(pos);
  if (!changes || node?.type.name !== 'callout') return;
  if (changes.remove) {
    // Dans un encadré, insertCallout le retire.
    view.dispatch(view.state.tr.setSelection(Selection.near(view.state.doc.resolve(pos + 1))));
    insertCallout(view);
  } else {
    view.dispatch(view.state.tr.setNodeMarkup(pos, null, { ...node.attrs, ...changes }));
  }
}

// --- Enregistrer ---

/** Enregistre et rend true si c'est fait. Avec `incomplete`, même s'il manque un champ obligatoire. */
async function save({ incomplete = false } = {}) {
  if (!incomplete && !fieldsAreFilled()) return false;
  if (saving) {
    await saving;
    if (!isDirty()) return true; // rien n'a été écrit entre-temps
  }
  saving ??= writeFile().finally(() => {
    saving = null;
    changed();
  });
  changed();
  return saving;
}

async function writeFile() {
  reloadButton.hidden = true;
  const written = { frontMatter: JSON.stringify(frontMatter), body };
  try {
    const response = await postJSON('/api/content/write', { path, front_matter: frontMatter, body, expected_hash: hash });
    hash = (await response.json()).hash;
    saved = written;
    pageSaved();
    return true;
  } catch (e) {
    const conflict = e.status === 409;
    showStatus(conflict ? texts.conflict : texts.saveError.replace('{msg}', e.message), { error: true });
    reloadButton.hidden = !conflict;
    return false;
  }
}

saveButton.addEventListener('click', () => save());
document.addEventListener('keydown', (e) => {
  if (!(e.ctrlKey || e.metaKey) || e.key !== 's') return;
  e.preventDefault();
  save();
});

reloadButton.addEventListener('click', () => {
  leaving = true;
  location.reload();
});

element('delete-page').addEventListener('submit', async (e) => {
  if (e.defaultPrevented) return; // la question est posée
  e.preventDefault();
  delete e.target.dataset.sent;
  try {
    await request(`/api/content/${e.target.dataset.target.split('/').map(encodeURIComponent).join('/')}`, { method: 'DELETE' });
    goTo('/admin/edit?ok=deleted');
  } catch (error) {
    showStatus(texts.deleteError.replace('{msg}', error.message), { error: true });
  }
});

// --- Versions précédentes ---

element('history-toggle').addEventListener('click', () => {
  openHistory({
    path: `content/${path}`,
    dirty: isDirty(),
    onRestored: () => goTo(`/admin/edit?path=${encodeURIComponent(path)}&ok=page_restored`),
  });
});

// --- Ne rien perdre en quittant la page ---

function goTo(url) {
  leaving = true;
  location.href = url;
}

/** Ouvre un dialogue et rend le data-choice du bouton choisi, ou ''. */
function ask(id) {
  const dialog = element(id);
  dialog.returnValue = '';
  dialog.onclick = (e) => {
    const button = e.target.closest('[data-choice]');
    if (button) dialog.close(button.dataset.choice);
  };
  dialog.showModal();
  return new Promise((resolve) => { dialog.onclose = () => resolve(dialog.returnValue); });
}

document.addEventListener('click', async (e) => {
  const link = e.target.closest('a[href]');
  if (!link || link.target || e.ctrlKey || e.metaKey || e.shiftKey || !isDirty()) return;
  if (e.defaultPrevented || link.closest('[contenteditable="true"]')) return;
  e.preventDefault();
  const { href } = link;
  const choice = await ask('leave-dialog');
  if (choice === 'discard' || choice === 'save' && await save()) goTo(href);
});

window.addEventListener('beforeunload', (e) => {
  if (isDirty() && !leaving) e.preventDefault();
});

beforePublishing(async () => !isDirty() || await ask('publish-dialog') === 'save' && await save());

// Session fermée : ce qui n'a pas pu être enregistré est rendu après la connexion.
session.beforeLeaving = async () => {
  if (isDirty() && !(await save({ incomplete: true }))) {
    sessionStorage.setItem(DRAFT_KEY, JSON.stringify({ path, frontMatter, body, hash }));
  }
  leaving = true;
  return `/admin/login?edit=${encodeURIComponent(path)}`;
};

showText();
changed();
