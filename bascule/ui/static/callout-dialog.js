// callout-dialog.js — Apparence d'un encadré (templates/editor-dialogs.html).
import { setupColorPicker } from './color-picker.js';
import { pickImage } from './media-picker.js';

const dialog = document.getElementById('callout-dialog');
const preview = dialog.querySelector('.callout-preview');
const imageBox = dialog.querySelector('.callout-bgimage-preview');
const gradientBox = dialog.querySelector('.callout-gradient-controls');
const field = (name) => dialog.querySelector(`[name="${name}"]`);
const directions = [...dialog.querySelectorAll('.direction-btn')];

let look; // { bgColor, textColor, borderColor, bgImage }
let direction; // du dégradé
let answer;

const colors = [...dialog.querySelectorAll('[data-color]')].map((box) => {
  const { color: name } = box.dataset;
  const show = setupColorPicker(box, (color) => {
    look[name] = color;
    draw();
  });
  return () => show(look[name]);
});

/** Rend la nouvelle apparence, { remove: true } pour retirer l'encadré, ou null. */
export function editCallout({ bgColor, textColor, borderColor, bgImage, gradient }) {
  look = { bgColor: bgColor || '#f0f4f8', textColor, borderColor, bgImage };
  // Par exemple linear-gradient(to right, #aaa, #bbb)
  const parts = gradient?.match(/linear-gradient\(([^,]+),\s*([^,]+),\s*([^)]+)\)/)?.slice(1).map((part) => part.trim());
  field('gradient').checked = !!parts;
  [direction, field('color1').value, field('color2').value] = parts ?? ['to right', '#667eea', '#764ba2'];
  answer = null;
  draw();
  dialog.showModal();
  return new Promise((resolve) => { dialog.onclose = () => resolve(answer); });
}

const gradient = () => (field('gradient').checked
  ? `linear-gradient(${direction}, ${field('color1').value}, ${field('color2').value})` : null);

function draw() {
  for (const show of colors) show();
  const images = [gradient(), look.bgImage && `url(${look.bgImage})`].filter(Boolean);
  Object.assign(preview.style, {
    backgroundColor: look.bgColor,
    color: look.textColor ?? '',
    borderLeft: look.borderColor ? `3px solid ${look.borderColor}` : '',
    backgroundImage: images.join(', '),
    backgroundSize: look.bgImage ? 'cover' : '',
    backgroundPosition: look.bgImage ? 'center' : '',
  });
  imageBox.hidden = !look.bgImage;
  if (look.bgImage) imageBox.querySelector('img').src = look.bgImage;
  gradientBox.hidden = !field('gradient').checked;
  for (const button of directions) button.classList.toggle('active', button.title === direction);
}

dialog.addEventListener('input', draw);

dialog.addEventListener('click', async (e) => {
  const button = e.target.closest('button');
  if (!button) return;
  if (button.matches('.direction-btn')) direction = button.title;
  else if ('removeImage' in button.dataset) look.bgImage = null;
  else if ('chooseImage' in button.dataset) look.bgImage = (await pickImage())?.src ?? look.bgImage;
  else if ('remove' in button.dataset) return finish({ remove: true });
  else if ('save' in button.dataset) return finish({ ...look, gradient: gradient() });
  else return;
  draw();
});

function finish(result) {
  answer = result;
  dialog.close();
}
