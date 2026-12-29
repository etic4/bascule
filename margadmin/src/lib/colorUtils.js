/**
 * Utilitaires de conversion et dérivation de couleurs
 * Respecte les principes WCAG pour les contrastes :
 * - Texte normal : 4.5:1 minimum (AA)
 * - Grands textes / composants UI : 3:1 minimum (AA)
 */

export function hexToRgb(hex) {
  const h = hex.replace('#', '');
  return {
    r: parseInt(h.substring(0, 2), 16),
    g: parseInt(h.substring(2, 4), 16),
    b: parseInt(h.substring(4, 6), 16),
  };
}

const NAMED_COLORS_TO_HEX = {
  black: '#000000', white: '#ffffff', red: '#ff0000', green: '#008000',
  blue: '#0000ff', yellow: '#ffff00', orange: '#ffa500', purple: '#800080',
  pink: '#ffc0cb', gray: '#808080', grey: '#808080', brown: '#a52a2a',
  cyan: '#00ffff', magenta: '#ff00ff', lime: '#00ff00', navy: '#000080',
  teal: '#008080', silver: '#c0c0c0', gold: '#ffd700',
};

const HEX_RE = /^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$/;
const RGB_RE = /^rgba?\(\s*(\d{1,3})\s*,\s*(\d{1,3})\s*,\s*(\d{1,3})\s*(?:,\s*[\d.]+\s*)?\)$/i;

function clamp255(n) {
  if (!Number.isFinite(n) || n < 0) return 0;
  if (n > 255) return 255;
  return n;
}

function toHex2(n) {
  return clamp255(n).toString(16).padStart(2, '0');
}

/**
 * Normalise une valeur CSS de couleur vers `#rrggbb` (minuscules, 6 chiffres).
 * Accepte : `#abc`, `#abcdef`, `#abcdefgh` (alpha ignoré), `rgb(r, g, b)`,
 * `rgba(r, g, b, a)` (alpha ignoré), et les noms de couleurs communs.
 * Renvoie `null` si la valeur est invalide, vide, ou hors du jeu supporté.
 *
 * Utilisé comme point de passage unique chaque fois qu'une couleur entre dans
 * le modèle (parseDOM, parser markdown) ou en sort (sérialiseur markdown).
 * Garantit que le markdown final ne contient JAMAIS autre chose que `#rrggbb`.
 *
 * @param {*} value
 * @returns {string|null}
 */
export function normalizeColorToHex(value) {
  if (value == null) return null;
  const v = String(value).trim();
  if (!v) return null;

  const hex = v.match(HEX_RE);
  if (hex) {
    const h = hex[1].toLowerCase();
    if (h.length === 3) return `#${h[0]}${h[0]}${h[1]}${h[1]}${h[2]}${h[2]}`;
    if (h.length === 6) return `#${h}`;
    return `#${h.slice(0, 6)}`;
  }

  const rgb = v.match(RGB_RE);
  if (rgb) {
    const r = parseInt(rgb[1], 10);
    const g = parseInt(rgb[2], 10);
    const b = parseInt(rgb[3], 10);
    if (r > 255 || g > 255 || b > 255) return null;
    return `#${toHex2(r)}${toHex2(g)}${toHex2(b)}`;
  }

  const named = NAMED_COLORS_TO_HEX[v.toLowerCase()];
  if (named) return named;

  return null;
}

export function hexToHsl(hex) {
  const { r, g, b } = hexToRgb(hex);
  const r1 = r / 255, g1 = g / 255, b1 = b / 255;
  const max = Math.max(r1, g1, b1), min = Math.min(r1, g1, b1);
  const l = (max + min) / 2;
  if (max === min) return { h: 0, s: 0, l: l * 100 };
  const d = max - min;
  const s = l > 0.5 ? d / (2 - max - min) : d / (max + min);
  let h;
  if (max === r1) h = ((g1 - b1) / d + (g1 < b1 ? 6 : 0)) / 6;
  else if (max === g1) h = ((b1 - r1) / d + 2) / 6;
  else h = ((r1 - g1) / d + 4) / 6;
  return { h: h * 360, s: s * 100, l: l * 100 };
}

export function hslToHex(h, s, l) {
  s /= 100; l /= 100;
  const a = s * Math.min(l, 1 - l);
  const f = (n) => {
    const k = (n + h / 30) % 12;
    const color = l - a * Math.max(Math.min(k - 3, 9 - k, 1), -1);
    return Math.round(255 * Math.max(0, Math.min(255, color))).toString(16).padStart(2, '0');
  };
  return `#${f(0)}${f(8)}${f(4)}`;
}

/** Luminance relative sRGB (WCAG 2.x) */
function relativeLuminance(hex) {
  const { r, g, b } = hexToRgb(hex);
  const lin = (c) => {
    const s = c / 255;
    return s <= 0.04045 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4;
  };
  return 0.2126 * lin(r) + 0.7152 * lin(g) + 0.0722 * lin(b);
}

/** Ratio de contraste WCAG entre deux couleurs hex */
export function contrastRatio(hex1, hex2) {
  const l1 = relativeLuminance(hex1);
  const l2 = relativeLuminance(hex2);
  const lighter = Math.max(l1, l2), darker = Math.min(l1, l2);
  return (lighter + 0.05) / (darker + 0.05);
}

/**
 * Éclaircit une couleur jusqu'à atteindre un ratio de contraste cible
 * contre un fond sombre. Utilisé pour le thème Lisible (sidebar sombre).
 */
export function lightenForContrast(hex, darkBg, targetRatio = 4.5) {
  const { h, s } = hexToHsl(hex);
  // Désaturer légèrement pour éviter la vibration sur fond sombre
  const desatS = Math.max(s * 0.75, 30);
  // Chercher la luminosité minimale qui atteint le ratio cible
  for (let l = 50; l <= 85; l += 1) {
    const candidate = hslToHex(h, desatS, l);
    if (contrastRatio(candidate, darkBg) >= targetRatio) {
      return candidate;
    }
  }
  // Fallback : blanc cassé
  return hslToHex(h, 20, 80);
}

export function deriveAccentColors(baseHex) {
  const { r, g, b } = hexToRgb(baseHex);
  const { h, s, l } = hexToHsl(baseHex);
  const hoverHex = hslToHex(h, s, Math.max(0, l - 10));
  const lightHex = hslToHex(h, Math.min(100, s * 0.6), 93);
  return {
    accent: baseHex,
    accentHover: hoverHex,
    accentLight: lightHex,
    accentSubtle: `rgba(${r}, ${g}, ${b}, 0.04)`,
    ring: `rgba(${r}, ${g}, ${b}, 0.2)`,
    shadowAccent: `0 2px 12px rgba(${r}, ${g}, ${b}, 0.2)`,
  };
}
