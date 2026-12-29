// sidebar.js — Barre latérale : sections dépliées, largeur, ouverture, menu « + ».
// L'état est gardé d'une page à l'autre. Ce script est exécuté juste après la
// barre latérale, avant l'affichage, pour qu'elle ne bouge pas.
(() => {
  const STATE_KEY = 'bascule-sidebar'; // propre à l'onglet
  const WIDTH_KEY = 'bascule-sidebar-width';
  const MIN_WIDTH = 200;

  const sidebar = document.querySelector('.sidebar');
  const overlay = document.querySelector('.sidebar-overlay');
  const mobile = window.matchMedia('(max-width: 768px)');

  const state = { folds: {}, closed: false, scroll: 0, ...JSON.parse(sessionStorage.getItem(STATE_KEY)) };
  const save = () => sessionStorage.setItem(STATE_KEY, JSON.stringify(state));

  // --- Ouverture. Sur petit écran, la barre latérale est fermée à chaque page. ---

  function setOpen(open) {
    sidebar.classList.toggle('open', open);
    overlay.hidden = !(open && mobile.matches);
  }

  setOpen(!mobile.matches && !state.closed);
  mobile.addEventListener('change', () => setOpen(!mobile.matches));

  document.addEventListener('click', (e) => {
    if (!e.target.closest('.sidebar-toggle, .sidebar-close-btn, .sidebar-overlay')) return;
    setOpen(!sidebar.classList.contains('open'));
    if (!mobile.matches) {
      state.closed = !sidebar.classList.contains('open');
      save();
    }
  });

  // --- Largeur ---

  const savedWidth = parseInt(localStorage.getItem(WIDTH_KEY));
  if (savedWidth) sidebar.style.width = `${savedWidth}px`;

  sidebar.querySelector('.sidebar-resize-handle').addEventListener('pointerdown', (e) => {
    e.preventDefault();
    const handle = e.currentTarget;
    const start = parseInt(sidebar.style.width) - e.clientX;
    const move = (e) => {
      const width = Math.max(MIN_WIDTH, Math.min(window.innerWidth * 0.3, start + e.clientX));
      sidebar.style.width = `${width}px`;
    };
    handle.setPointerCapture(e.pointerId);
    sidebar.classList.add('resizing');
    handle.addEventListener('pointermove', move);
    handle.addEventListener('lostpointercapture', () => {
      handle.removeEventListener('pointermove', move);
      sidebar.classList.remove('resizing');
      localStorage.setItem(WIDTH_KEY, String(parseInt(sidebar.style.width)));
    }, { once: true });
  });

  // --- Sections dépliées ---

  function fold(key, open) {
    const content = [...sidebar.querySelectorAll('[data-fold]')].find((el) => el.dataset.fold === key);
    const toggle = [...sidebar.querySelectorAll('[data-toggle]')].find((el) => el.dataset.toggle === key);
    if (!content || !toggle) return; // section supprimée depuis
    content.hidden = !open;
    (toggle.querySelector('.section-chevron') ?? toggle.parentElement.querySelector('.section-chevron'))
      .classList.toggle('open', open);
  }

  function restoreFolds() {
    for (const [key, open] of Object.entries(state.folds)) fold(key, open);
  }
  restoreFolds();
  document.addEventListener('bascule:tree', restoreFolds); // arbre remplacé (content.js)

  sidebar.addEventListener('click', (e) => {
    const toggle = e.target.closest('[data-toggle]');
    if (!toggle || e.ctrlKey || e.metaKey || e.shiftKey) return;
    const key = toggle.dataset.toggle;
    const content = [...sidebar.querySelectorAll('[data-fold]')].find((el) => el.dataset.fold === key);
    state.folds[key] = content.hidden;
    fold(key, content.hidden);
    save();
  });

  // --- Menu « + » d'une section (ses choix : content.js) ---

  const menu = document.getElementById('add-menu');
  sidebar.addEventListener('click', (e) => {
    const button = e.target.closest('[data-add]');
    if (!button) return;
    const section = button.dataset.add;
    menu.dataset.parent = section;
    menu.querySelector('[data-type="subsection"]').hidden = section.includes('/');
    const { right, top } = button.getBoundingClientRect();
    menu.style.left = `${right + 4}px`;
    menu.style.top = `${top}px`;
    menu.showPopover();
  });

  // --- Titre complet au survol d'un libellé coupé ---

  sidebar.addEventListener('mouseover', (e) => {
    const label = e.target.closest('.sidebar-section-label, .sidebar-page');
    if (label) label.title = label.scrollWidth > label.clientWidth ? label.textContent.replace('⠿', '').trim() : '';
  });

  // --- Défilement, une fois tout déplié ---

  sidebar.scrollTop = state.scroll;
  window.addEventListener('pagehide', () => {
    state.scroll = sidebar.scrollTop;
    save();
  });
  requestAnimationFrame(() => sidebar.classList.remove('no-transition'));
})();
