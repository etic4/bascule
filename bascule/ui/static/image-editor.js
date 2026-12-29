// image-editor.js — Dialogue de retouche d'une image (templates/dialogs.html, « image-editor »).
//
// Dans l'éditeur, l'onglet « Affichage » change seulement la façon dont la page
// montre l'image ; l'autre onglet modifie le fichier.
import { setupCrop } from './crop.js';
import { setError } from './forms.js';

const dialog = document.getElementById('image-editor');
const { dataset: texts } = dialog;
const preview = dialog.querySelector('.preview-image');
const cropper = dialog.querySelector('.crop-container');
const error = dialog.querySelector('.form-error');
const field = (name) => dialog.querySelector(`[name="${name}"]`);
const tool = (name) => dialog.querySelector(`[data-tool="${name}"]`);
const displayWidth = field('display-width'); // absent de la page Médias
const sliders = ['brightness', 'contrast', 'saturation'];

let media; // { name, width, height }
let edit; // { crop, rotate, flipH, flipV, keepRatio }
let tab = 'image';
let onDone;

const setCrop = setupCrop(cropper, ({ x, y, width, height }) => {
  edit.crop = { x: Math.round(x), y: Math.round(y), width: Math.round(width), height: Math.round(height) };
});

/**
 * Ouvre le dialogue. Rend l'image enregistrée, ou null si on renonce. Dans
 * l'éditeur, `display` est l'affichage actuel : { width, cssFilter, cssTransform },
 * rendu à la place de l'image si c'est lui qu'on change.
 */
export function editImage(image, display) {
  media = image;
  if (display) tab = 'display';
  const { cssFilter = '', cssTransform = '' } = display ?? {};
  edit = { crop: null, keepRatio: true, ...readTransform(cssTransform ?? '') };
  if (displayWidth) displayWidth.value = display.width ?? '';
  for (const img of dialog.querySelectorAll('img')) img.src = `/medias/${media.name}`;
  preview.alt = media.name;
  field('width').value = media.width;
  field('height').value = media.height;
  for (const name of sliders) field(name).value = readFilter(cssFilter ?? '', name);
  setError(error, '');
  draw();
  dialog.showModal();
  return new Promise((resolve) => { onDone = resolve; });
}

// --- Affichage écrit dans la page : "brightness(1.2) contrast(1) saturate(1)", "rotate(90deg) scaleX(-1)" ---

function readFilter(filter, name) {
  const value = filter.match(new RegExp(`${name === 'saturation' ? 'saturate' : name}\\(([^)]+)\\)`));
  return value ? Math.round((parseFloat(value[1]) - 1) * 100) : 0;
}

function writeFilter() {
  const [brightness, contrast, saturation] = sliders.map((name) => Number(field(name).value));
  if (!brightness && !contrast && !saturation) return null;
  return `brightness(${1 + brightness / 100}) contrast(${1 + contrast / 100}) saturate(${1 + saturation / 100})`;
}

function readTransform(transform) {
  return {
    rotate: Number(transform.match(/rotate\((\d+)deg\)/)?.[1] ?? 0),
    flipH: transform.includes('scaleX(-1)'),
    flipV: transform.includes('scaleY(-1)'),
  };
}

function writeTransform() {
  return [
    edit.rotate && `rotate(${edit.rotate}deg)`, edit.flipH && 'scaleX(-1)', edit.flipV && 'scaleY(-1)',
  ].filter(Boolean).join(' ') || null;
}

function draw() {
  preview.style.filter = writeFilter() ?? '';
  preview.style.transform = writeTransform() ?? '';
  preview.style.width = displayWidth?.value ?? '';
  const cropping = !!edit.crop && tab === 'image';
  preview.hidden = cropping;
  cropper.hidden = !cropping;
  for (const element of dialog.querySelectorAll('[data-tab]')) element.hidden = element.dataset.tab !== tab;
  for (const button of dialog.querySelectorAll('[data-open-tab]')) button.classList.toggle('active', button.dataset.openTab === tab);

  tool('crop').classList.toggle('active', !!edit.crop);
  tool('flip-h').classList.toggle('active', edit.flipH);
  tool('flip-v').classList.toggle('active', edit.flipV);
  tool('ratio').classList.toggle('active', edit.keepRatio);
  tool('rotate').querySelector('span').textContent = edit.rotate ? `${edit.rotate}°` : '';
  for (const name of sliders) field(name).nextElementSibling.textContent = field(name).value;
}

dialog.addEventListener('click', (e) => {
  const button = e.target.closest('button');
  if (button?.dataset.openTab) tab = button.dataset.openTab;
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
    case 'reset':
      Object.assign(edit, readTransform(''));
      for (const name of sliders) field(name).value = 0;
      displayWidth.value = '';
      break;
    case 'apply': return finish({ width: displayWidth.value || null, cssFilter: writeFilter(), cssTransform: writeTransform() });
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
  finish(await response.json());
}

function finish(result) {
  onDone(result);
  dialog.close();
}

dialog.addEventListener('close', () => onDone(null)); // sans effet après un enregistrement
