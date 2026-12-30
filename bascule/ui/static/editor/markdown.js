import {
  MarkdownParser,
  MarkdownSerializer,
  defaultMarkdownParser,
  defaultMarkdownSerializer,
  markdownit,
} from "../vendor/prosemirror.js";
import { schema } from "./schema.js";
import { normalizeColorToHex } from "./colors.js";
import { parseContainerHeader, splitGradientParts } from "./attr-tokenizer.js";

const DEFAULT_HIGHLIGHT_COLOR = "#fef08a";
const DEFAULT_CALLOUT_BG = "#f0f4f8";

// Accepte {#hex}, {rgb(...)} et {rgba(...)} ; tout le reste est ignoré.
// La normalisation en #hex est faite par le tokenHandler.
const HIGHLIGHT_COLOR_ATTR_RE = /^\{(#[0-9a-fA-F]{3,8}|rgba?\([^)]+\))\}/;

// ---------------------------------------------------------------------------
// Markdown-it plugins
// ---------------------------------------------------------------------------

// Plugin: detecte {key="value" ...} apres les tokens image
// Si align="..." est présent, propage l'alignement au paragraph_open parent.
function imageAttrsPlugin(md) {
  md.core.ruler.push("image_attrs", (state) => {
    for (let t = 0; t < state.tokens.length; t++) {
      const token = state.tokens[t];
      if (token.type !== "inline" || !token.children) continue;
      const children = token.children;
      for (let i = 0; i < children.length; i++) {
        if (children[i].type !== "image") continue;
        if (i + 1 < children.length && children[i + 1].type === "text") {
          const text = children[i + 1].content;
          const match = text.match(/^\{([^}]+)\}/);
          if (match) {
            const pairRegex = /([\w-]+)="([^"]*)"/g;
            let pair;
            while ((pair = pairRegex.exec(match[1])) !== null) {
              children[i].attrSet(pair[1], pair[2]);
            }
            children[i + 1].content = text.slice(match[0].length);
            if (!children[i + 1].content) {
              children.splice(i + 1, 1);
            }
          }
        }
        // Propagate align attr to parent paragraph_open
        const align = children[i].attrGet("align");
        if (align && t > 0 && state.tokens[t - 1].type === "paragraph_open") {
          state.tokens[t - 1].attrSet("align", align);
        }
      }
    }
  });
}

// Plugin: ==texte== et ==texte=={#hex} pour le surlignage
function highlightPlugin(md) {
  md.inline.ruler.before("emphasis", "highlight", (state, silent) => {
    const src = state.src;
    const start = state.pos;
    if (src[start] !== "=" || src[start + 1] !== "=") return false;

    // Find closing ==
    const posMax = state.posMax;
    const end = src.indexOf("==", start + 2);
    if (end === -1 || end + 2 > posMax) return false;

    // Parse optional color attribute `{#hex}` or `{rgb(...)}` / `{rgba(...)}`
    // after the closing ==. Invalid values are ignored.
    const afterClose = end + 2;
    const colorMatch = src.slice(afterClose, posMax).match(HIGHLIGHT_COLOR_ATTR_RE);
    const next = afterClose + (colorMatch ? colorMatch[0].length : 0);

    if (silent) {
      state.pos = next;
      return true;
    }

    const openToken = state.push("highlight_open", "mark", 1);
    openToken.meta = { color: colorMatch ? colorMatch[1] : null };

    // Parse inner content as inline markdown
    state.pos = start + 2;
    state.posMax = end;
    state.md.inline.tokenize(state);
    state.posMax = posMax;

    state.push("highlight_close", "mark", -1);

    state.pos = next;
    return true;
  });
}

// Plugin: ++texte++ pour le souligné
function underlinePlugin(md) {
  md.inline.ruler.before("emphasis", "underline", (state, silent) => {
    const src = state.src;
    const start = state.pos;
    if (src[start] !== "+" || src[start + 1] !== "+") return false;

    const posMax = state.posMax;
    const end = src.indexOf("++", start + 2);
    if (end === -1 || end + 2 > posMax) return false;

    if (silent) {
      state.pos = end + 2;
      return true;
    }

    state.push("underline_open", "u", 1);

    state.pos = start + 2;
    state.posMax = end;
    state.md.inline.tokenize(state);
    state.posMax = posMax;

    state.push("underline_close", "u", -1);

    state.pos = end + 2;
    return true;
  });
}

// Plugin: :::name attrs block containers (callouts and styled blocks)
function containerPlugin(md) {
  md.block.ruler.before("fence", "container", (state, startLine, endLine, silent) => {
    const startPos = state.bMarks[startLine] + state.tShift[startLine];
    const maxPos = state.eMarks[startLine];
    const line = state.src.slice(startPos, maxPos);

    if (!line.startsWith(":::")) return false;
    const rest = line.slice(3).trim();
    if (!rest) return false;

    if (silent) return true;

    // Parse name and attrs (paren-aware: `bg=rgb(r, g, b)` is one token).
    const { name, attrs } = parseContainerHeader(rest);

    // Find closing :::
    let nextLine = startLine + 1;
    while (nextLine < endLine) {
      const pos = state.bMarks[nextLine] + state.tShift[nextLine];
      const max = state.eMarks[nextLine];
      const ln = state.src.slice(pos, max).trim();
      if (ln === ":::") break;
      nextLine++;
    }

    // No closing ::: found — don't parse as container
    if (nextLine >= endLine) return false;

    const openToken = state.push("container_open", "div", 1);
    openToken.meta = { name, attrs, options: rest.slice(name.length).trim() };
    openToken.map = [startLine, nextLine];

    // Parse inner content as block tokens
    const oldParentType = state.parentType;
    state.parentType = "container";
    state.md.block.tokenize(state, startLine + 1, nextLine);
    state.parentType = oldParentType;

    state.push("container_close", "div", -1);

    state.line = nextLine + 1;
    return true;
  }, { alt: ["paragraph", "reference", "blockquote", "list"] });
}

// ---------------------------------------------------------------------------
// Configure markdown-it
// ---------------------------------------------------------------------------

const md = markdownit("commonmark", { html: true }).enable("table");
imageAttrsPlugin(md);
highlightPlugin(md);
underlinePlugin(md);
containerPlugin(md);

// ---------------------------------------------------------------------------
// ProseMirror parser
// ---------------------------------------------------------------------------

const cell = {
  block: "table_cell",
  getAttrs(tok) { return { align: tok.attrGet("style")?.replace("text-align:", "") || null }; },
};

/** Description d'une image, sans mise en forme. Pendant de altText() dans pkg/ssg/extensions/plaintext.go. */
function altText(tokens) {
  return tokens.map(({ type, content, children }) => {
    if (type === "softbreak" || type === "hardbreak") return " ";
    if (type === "image") return altText(children);
    return type === "html_inline" ? "" : content;
  }).join("");
}

const customParser = new MarkdownParser(
  schema,
  md,
  {
    ...defaultMarkdownParser.tokens,
    paragraph: {
      block: "paragraph",
      getAttrs(tok) { return { align: tok.attrGet("align") || null }; },
    },
    table: { block: "table" },
    thead: { ignore: true },
    tbody: { ignore: true },
    tr: { block: "table_row" },
    th: cell,
    td: cell,
    image: {
      node: "image",
      getAttrs(tok) {
        return {
          src: tok.attrGet("src"),
          title: tok.attrGet("title") || null,
          alt: altText(tok.children ?? []) || null,
          width: tok.attrGet("width") || null,
          cssFilter: tok.attrGet("filter") || null,
          cssTransform: tok.attrGet("transform") || null,
        };
      },
    },
  }
);

// Container handler: :::callout → callout node, ::: other → styled_block node
customParser.tokenHandlers.container_open = (state, tok) => {
  const { name, attrs, options } = tok.meta;
  if (name === "callout") {
    // Reconstruct gradient from compact format `direction,color1,color2`.
    // splitGradientParts respects parens so rgb(r, g, b) stays grouped.
    let gradient = null;
    if (attrs.gradient) {
      const gParts = splitGradientParts(attrs.gradient);
      if (gParts.length === 3) {
        const c1 = normalizeColorToHex(gParts[1].trim());
        const c2 = normalizeColorToHex(gParts[2].trim());
        if (c1 && c2) {
          gradient = `linear-gradient(${gParts[0].trim().replace(/-/g, " ")}, ${c1}, ${c2})`;
        }
      }
    }
    state.openNode(schema.nodes.callout, {
      bgColor: normalizeColorToHex(attrs.bg) || DEFAULT_CALLOUT_BG,
      textColor: normalizeColorToHex(attrs.text) || null,
      borderColor: normalizeColorToHex(attrs.border) || null,
      bgImage: attrs.bgimage || null,
      gradient,
    });
  } else {
    state.openNode(schema.nodes.styled_block, { name, options });
  }
};

customParser.tokenHandlers.container_close = (state, tok) => {
  state.closeNode();
};

// Highlight: ==texte== → highlight mark.
// Normalise toute couleur lue (y compris rgb/rgba) en #rrggbb.
customParser.tokenHandlers.highlight_open = (state, tok) => {
  const raw = tok.meta?.color;
  const color = normalizeColorToHex(raw) || DEFAULT_HIGHLIGHT_COLOR;
  state.openMark(schema.marks.highlight.create({ color }));
};
customParser.tokenHandlers.highlight_close = (state) => {
  state.closeMark(schema.marks.highlight);
};

// Underline: ++texte++ → underline mark
customParser.tokenHandlers.underline_open = (state) => {
  state.openMark(schema.marks.underline.create());
};
customParser.tokenHandlers.underline_close = (state) => {
  state.closeMark(schema.marks.underline);
};

// Balise HTML dans le texte : gardée telle quelle, comme les blocs HTML inconnus.
customParser.tokenHandlers.html_inline = (state, tok) => {
  state.addText(tok.content);
};

// Le contenu d'un bloc aligné est du markdown. Le lire comme du texte brut
// ferait échapper ses caractères spéciaux une fois de plus à chaque
// enregistrement : * → \* → \\\*…
function parseInline(state, text) {
  for (const tok of md.parseInline(text.trim(), {})) state.parseTokens(tok.children);
}

// HTML block: only aligned paragraphs and headings (text-align)
customParser.tokenHandlers.html_block = (state, tok) => {
  const html = tok.content.trim();

  // <h1-6 style="text-align: center|right|left">...</h1-6>
  const hMatch = html.match(/^<h([1-6])(?:\s+style="text-align:\s*(center|right|left)")?\s*>([\s\S]*?)<\/h\1>$/);
  if (hMatch) {
    state.openNode(schema.nodes.heading, { level: parseInt(hMatch[1]), align: hMatch[2] || null });
    parseInline(state, hMatch[3]);
    state.closeNode();
    return;
  }

  // <p style="text-align: ...">...</p>
  const pMatch = html.match(/^<p(?:\s+style="text-align:\s*(center|right|left)")?\s*>([\s\S]*?)<\/p>$/);
  if (pMatch) {
    state.openNode(schema.nodes.paragraph, { align: pMatch[1] || null });
    parseInline(state, pMatch[2]);
    state.closeNode();
    return;
  }

  // Fallback : insérer le HTML brut comme texte dans un paragraphe
  state.openNode(schema.nodes.paragraph, {});
  state.addText(html);
  state.closeNode();
};

// ---------------------------------------------------------------------------
// ProseMirror serializer
// ---------------------------------------------------------------------------

// Maps an image node to its parent paragraph's alignment (avoids global mutable state).
const imageAlignMap = new WeakMap();

const DELIMITERS = { left: ":---", center: ":---:", right: "---:" };

/** Écrit une ligne de tableau ; `write` ajoute le contenu de chaque colonne. */
function writeRow(state, width, write) {
  state.write("|");
  for (let column = 0; column < width; column++) {
    state.out += " ";
    write(column);
    state.out += " |";
  }
}

/** Dans une cellule, « | » est toujours échappé, même dans du code. */
function writeCell(state, cell) {
  const start = state.out.length;
  state.renderInline(cell, false);
  const text = state.out.slice(start).replace(/\s*\n\s*/g, " ").replace(/\|/g, "\\|");
  state.out = state.out.slice(0, start) + text;
}

const customSerializer = new MarkdownSerializer(
  {
    ...defaultMarkdownSerializer.nodes,
    paragraph(state, node) {
      const align = node.attrs.align && node.attrs.align !== "left" ? node.attrs.align : null;
      // Image-only aligned paragraph: embed alignment in image attrs instead of wrapping in HTML
      if (align && node.childCount === 1 && node.firstChild.type === schema.nodes.image) {
        imageAlignMap.set(node.firstChild, align);
        state.renderInline(node);
        state.closeBlock(node);
      } else if (align) {
        state.write(`<p style="text-align: ${align}">`);
        state.renderInline(node);
        state.write("</p>");
        state.closeBlock(node);
      } else {
        state.renderInline(node);
        state.closeBlock(node);
      }
    },
    heading(state, node) {
      if (node.attrs.align && node.attrs.align !== "left") {
        state.write(`<h${node.attrs.level} style="text-align: ${node.attrs.align}">`);
        state.renderInline(node, false);
        state.write(`</h${node.attrs.level}>`);
        state.closeBlock(node);
      } else {
        state.write(state.repeat("#", node.attrs.level) + " ");
        state.renderInline(node, false);
        state.closeBlock(node);
      }
    },
    image(state, node) {
      const { src, alt, title, width, cssFilter, cssTransform } = node.attrs;
      state.write("![" + state.esc(alt || "") + "](" + src +
        (title ? ` "${title.replace(/"/g, '\\"')}"` : "") + ")");
      const attrParts = [];
      if (width) attrParts.push(`width="${width}"`);
      if (cssFilter) attrParts.push(`filter="${cssFilter}"`);
      if (cssTransform) attrParts.push(`transform="${cssTransform}"`);
      const imgAlign = imageAlignMap.get(node);
      if (imgAlign) attrParts.push(`align="${imgAlign}"`);
      if (attrParts.length > 0) {
        state.write("{" + attrParts.join(" ") + "}");
      }
    },
    callout(state, node) {
      const parts = [":::callout"];
      // Filet de sécurité : tout ce qui sort est forcé en #hex. Si une valeur
      // est invalide (rgb non-parseable, nom inconnu), l'attribut est omis ;
      // le callout retombera sur ses valeurs par défaut au re-parse.
      const bg = normalizeColorToHex(node.attrs.bgColor);
      if (bg) parts.push(`bg=${bg}`);
      const text = normalizeColorToHex(node.attrs.textColor);
      if (text) parts.push(`text=${text}`);
      const border = normalizeColorToHex(node.attrs.borderColor);
      if (border) parts.push(`border=${border}`);
      if (node.attrs.bgImage) parts.push(`bgimage=${node.attrs.bgImage}`);
      if (node.attrs.gradient) {
        // `linear-gradient(<dir>, <c1>, <c2>)` → compact `dir,c1,c2`.
        // Découpe en respectant les parenthèses pour préserver rgb() interne.
        const m = node.attrs.gradient.match(/^linear-gradient\((.+)\)$/);
        if (m) {
          const gParts = splitGradientParts(m[1]);
          if (gParts.length === 3) {
            const dir = gParts[0].trim().replace(/\s+/g, "-");
            const c1 = normalizeColorToHex(gParts[1].trim());
            const c2 = normalizeColorToHex(gParts[2].trim());
            if (dir && c1 && c2) parts.push(`gradient=${dir},${c1},${c2}`);
          }
        }
      }
      state.write(parts.join(" ") + "\n");
      state.renderContent(node);
      state.write(":::");
      state.closeBlock(node);
    },
    styled_block(state, node) {
      const { name, options } = node.attrs;
      state.write(`::: ${name}${options ? ` ${options}` : ""}\n`);
      state.renderContent(node);
      state.write(":::");
      state.closeBlock(node);
    },
    table(state, node) {
      const rows = [];
      let width = 0;
      node.forEach((row) => {
        rows.push(row);
        width = Math.max(width, row.childCount);
      });
      rows.forEach((row, i) => {
        if (i) state.out += "\n";
        writeRow(state, width, (column) => {
          if (column < row.childCount) writeCell(state, row.child(column));
        });
        if (i) return;
        state.out += "\n";
        writeRow(state, width, (column) => {
          state.out += DELIMITERS[row.maybeChild(column)?.attrs.align] ?? "---";
        });
      });
      state.closeBlock(node);
    },
  },
  {
    ...defaultMarkdownSerializer.marks,
    underline: { open: "++", close: "++" },
    highlight: {
      open: "==",
      close(_, mark) {
        // Filet de sécurité : force le format `#hex`. Si la mark porte par accident
        // une valeur non-hex (ex. rgb de l'ancien code), normalizeColorToHex la
        // convertit ; si elle est invalide, on omet l'attribut et on retombe sur
        // le jaune par défaut au re-parse. Le markdown ne contient JAMAIS de rgb().
        const hex = normalizeColorToHex(mark.attrs.color);
        return hex && hex !== DEFAULT_HIGHLIGHT_COLOR ? `=={${hex}}` : "==";
      },
    },
  }
);

/**
 * Parse un string markdown en document ProseMirror
 * @param {string} markdown
 * @returns {import("../vendor/prosemirror.js").Node}
 */
export function parseMarkdown(markdown) {
  return customParser.parse(markdown || "");
}

/**
 * Sérialise un document ProseMirror en markdown
 * @param {import("../vendor/prosemirror.js").Node} doc
 * @returns {string}
 */
export function serializeMarkdown(doc) {
  return customSerializer.serialize(doc);
}
