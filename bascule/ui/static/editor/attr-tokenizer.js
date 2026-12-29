/**
 * Tokenizers partagés pour les blocs `:::callout ...` et les gradients.
 *
 * Le découpage naïf via `String.split` casse sur les valeurs contenant des
 * espaces ou des virgules entre parenthèses (ex. `rgb(226, 232, 240)`). Ces
 * helpers respectent la profondeur de parenthèses et les guillemets doubles,
 * pour que les couleurs `rgb(...)` trouvées dans du contenu existant soient
 * lisibles et auto-réparables lors du prochain save.
 */

/**
 * Parse une ligne `:::name key=value key2="value 2" key3=rgb(r, g, b) ...`.
 * Respecte la balance `(...)` et les `"..."`. Les guillemets sont retirés.
 *
 * @param {string} rest  partie après `:::`
 * @returns {{ name: string, attrs: Record<string, string> }}
 */
export function parseContainerHeader(rest) {
  const attrs = {};
  let i = 0;
  const n = rest.length;

  const skipSpaces = () => { while (i < n && /\s/.test(rest[i])) i++; };

  skipSpaces();
  const nameStart = i;
  while (i < n && !/\s/.test(rest[i])) i++;
  const name = rest.slice(nameStart, i);

  while (i < n) {
    skipSpaces();
    if (i >= n) break;

    const keyStart = i;
    while (i < n && rest[i] !== "=" && !/\s/.test(rest[i])) i++;
    if (i >= n || rest[i] !== "=") continue;
    const key = rest.slice(keyStart, i);
    i++; // skip '='

    const valStart = i;
    let paren = 0;
    let inQuote = false;
    while (i < n) {
      const c = rest[i];
      if (c === '"') { inQuote = !inQuote; i++; continue; }
      if (inQuote) { i++; continue; }
      if (c === "(") { paren++; i++; continue; }
      if (c === ")") { paren = Math.max(0, paren - 1); i++; continue; }
      if (/\s/.test(c) && paren === 0) break;
      i++;
    }
    let val = rest.slice(valStart, i);
    if (val.length >= 2 && val[0] === '"' && val[val.length - 1] === '"') {
      val = val.slice(1, -1);
    }
    if (key) attrs[key] = val;
  }

  return { name, attrs };
}

/**
 * Extrait le contenu d'un appel `prefix(...)` en respectant la balance des
 * parenthèses. Utile pour récupérer un `linear-gradient(...)` qui contient lui-
 * même des `rgb(...)`. Retourne le contenu entre les parenthèses équilibrées,
 * ou `null` si non trouvé.
 *
 * @param {string} source  la chaîne où chercher
 * @param {string} prefix  par ex. "linear-gradient("
 * @returns {string|null}
 */
export function extractBalanced(source, prefix) {
  const start = source.indexOf(prefix);
  if (start === -1) return null;
  let i = start + prefix.length;
  let paren = 1;
  const contentStart = i;
  while (i < source.length) {
    const c = source[i];
    if (c === "(") paren++;
    else if (c === ")") {
      paren--;
      if (paren === 0) return source.slice(contentStart, i);
    }
    i++;
  }
  return null;
}

/**
 * Découpe une valeur de gradient `direction, color1, color2` sur les virgules
 * hors parenthèses. `rgb(226, 232, 240)` reste groupé.
 *
 * @param {string} s
 * @returns {string[]}
 */
export function splitGradientParts(s) {
  const parts = [];
  let current = "";
  let paren = 0;
  for (let i = 0; i < s.length; i++) {
    const c = s[i];
    if (c === "(") { paren++; current += c; continue; }
    if (c === ")") { paren = Math.max(0, paren - 1); current += c; continue; }
    if (c === "," && paren === 0) {
      parts.push(current);
      current = "";
      continue;
    }
    current += c;
  }
  parts.push(current);
  return parts;
}
