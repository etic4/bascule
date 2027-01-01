// page-fields.js — Champs du front matter : titre, « ne pas publier », images de la
// page, et le dialogue des autres champs.
import { pickImage } from './media-picker.js';

/**
 * `get` rend les champs de la page, `set` les remplace. Rend la fonction qui dit
 * si les champs obligatoires sont remplis, et sinon montre le premier qui manque.
 */
export function setupFields({ get, set }) {
  const title = document.getElementById('page-title');
  title.value = get().title ?? '';
  title.addEventListener('input', () => set({ ...get(), title: title.value }));

  const draft = document.getElementById('page-draft'); // absent des sections
  if (draft) {
    draft.checked = !!get().draft;
    draft.addEventListener('change', () => set({ ...get(), draft: draft.checked }));
  }

  const showImages = setupImages({ get, set });

  // Rien ne change dans la page avant « Enregistrer ».
  const dialog = document.getElementById('settings-dialog');
  const controls = bindFields(dialog);

  function open() {
    controls.show(get());
    dialog.showModal();
  }
  document.querySelector('.btn-preferences')?.addEventListener('click', open);

  dialog.querySelector('[data-save]').addEventListener('click', () => {
    if (!controls.check()) return;
    dialog.close();
    set(controls.values());
    showImages();
  });

  return () => {
    if (!title.reportValidity()) return false;
    const missing = [...dialog.querySelectorAll('[required], [data-required]')].some((field) => {
      const value = get()[field.dataset.field ?? field.closest('[data-tags]').dataset.tags];
      return value === undefined || value === '' || value.length === 0;
    });
    if (missing) {
      open();
      controls.check();
    }
    return !missing;
  };
}

/**
 * Relie les champs affichés dans `box` (template « field ») à un front matter.
 * `show` y met des valeurs, `values` rend celles saisies, `check` dit si rien ne
 * manque ; sinon, le navigateur montre le champ.
 */
export function bindFields(box) {
  let changes = {};
  // Vide, un champ obligatoire manque, et un nombre qui a un minimum n'est pas écrit : 0 serait faux.
  const canBeMissing = (field) => field.required || !!field.min;
  const tagFields = [...box.querySelectorAll('[data-tags]')].map((element) => {
    const { tags: name } = element.dataset;
    const show = setupTags(element, (tags) => { changes[name] = tags; });
    return () => show(changes[name] ?? []);
  });

  function show(values) {
    changes = { ...values };
    for (const field of box.querySelectorAll('[data-field]')) {
      const value = changes[field.dataset.field];
      if (field.type === 'date' || field.dataset.date) showDate(field, value);
      else if (field.type === 'checkbox') field.checked = !!value;
      else field.value = value ?? (field.type === 'number' && !canBeMissing(field) ? 0 : '');
    }
    for (const showTags of tagFields) showTags();
  }

  function check() {
    for (const input of box.querySelectorAll('[data-required]')) {
      input.required = !changes[input.closest('[data-tags]').dataset.tags]?.length;
    }
    return [...box.querySelectorAll('[required], [min]')].every((field) => field.reportValidity());
  }

  box.addEventListener('input', ({ target: field }) => {
    const name = field.dataset.field;
    if (!name) return;
    if (field.type === 'checkbox') changes[name] = field.checked;
    else if (!field.value && canBeMissing(field)) delete changes[name];
    else if (field.type === 'number') changes[name] = parseFloat(field.value) || 0;
    else if (field.tagName === 'SELECT' && !field.value) delete changes[name];
    else changes[name] = field.value;
  });

  box.addEventListener('click', async (e) => {
    const name = e.target.closest('[data-pick]')?.dataset.pick;
    const image = name && await pickName();
    if (!image) return;
    changes[name] = image;
    box.querySelector(`[data-field="${CSS.escape(name)}"]`).value = image;
  });

  return { show, check, values: () => changes };
}

/** Nom d'un média choisi dans la galerie, tel qu'il s'écrit dans un champ. */
const pickName = async () => (await pickImage())?.src.replace('/medias/', '');

/** Adresse de l'image d'un champ, comme le filtre media_url des templates. */
function imageURL(value) {
  if (/^(\/|https?:)/.test(value)) return value;
  return `/medias/${value.split('/').map(encodeURIComponent).join('/')}`;
}

/**
 * Images qui accompagnent la page sans être dans son texte. Rend la fonction qui
 * montre celles du front matter.
 */
function setupImages({ get, set }) {
  const fields = [...document.querySelectorAll('[data-image]')].map((box) => {
    const name = box.dataset.image;
    const thumb = box.querySelector('.page-image-thumb');
    const image = thumb.querySelector('img');
    const text = box.querySelector('.page-image-name');
    const add = box.querySelector('[data-add]');

    function show() {
      const value = String(get()[name] ?? '');
      for (const part of box.querySelectorAll('.page-image-thumb, .page-image-name, [data-change], [data-remove]')) part.hidden = !value;
      add.hidden = !!value;
      box.classList.remove('missing');
      text.textContent = value;
      if (value) image.src = imageURL(value);
      else image.removeAttribute('src');
    }

    image.addEventListener('error', () => {
      thumb.hidden = true;
      box.classList.add('missing');
      text.textContent = text.dataset.missing.replace('{name}', () => get()[name]);
    });

    box.addEventListener('click', async (e) => {
      if (e.target.closest('[data-remove]')) {
        const { [name]: removed, ...others } = get();
        set(others);
        show();
        add.focus();
      } else if (e.target.closest('[data-pick]')) {
        const picked = await pickName();
        if (!picked) return;
        set({ ...get(), [name]: picked });
        show();
      }
    });
    return show;
  });
  const showAll = () => fields.forEach((show) => show());
  showAll();
  return showAll;
}

/** Une date écrite autrement (avec une heure, par exemple) reste visible, comme texte. */
function showDate(field, value = '') {
  field.dataset.date = 'true';
  field.type = !value || /^\d{4}-\d\d-\d\d$/.test(value) ? 'date' : 'text';
  field.value = value;
}

/** Champ de tags. Rend la fonction qui y affiche une liste. */
function setupTags(box, onChange) {
  const input = box.querySelector('.tag-input');
  const template = box.querySelector('template');
  const suggestions = box.querySelector('.tags-suggestions');
  let tags = [];

  function draw() {
    for (const chip of box.querySelectorAll('.tag-chip')) chip.remove();
    for (const tag of tags) {
      const chip = template.content.firstElementChild.cloneNode(true);
      chip.prepend(tag);
      chip.querySelector('.tag-remove').addEventListener('click', () => change(tags.filter((t) => t !== tag)));
      input.before(chip);
    }
    filter();
  }

  function change(list) {
    tags = list;
    onChange(tags);
    draw();
  }

  function filter() {
    const wanted = input.value.toLowerCase().trim();
    for (const item of suggestions.children) {
      const { tag } = item.dataset;
      item.hidden = tags.includes(tag) || !tag.toLowerCase().includes(wanted);
    }
  }

  const close = () => { suggestions.hidden = true; };

  function add(tag) {
    input.value = '';
    change(tags.includes(tag) ? tags : [...tags, tag]);
    close();
    input.focus();
  }

  input.addEventListener('focus', () => { suggestions.hidden = false; });
  input.addEventListener('blur', close);
  input.addEventListener('input', filter);
  input.addEventListener('keydown', (e) => {
    if (e.key === 'Enter') {
      e.preventDefault(); // n'envoie pas le formulaire
      if (input.value.trim()) add(input.value.trim());
    } else if (e.key === 'Backspace' && !input.value && tags.length) change(tags.slice(0, -1));
  });

  suggestions.addEventListener('mousedown', (e) => {
    e.preventDefault(); // garde le curseur dans le champ
    const item = e.target.closest('[data-tag]');
    if (item) add(item.dataset.tag);
  });

  return (list) => {
    tags = list;
    input.value = '';
    close();
    draw();
  };
}
