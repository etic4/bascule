// preview.js — Aperçu de la page à côté de l'éditeur. Il reste ouvert d'une page à l'autre.
import { setError } from './forms.js';
import { postJSON } from './http.js';

const STATE_KEY = 'bascule-preview'; // propre à l'onglet
const DELAY_MS = 500;
const MIN_WIDTH = 200;

/** `getPage` rend la page à afficher, telle que l'attend /api/preview. */
export function setupPreview(toggle, panel, getPage) {
  const error = panel.querySelector('.preview-error');
  const loading = panel.querySelector('.preview-loading');
  const handle = panel.querySelector('.preview-resize-handle');
  const state = { open: false, width: 0, ...JSON.parse(sessionStorage.getItem(STATE_KEY)) };
  const save = () => sessionStorage.setItem(STATE_KEY, JSON.stringify(state));
  let frame = null;
  let shownUrl = null;
  let lastRequest = 0;
  let timer;

  function update() {
    clearTimeout(timer);
    if (state.open) timer = setTimeout(refresh, DELAY_MS);
  }

  async function refresh() {
    const current = ++lastRequest;
    try {
      const html = await (await postJSON('/api/preview', getPage())).text();
      if (current !== lastRequest) return; // une demande plus récente est en cours
      show(withScript(html, frame?.contentWindow.scrollY ?? 0));
      setError(error, '');
    } catch (e) {
      if (current !== lastRequest) return;
      setError(error, panel.dataset.error.replace('{msg}', e.message)); // le dernier aperçu reste affiché
    }
    loading.hidden = true;
  }

  function show(html) {
    const url = URL.createObjectURL(new Blob([html], { type: 'text/html' }));
    if (frame) {
      frame.contentWindow.location.replace(url); // sans ajouter de page à « Précédent »
    } else {
      frame = document.createElement('iframe');
      frame.title = panel.dataset.title;
      frame.src = url;
      panel.append(frame);
    }
    if (shownUrl) URL.revokeObjectURL(shownUrl);
    shownUrl = url;
  }

  function draw() {
    panel.hidden = !state.open;
    toggle.classList.toggle('active', state.open);
    panel.style.width = state.width ? `${state.width}px` : '';
    panel.style.flex = state.width ? 'none' : '';
  }

  toggle.addEventListener('click', () => {
    state.open = !state.open;
    save();
    draw();
    update();
  });

  handle.addEventListener('pointerdown', (e) => {
    e.preventDefault();
    const start = panel.offsetWidth + e.clientX;
    const move = (e) => {
      state.width = Math.max(MIN_WIDTH, Math.min(window.innerWidth * 0.7, start - e.clientX));
      draw();
    };
    handle.setPointerCapture(e.pointerId);
    panel.classList.add('resizing');
    handle.addEventListener('pointermove', move);
    handle.addEventListener('lostpointercapture', () => {
      handle.removeEventListener('pointermove', move);
      panel.classList.remove('resizing');
      save();
    }, { once: true });
  });

  draw();
  return { update };
}

/** Garde la position de lecture, trouve les styles et les images du site, neutralise les liens. */
function withScript(html, scrollY) {
  const head = `<base href="${location.origin}/"><script>(${pageScript})(${scrollY})</script>`;
  const headTag = /<head(\s[^>]*)?>/i;
  return headTag.test(html) ? html.replace(headTag, (tag) => tag + head) : head + html;
}

/** Exécuté dans la page affichée. */
function pageScript(scrollY) {
  if (scrollY > 0) {
    const restore = () => window.scrollTo({ top: scrollY, behavior: 'instant' });
    document.addEventListener('DOMContentLoaded', restore);
    window.addEventListener('load', restore);
  }
  document.addEventListener('click', (e) => {
    const link = e.target.closest('a[href]');
    if (!link) return;
    e.preventDefault();
    const href = link.getAttribute('href');
    if (href.startsWith('#')) document.getElementById(decodeURIComponent(href.slice(1)))?.scrollIntoView();
  });
}
