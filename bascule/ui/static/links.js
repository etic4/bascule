// links.js — Liens de l'éditeur : info-bulle et dialogue (templates/editor-dialogs.html).
import { extractHeadings } from './editor/headings.js';
import { getLinkAtCursor, insertLink, removeLink } from './editor/setup.js';
import { request } from './http.js';
import { TextSelection } from './vendor/prosemirror.js';

// --- Info-bulle d'un lien sur lequel on clique ---

const TOOLTIP_WIDTH = 290;
const SHOWN_URL = 40;
const tooltip = document.querySelector('.link-tooltip');

export function showLinkTooltip(view, { href, title, from, to, coords }) {
  const url = tooltip.querySelector('a');
  url.href = url.title = href;
  url.textContent = href.length > SHOWN_URL ? `${href.slice(0, SHOWN_URL - 3)}…` : href;
  tooltip.style.top = `${coords.top + 4}px`;
  tooltip.style.left = `${Math.max(4, Math.min(coords.left, window.innerWidth - TOOLTIP_WIDTH))}px`;
  tooltip.hidden = false;

  tooltip.querySelector('[data-edit]').onclick = () => {
    hideTooltip();
    // Le lien entier est sélectionné, pour être remplacé.
    view.dispatch(view.state.tr.setSelection(TextSelection.create(view.state.doc, from, to)));
    openDialog(view, { href, title, text: view.state.doc.textBetween(from, to) });
  };
  tooltip.querySelector('[data-remove]').onclick = () => {
    hideTooltip();
    removeLink(view, from, to);
  };
}

const hideTooltip = () => { tooltip.hidden = true; };

document.addEventListener('mousedown', (e) => {
  if (!tooltip.contains(e.target)) hideTooltip();
});
document.addEventListener('keydown', (e) => {
  if (e.key === 'Escape') hideTooltip();
});

// --- Dialogue : adresse, page du site ou titre de la page ---

const dialog = document.getElementById('link-dialog');
const form = dialog.querySelector('form');
const submit = form.querySelector('[type="submit"]');
const { href, title, text } = form.elements;
const panel = (name) => form.querySelector(`[data-panel="${name}"]`);
const pages = panel('internal').querySelector('.link-page-list');
const headings = panel('anchor').querySelector('.link-page-list');

let editor; // vue ProseMirror
let mode;
let targets; // choix fait dans chaque liste

/** Ajoute un lien à la sélection, ou modifie celui où est le curseur. */
export function editLink(view) {
  const { doc, selection } = view.state;
  const link = getLinkAtCursor(view);
  openDialog(view, {
    href: link?.href ?? '',
    title: link?.title ?? '',
    text: link ? doc.textBetween(link.from, link.to) : doc.textBetween(selection.from, selection.to),
  });
}

function openDialog(view, link) {
  editor = view;
  const kind = link.href.startsWith('#') ? 'anchor' : link.href.startsWith('@/') ? 'internal' : 'external';
  targets = { internal: '', anchor: '' };
  href.value = '';
  if (kind === 'external') href.value = link.href;
  else targets[kind] = link.href;
  title.value = link.title;
  text.value = link.text;
  listHeadings();
  listPages();
  dialog.showModal();
  setMode(kind);
}

function setMode(name) {
  mode = name;
  for (const button of form.querySelectorAll('[data-mode]')) button.classList.toggle('active', button.dataset.mode === mode);
  for (const box of form.querySelectorAll('[data-panel]')) box.hidden = box.dataset.panel !== mode;
  if (mode === 'external') href.focus();
  update();
}

const target = () => (mode === 'external' ? href.value : targets[mode]);

function update() {
  submit.disabled = !target();
  for (const [list, chosen] of [[pages, targets.internal], [headings, targets.anchor]]) {
    for (const item of list.querySelectorAll('[data-target]')) item.classList.toggle('selected', item.dataset.target === chosen);
  }
}

function listHeadings() {
  const template = panel('anchor').querySelector('template').content.firstElementChild;
  headings.replaceChildren(...extractHeadings(editor.state.doc).map(({ level, text, slug }) => {
    const item = template.cloneNode(true);
    item.dataset.target = `#${slug}`;
    item.style.paddingLeft = `${12 + (level - 2) * 20}px`;
    item.querySelector('.anchor-level').textContent = `H${level}`;
    item.querySelector('.anchor-text').textContent = text;
    item.querySelector('.anchor-slug').textContent = `#${slug}`;
    return item;
  }));
  if (headings.children.length) return;
  const empty = document.createElement('div');
  empty.className = 'link-page-item link-anchor-empty';
  empty.textContent = headings.dataset.empty;
  headings.append(empty);
}

async function listPages() {
  const response = await request('/admin/edit/links').catch(() => null);
  if (!response) return; // l'ancienne liste reste affichée
  pages.innerHTML = await response.text();
  const chosen = [...pages.children].find((item) => item.dataset.target === targets.internal);
  if (chosen?.dataset.parent) toggleSection(chosen.dataset.parent);
  update();
}

function toggleSection(name) {
  const section = [...pages.children].find((item) => item.dataset.section === name);
  const open = !section.querySelector('.link-chevron')?.classList.toggle('open');
  for (const item of pages.children) if (item.dataset.parent === name) item.hidden = open;
}

form.addEventListener('click', (e) => {
  const button = e.target.closest('[data-mode], [data-target]');
  if (!button) return;
  if (button.dataset.mode) return setMode(button.dataset.mode);
  targets[mode] = button.dataset.target;
  if (button.dataset.section) toggleSection(button.dataset.section);
  update();
});

href.addEventListener('input', update);

form.addEventListener('submit', (e) => {
  e.preventDefault();
  delete form.dataset.sent;
  dialog.close();
  insertLink(editor, target(), title.value, text.value);
});
