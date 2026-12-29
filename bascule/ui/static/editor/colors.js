// colors.js — Couleurs du contenu : une seule écriture, #rrggbb.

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
