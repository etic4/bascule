// image-editor.js — Dialogue de retouche d'une image (templates/dialogs.html, « image-editor »).
import { setupCrop } from './crop.js';
import { setError } from './forms.js';

const dialog = document.getElementById('image-editor');
const { dataset: texts } = dialog;
const preview = dialog.querySelector('.preview-image');
const cropper = dialog.querySelector('.crop-container');
const error = dialog.querySelector('.form-error');
const field = (name) => dialog.querySelector(`[name="${name}"]`);
const tool = (name) => dialog.querySelector(`[data-tool="${name}"]`);
const sliders = ['brightness', 'contrast', 'saturation'];

let media; // { name, width, height }
let edit; // { crop, rotate, flipH, flipV, keepRatio }
let onDone;

const setCrop = setupCrop(cropper, ({ x, y, width, height }) => {
  edit.crop = { x: Math.round(x), y: Math.round(y), width: Math.round(width), height: Math.round(height) };
});

/** Ouvre le dialogue. Rend l'image enregistrée, ou null si on renonce. */
export function editImage(image) {
  media = image;
  edit = { crop: null, rotate: 0, flipH: false, flipV: false, keepRatio: true };
  for (const img of dialog.querySelectorAll('img')) img.src = `/medias/${media.name}`;
  preview.alt = media.name;
  field('width').value = media.width;
  field('height').value = media.height;
  for (const name of sliders) field(name).value = 0;
  setError(error, '');
  draw();
  dialog.showModal();
  return new Promise((resolve) => { onDone = resolve; });
}

function draw() {
  const value = (name) => Number(field(name).value);
  preview.style.filter = `brightness(${1 + value('brightness') / 100}) contrast(${1 + value('contrast') / 100}) saturate(${1 + value('saturation') / 100})`;
  preview.style.transform = [
    `rotate(${edit.rotate}deg)`, edit.flipH && 'scaleX(-1)', edit.flipV && 'scaleY(-1)',
  ].filter(Boolean).join(' ');
  preview.hidden = !!edit.crop;
  cropper.hidden = !edit.crop;

  tool('crop').classList.toggle('active', !!edit.crop);
  tool('flip-h').classList.toggle('active', edit.flipH);
  tool('flip-v').classList.toggle('active', edit.flipV);
  tool('ratio').classList.toggle('active', edit.keepRatio);
  tool('rotate').querySelector('span').textContent = edit.rotate ? `${edit.rotate}°` : '';
  for (const name of sliders) field(name).nextElementSibling.textContent = field(name).value;
}

dialog.addEventListener('click', (e) => {
  const button = e.target.closest('button');
  switch (button?.dataset.tool) {
    case 'crop':
      if (edit.crop) edit.crop = null;
      else setCrop({ width: media.width, height: media.height });
      break;
    case 'rotate': edit.rotate = (edit.rotate + 90) % 360; break;
    case 'flip-h': edit.flipH = !edit.flipH; break;
    case 'flip-v': edit.flipV = !edit.flipV; break;
    case 'ratio': edit.keepRatio = !edit.keepRatio; break;
    case 'copy': return save(media.name.replace(/(\.[^.]*)$/, '-edit$1'));
    case 'replace': return confirm(texts.replaceConfirm) && save('');
    default: return;
  }
  draw();
});

dialog.addEventListener('input', ({ target }) => {
  const ratio = media.width / media.height;
  const size = parseInt(target.value) || 0;
  if (edit.keepRatio && size > 0) {
    if (target.name === 'width') field('height').value = Math.round(size / ratio);
    if (target.name === 'height') field('width').value = Math.round(size * ratio);
  }
  draw();
});

async function save(saveAs) {
  const width = parseInt(field('width').value) || 0;
  const height = parseInt(field('height').value) || 0;
  const request = {
    crop: edit.crop ?? undefined,
    resize: width !== media.width || height !== media.height ? { width, height } : undefined,
    rotate: edit.rotate,
    flip_h: edit.flipH,
    flip_v: edit.flipV,
    save_as: saveAs,
  };
  for (const name of sliders) request[name] = Number(field(name).value);

  const buttons = dialog.querySelectorAll('[data-tool="copy"], [data-tool="replace"]');
  for (const button of buttons) button.disabled = true;
  setError(error, '');
  const response = await fetch(`/api/medias/${encodeURIComponent(media.name)}/edit`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(request),
  }).catch(() => null);
  for (const button of buttons) button.disabled = false;
  if (!response?.ok) return setError(error, texts.error);
  onDone(await response.json());
  dialog.close();
}

dialog.addEventListener('close', () => onDone(null)); // sans effet après un enregistrement
