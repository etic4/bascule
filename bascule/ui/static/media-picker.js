// media-picker.js — Choix d'une image parmi les médias (templates/editor-dialogs.html).
import { setError } from './forms.js';
import { request, uploadMedia } from './http.js';

const dialog = document.getElementById('media-picker');
const { dataset: texts } = dialog;
const grid = dialog.querySelector('.media-picker-grid');
const template = dialog.querySelector('template').content.firstElementChild;
const message = dialog.querySelector('.media-picker-empty');
const error = dialog.querySelector('.form-error');
const upload = dialog.querySelector('[data-upload]');
const files = dialog.querySelector('input[type="file"]');
const alt = document.getElementById('media-alt');
const insert = dialog.querySelector('[data-insert]');

let selected; // nom du fichier
let answer;

/** Rend { src, alt }, ou null si on renonce. */
export function pickImage() {
  answer = null;
  alt.value = '';
  setError(error, '');
  list();
  dialog.showModal();
  return new Promise((resolve) => { dialog.onclose = () => resolve(answer); });
}

/** Lit la liste des images, puis en choisit une si son nom est donné. */
async function list(name) {
  select(null);
  grid.hidden = true;
  setError(message, texts.loading);
  let medias = [];
  try {
    medias = await (await request('/api/medias')).json();
  } catch (e) {
    setError(error, e.message);
  }
  const images = medias.filter((media) => /\.(jpg|jpeg|png|gif|webp|svg|avif)$/i.test(media.name));
  grid.replaceChildren(...images.map((media) => {
    const item = template.cloneNode(true);
    item.dataset.name = media.name;
    Object.assign(item.querySelector('img'), { src: `/medias/${media.name}`, alt: media.name });
    Object.assign(item.querySelector('span'), { textContent: media.name, title: media.name });
    return item;
  }));
  grid.hidden = !images.length;
  setError(message, images.length ? '' : texts.empty);
  if (images.some((media) => media.name === name)) select(name);
}

function select(name) {
  selected = name;
  insert.disabled = !name;
  if (name) alt.value = name.replace(/(.)\.[^.]*$/, '$1'); // sans l'extension
  for (const item of grid.children) item.classList.toggle('selected', item.dataset.name === name);
}

grid.addEventListener('click', (e) => {
  const item = e.target.closest('.media-picker-item');
  if (item) select(item.dataset.name);
});

insert.addEventListener('click', () => {
  answer = { src: `/medias/${selected}`, alt: alt.value };
  dialog.close();
});

upload.addEventListener('click', () => files.click());

files.addEventListener('change', async () => {
  if (!files.files.length) return;
  const label = upload.textContent;
  upload.textContent = texts.loading;
  upload.disabled = true;
  setError(error, '');
  try {
    let last;
    for (const file of files.files) last = await uploadMedia(file);
    await list(last.name);
  } catch (e) {
    setError(error, e.message);
  }
  upload.textContent = label;
  upload.disabled = false;
  files.value = '';
});
