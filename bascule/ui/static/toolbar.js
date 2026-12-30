// toolbar.js — Barre d'outils de l'éditeur (templates/toolbar.html).
import { setupColorPicker } from './color-picker.js';
import {
  doRedo, doUndo, getActiveState, insertCallout, insertHorizontalRule, removeHighlight, setAlignment, setHeading,
  setHighlightColor, setParagraph, toggleBlockquote, toggleBlockStyle, toggleBold, toggleBulletList, toggleCode, toggleItalic,
  toggleOrderedList, toggleUnderline,
} from './editor/setup.js';

// Ce que fait chaque bouton, et quand il s'applique déjà à la sélection
const COMMANDS = {
  heading1: { run: (view) => setHeading(view, 1), active: (state) => state.heading === 1 },
  heading2: { run: (view) => setHeading(view, 2), active: (state) => state.heading === 2 },
  heading3: { run: (view) => setHeading(view, 3), active: (state) => state.heading === 3 },
  heading4: { run: (view) => setHeading(view, 4), active: (state) => state.heading === 4 },
  paragraph: { run: setParagraph, active: (state) => state.paragraph },
  bold: { run: toggleBold, active: (state) => state.bold },
  italic: { run: toggleItalic, active: (state) => state.italic },
  underline: { run: toggleUnderline, active: (state) => state.underline },
  highlight: { active: (state) => state.highlight }, // ouvre les couleurs
  bulletList: { run: toggleBulletList, active: (state) => state.bulletList },
  orderedList: { run: toggleOrderedList, active: (state) => state.orderedList },
  alignLeft: { run: (view) => setAlignment(view, 'left'), active: (state) => state.align === 'left' },
  alignCenter: { run: (view) => setAlignment(view, 'center'), active: (state) => state.align === 'center' },
  alignRight: { run: (view) => setAlignment(view, 'right'), active: (state) => state.align === 'right' },
  blockquote: { run: toggleBlockquote, active: (state) => state.blockquote },
  code: { run: toggleCode, active: (state) => state.code || state.codeBlock },
  rule: { run: insertHorizontalRule },
  callout: { run: insertCallout, active: (state) => state.callout },
  blockStyle: { active: (state) => state.blockStyle, enabled: (state) => state.canStyleBlock }, // ouvre les styles
  link: { active: (state) => state.link },
  image: {},
  undo: { run: doUndo, enabled: (state) => state.canUndo },
  redo: { run: doRedo, enabled: (state) => state.canRedo },
};

/**
 * `getView` rend l'éditeur ouvert, ou null ; `actions` complète les commandes
 * (lien, image). Rend la fonction qui met les boutons à jour.
 */
export function setupToolbar(getView, actions) {
  const wide = document.getElementById('toolbar');
  const compact = document.getElementById('toolbar-compact');
  const buttons = document.querySelectorAll('.toolbar [data-command]');
  const styles = document.querySelectorAll('.toolbar [data-style]');
  const menus = document.querySelectorAll('.toolbar [data-dropdown]');

  // La barre large reste dans la page, sans hauteur, pour savoir si elle tient.
  new ResizeObserver(() => {
    const overflows = wide.scrollWidth > wide.clientWidth;
    if (overflows === !compact.hidden) return;
    wide.classList.toggle('toolbar-measure', overflows);
    wide.inert = overflows;
    compact.hidden = !overflows;
    openMenu(null);
  }).observe(wide);

  function openMenu(name) {
    for (const menu of menus) menu.hidden = menu.dataset.dropdown !== name || !menu.hidden;
  }

  document.addEventListener('click', (e) => {
    if (!e.target.closest('.toolbar-menu, .toolbar-dropdown-wrap')) openMenu(null);
  }, { capture: true });

  function runCommand(e) {
    const button = e.target.closest('button');
    const view = getView();
    if (!button || !view) return;
    const { command, menu, style } = button.dataset;
    if (menu) return openMenu(menu);
    if (style) {
      openMenu(null);
      return toggleBlockStyle(view, style);
    }
    const run = actions[command] ?? COMMANDS[command]?.run;
    if (!run) return;
    openMenu(null);
    run(view);
  }
  wide.addEventListener('click', runCommand);
  compact.addEventListener('click', runCommand);

  for (const box of document.querySelectorAll('.toolbar .color-picker-inline')) {
    setupColorPicker(box, (color) => {
      if (color) setHighlightColor(getView(), color);
      else removeHighlight(getView());
      openMenu(null);
    });
  }

  return () => {
    const view = getView();
    if (!view) return;
    const state = getActiveState(view);
    for (const button of buttons) {
      const { active, enabled } = COMMANDS[button.dataset.command];
      button.classList.toggle('active', !!active?.(state));
      if (enabled) button.disabled = !enabled(state);
    }
    for (const button of styles) {
      button.classList.toggle('active', button.dataset.style === state.blockStyle);
      button.disabled = !state.canStyleBlock;
    }
  };
}
