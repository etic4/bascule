// content.js — Modifier le contenu depuis la barre latérale : créer, réordonner.
// Le serveur répond par l'arbre à jour.
import { setError } from './forms.js';
import { send } from './http.js';
import { slugify } from './slugify.js';

const sidebar = document.querySelector('.sidebar');

async function change(url, params) {
  const body = new URLSearchParams(params);
  body.append('current', document.getElementById('edit')?.dataset.path ?? ''); // page ouverte dans l'éditeur
  const tree = await send(url, body);
  sidebar.querySelector('.content-tree').innerHTML = tree;
  document.dispatchEvent(new Event('bascule:tree'));
}

// --- Nouvelle page, nouvelle section ---

const SLUG_CHECK_MS = 300;
const dialog = document.getElementById('content-dialog');
const form = dialog.querySelector('form');
const { title, slug, type, parent } = form.elements;
const slugError = document.getElementById('content-slug-error');
const error = document.getElementById('content-error');
const submit = form.querySelector('[type="submit"]');
let slugTyped = false; // sinon, il suit le titre
let checkTimer;

function openDialog(newType, section, heading) {
  type.value = newType;
  parent.value = section;
  dialog.querySelector('h2').textContent = heading;
  dialog.showModal();
}

document.getElementById('add-menu').addEventListener('click', (e) => {
  const button = e.target.closest('[data-type]');
  if (!button) return;
  button.parentElement.hidePopover();
  openDialog(button.dataset.type, button.parentElement.dataset.parent, button.dataset.title);
});

// Sans parent, la section est à la racine du site.
sidebar.addEventListener('click', (e) => {
  const button = e.target.closest('.sidebar-new-section');
  if (button) openDialog('subsection', '', button.dataset.title);
});

title.addEventListener('input', () => {
  if (slugTyped) return;
  slug.value = slugify(title.value);
  checkSlug();
});

slug.addEventListener('input', () => {
  slugTyped = true;
  checkSlug();
});

function setSlugError(text) {
  setError(slugError, text);
  submit.disabled = !!text;
}

function checkSlug() {
  clearTimeout(checkTimer);
  setSlugError('');
  const wanted = slug.value.trim();
  if (!wanted) return;
  checkTimer = setTimeout(async () => {
    const query = new URLSearchParams({ section: parent.value, slug: wanted });
    // Sans réponse, le serveur vérifiera à la création.
    const response = await fetch(`/api/content/check-slug?${query}`).catch(() => null);
    if (!response?.ok || !(await response.json()).exists) return;
    if (dialog.open && slug.value.trim() === wanted) setSlugError(slugError.dataset.exists);
  }, SLUG_CHECK_MS);
}

form.addEventListener('submit', async (e) => {
  e.preventDefault();
  setError(error, '');
  try {
    if (!title.value.trim()) return setError(error, error.dataset.required);
    await change('/admin/content', new FormData(form));
    dialog.close();
    if (document.querySelector('.dashboard')) location.reload(); // il compte les pages
  } catch (e) {
    setError(error, e.message);
  } finally {
    delete form.dataset.sent;
  }
});

dialog.addEventListener('close', () => {
  clearTimeout(checkTimer);
  form.reset();
  slugTyped = false;
  setSlugError('');
  setError(error, '');
});

// --- Glisser-déposer : les éléments d'une même liste ont le même data-order ---

let dragged = null;

const list = () => [...sidebar.querySelectorAll('[data-order]')].filter((el) => el.dataset.order === dragged.dataset.order);

function clearMarks(...marks) {
  for (const mark of marks) sidebar.querySelector(`.${mark}`)?.classList.remove(mark);
}

sidebar.addEventListener('dragstart', (e) => {
  dragged = e.target.closest?.('[data-order]') ?? null;
  if (!dragged) return;
  e.dataTransfer.effectAllowed = 'move';
  e.dataTransfer.clearData(); // l'adresse du lien
  e.dataTransfer.setData('text/plain', '');
  dragged.classList.add('dragging');
});

sidebar.addEventListener('dragover', (e) => {
  clearMarks('drop-before', 'drop-after');
  const target = e.target.closest('[data-order]');
  if (!dragged || target?.dataset.order !== dragged.dataset.order) return;
  e.preventDefault();
  e.dataTransfer.dropEffect = 'move';
  const { top, height } = target.getBoundingClientRect();
  target.classList.add(e.clientY < top + height / 2 ? 'drop-before' : 'drop-after');
});

sidebar.addEventListener('drop', async (e) => {
  const target = sidebar.querySelector('.drop-before, .drop-after');
  if (!target) return;
  e.preventDefault();
  const before = list();
  const after = before.filter((el) => el !== dragged);
  if (target !== dragged) {
    after.splice(after.indexOf(target) + target.classList.contains('drop-after'), 0, dragged);
    if (after.some((el, i) => el !== before[i])) {
      await change('/admin/content/reorder', after.map((el) => ['path', el.dataset.path])).catch(showTreeError);
    }
  }
});

sidebar.addEventListener('dragend', () => {
  clearMarks('dragging', 'drop-before', 'drop-after');
  dragged = null;
});

function showTreeError({ message }) {
  const box = document.createElement('div');
  box.className = 'sidebar-error';
  box.textContent = message;
  sidebar.querySelector('.content-tree').prepend(box);
}
