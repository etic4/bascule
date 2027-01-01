// page-fields.js — Champs du front matter : titre, « ne pas publier », et le
// dialogue des autres champs.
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

  // Rien ne change dans la page avant « Enregistrer ».
  const dialog = document.getElementById('settings-dialog');
  let changes;
  const tagFields = [...dialog.querySelectorAll('[data-tags]')].map((box) => {
    const { tags: name } = box.dataset;
    const show = setupTags(box, (tags) => { changes[name] = tags; });
    return () => show(changes[name] ?? []);
  });

  function open() {
    changes = { ...get() };
    for (const field of dialog.querySelectorAll('[data-field]')) {
      const value = changes[field.dataset.field];
      if (field.type === 'date' || field.dataset.date) showDate(field, value);
      else if (field.type === 'checkbox') field.checked = !!value;
      else field.value = value ?? (field.type === 'number' && !field.required ? 0 : '');
    }
    for (const show of tagFields) show();
    dialog.showModal();
  }
  document.querySelector('.btn-preferences')?.addEventListener('click', open);

  /** Vrai si rien ne manque dans le dialogue ; sinon, le navigateur montre le champ. */
  function checkDialog() {
    for (const input of dialog.querySelectorAll('[data-required]')) {
      input.required = !changes[input.closest('[data-tags]').dataset.tags]?.length;
    }
    return [...dialog.querySelectorAll('[required]')].every((field) => field.reportValidity());
  }

  dialog.addEventListener('input', ({ target: field }) => {
    const name = field.dataset.field;
    if (!name) return;
    if (field.type === 'checkbox') changes[name] = field.checked;
    else if (!field.value && field.required) delete changes[name];
    else if (field.type === 'number') changes[name] = parseFloat(field.value) || 0;
    else if (field.tagName === 'SELECT' && !field.value) delete changes[name];
    else changes[name] = field.value;
  });

  dialog.addEventListener('click', async (e) => {
    const name = e.target.closest('[data-pick]')?.dataset.pick;
    const image = name && await pickImage();
    if (!image) return;
    changes[name] = image.src.replace('/medias/', '');
    dialog.querySelector(`[data-field="${CSS.escape(name)}"]`).value = changes[name];
  });

  dialog.querySelector('[data-save]').addEventListener('click', () => {
    if (!checkDialog()) return;
    dialog.close();
    set(changes);
  });

  return () => {
    if (!title.reportValidity()) return false;
    const missing = [...dialog.querySelectorAll('[required], [data-required]')].some((field) => {
      const value = get()[field.dataset.field ?? field.closest('[data-tags]').dataset.tags];
      return value === undefined || value === '' || value.length === 0;
    });
    if (missing) {
      open();
      checkDialog();
    }
    return !missing;
  };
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
    if (e.key === 'Enter' && input.value.trim()) add(input.value.trim());
    else if (e.key === 'Backspace' && !input.value && tags.length) change(tags.slice(0, -1));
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
