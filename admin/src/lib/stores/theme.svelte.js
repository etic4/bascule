import { deriveAccentColors, lightenForContrast } from '../colorUtils.js';
import { getCookie, removeCookie, setCookie } from '../cookies.js';

const THEME_COOKIE = 'bascule_theme';
const accentCookie = (id) => `bascule_accent_${id}`;

/**
 * Thèmes — toutes les couleurs d'accent et presets respectent WCAG AA :
 * - 4.5:1 minimum sur fond blanc (#FFF) pour le texte normal
 * - Pour le thème Classique, une variante éclaircie est calculée
 *   automatiquement pour le texte d'accent sur fond sombre (#252542)
 */
const themes = [
  {
    id: 'bascule',
    labelKey: 'theme_bascule',
    defaultAccent: '#C2185B',   // 5.87:1 — rose profond
    presets: ['#C2185B', '#7B1FA2', '#0277BD', '#BF360C'],
    // deep rose / deep purple / ocean blue / burnt orange — tous ≥ 4.5:1
  },
  {
    id: 'shadcn',
    labelKey: 'theme_shadcn',
    defaultAccent: '#C75300',   // 4.50:1 — orange pur, accessible
    presets: ['#C75300', '#C44D00', '#B35A1F', '#A0522D'],
    // pure orange / tangerine / terracotta / sienna — tous ≥ 4.5:1
  },
  {
    id: 'classique',
    labelKey: 'theme_classique',
    defaultAccent: '#2563EB',   // 5.17:1 sur blanc — bleu vif
    presets: ['#2563EB', '#0F766E', '#7C3AED', '#DC2626'],
    // blue / deep teal / violet / red — tous ≥ 4.5:1 sur blanc
    // variantes éclaircie calculées pour le fond sombre de la sidebar
    darkBg: '#252542',
  },
];

let currentTheme = $state('bascule');
let customAccents = $state({ bascule: null, shadcn: null, classique: null });

function getEffectiveAccent() {
  const theme = themes.find(t => t.id === currentTheme);
  return customAccents[currentTheme] || theme.defaultAccent;
}

function applyTheme() {
  const el = document.documentElement;
  // Remove all theme classes
  themes.forEach(t => el.classList.remove(`theme-${t.id}`));
  // Add current (skip for default)
  if (currentTheme !== 'bascule') {
    el.classList.add(`theme-${currentTheme}`);
  }
  // Apply accent-derived custom properties
  const accent = getEffectiveAccent();
  const colors = deriveAccentColors(accent);
  el.style.setProperty('--accent', colors.accent);
  el.style.setProperty('--accent-hover', colors.accentHover);
  el.style.setProperty('--accent-light', colors.accentLight);
  el.style.setProperty('--accent-subtle', colors.accentSubtle);
  el.style.setProperty('--ring', colors.ring);
  el.style.setProperty('--shadow-accent', colors.shadowAccent);

  // Pour le thème Lisible : calculer une variante d'accent éclaircie
  // pour le texte sur fond sombre (sidebar/statusbar)
  const themeDef = themes.find(t => t.id === currentTheme);
  if (themeDef.darkBg) {
    const sidebarAccent = lightenForContrast(accent, themeDef.darkBg, 4.5);
    el.style.setProperty('--sidebar-accent', sidebarAccent);
  } else {
    el.style.removeProperty('--sidebar-accent');
  }
}

function persist() {
  setCookie(THEME_COOKIE, currentTheme);
  for (const [id, accent] of Object.entries(customAccents)) {
    if (accent) setCookie(accentCookie(id), accent);
    else removeCookie(accentCookie(id));
  }
}

export function initTheme() {
  const saved = getCookie(THEME_COOKIE);
  if (themes.find(t => t.id === saved)) currentTheme = saved;
  customAccents = Object.fromEntries(themes.map(t => [t.id, getCookie(accentCookie(t.id))]));
  applyTheme();
}

export function getThemeState() {
  return {
    get currentTheme() { return currentTheme; },
    get customAccents() { return customAccents; },
    get effectiveAccent() { return getEffectiveAccent(); },
  };
}

export function setTheme(id) {
  if (!themes.find(t => t.id === id)) return;
  currentTheme = id;
  applyTheme();
  persist();
}

export function setCustomAccent(hex) {
  customAccents = { ...customAccents, [currentTheme]: hex };
  applyTheme();
  persist();
}

export function resetAccent() {
  customAccents = { ...customAccents, [currentTheme]: null };
  applyTheme();
  persist();
}

export function getThemes() {
  return themes;
}
