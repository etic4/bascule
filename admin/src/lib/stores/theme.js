/** Thème choisi dans la page Préférences, gardé dans des cookies */
import { deriveAccentColors, lightenForContrast } from '../colorUtils.js';
import { getCookie } from '../cookies.js';

// Comme dans bascule/ui/theme.go
const themes = {
  bascule: { accent: '#C2185B' },
  shadcn: { accent: '#C75300' },
  classique: { accent: '#2563EB', darkBg: '#252542' },
};

export function initTheme() {
  const saved = getCookie('bascule_theme');
  const id = saved in themes ? saved : 'bascule';
  const accent = getCookie(`bascule_accent_${id}`) || themes[id].accent;
  const colors = deriveAccentColors(accent);
  const el = document.documentElement;
  el.classList.add(`theme-${id}`);
  el.style.setProperty('--accent', colors.accent);
  el.style.setProperty('--accent-hover', colors.accentHover);
  el.style.setProperty('--accent-light', colors.accentLight);
  el.style.setProperty('--accent-subtle', colors.accentSubtle);
  el.style.setProperty('--ring', colors.ring);
  el.style.setProperty('--shadow-accent', colors.shadowAccent);
  if (themes[id].darkBg) {
    el.style.setProperty('--sidebar-accent', lightenForContrast(accent, themes[id].darkBg, 4.5));
  }
}
