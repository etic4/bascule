// medias.js — Page Médias : envoyer, chercher, prévisualiser, retoucher, supprimer.
import { setError } from './forms.js';
import { send } from './http.js';
import { editImage } from './image-editor.js';

const STATUS_MS = 2000;
const page = document.getElementById('medias');
const { dataset: texts } = page;
const list = page.querySelector('.medias-list');
const error = page.querySelector('.form-error');
const status = page.querySelector('.medias-status');
const search = page.querySelector('.medias-search');
const upload = page.querySelector('.medias-upload');
const files = page.querySelector('input[type="file"]');
const lightbox = page.querySelector('.media-lightbox');

function show(html) {
  list.innerHTML = html;
  filter();
}

// --- Recherche ---

function filter() {
  const wanted = search.value.toLowerCase();
  const items = [...list.querySelectorAll('.media-item')];
  for (const item of items) item.hidden = !item.dataset.name.toLowerCase().includes(wanted);
  list.querySelector('.medias-empty').hidden = items.some((item) => !item.hidden);
}

search.addEventListener('input', filter);
filter(); // texte gardé par le navigateur au rechargement

// --- Envoi ---

upload.addEventListener('click', () => files.click());

files.addEventListener('change', async () => {
  if (!files.files.length) return;
  const body = new FormData();
  for (const file of files.files) body.append('file', file);
  const label = upload.textContent;
  upload.textContent = texts.loading;
  upload.disabled = true;
  setError(error, '');
  try {
    show(await send('/admin/medias', body));
  } catch (e) {
    setError(error, e.message);
  }
  upload.textContent = label;
  upload.disabled = false;
  files.value = '';
});

// --- Actions sur un média ---

list.addEventListener('click', async (e) => {
  const button = e.target.closest('button');
  if (!button) return;
  const item = button.closest('.media-item');
  const { name } = item.dataset;

  if ('preview' in button.dataset) {
    Object.assign(lightbox.querySelector('img'), { src: item.querySelector('img').src, alt: name });
    lightbox.showModal();
  } else if ('edit' in button.dataset) {
    const saved = await editImage({ name, src: item.querySelector('img').src, width: Number(item.dataset.width), height: Number(item.dataset.height) });
    if (!saved) return;
    const response = await fetch('/admin/medias/list').catch(() => null);
    if (response?.ok) show(await response.text());
  } else if ('copy' in button.dataset) {
    navigator.clipboard.writeText(`/medias/${name}`);
    status.textContent = texts.copied;
    setTimeout(() => { status.textContent = ''; }, STATUS_MS);
  } else if ('delete' in button.dataset) {
    if (!confirm(button.dataset.delete)) return;
    setError(error, '');
    try {
      show(await send('/admin/medias/delete', new URLSearchParams({ name })));
    } catch (e) {
      setError(error, e.message);
    }
  }
});

lightbox.addEventListener('click', () => lightbox.close());
