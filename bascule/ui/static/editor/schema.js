import { Schema, markdownSchema as defaultSchema } from "../vendor/prosemirror.js";
import { normalizeColorToHex } from "./colors.js";
import { splitGradientParts, extractBalanced } from "./attr-tokenizer.js";

const DEFAULT_HIGHLIGHT_COLOR = "#fef08a";
const DEFAULT_CALLOUT_BG = "#f0f4f8";

// Convertit toute valeur DOM/utilisateur en #rrggbb, sinon retourne fallback.
// Utilisé à chaque parseDOM pour garantir qu'aucun rgb(...) ne rentre dans l'état.
function normalizeOr(value, fallback) {
  const normalized = normalizeColorToHex(value);
  return normalized || fallback;
}

// Ajouter les marks custom
const customMarks = defaultSchema.spec.marks
  .addToEnd("underline", {
    parseDOM: [{ tag: "u" }, { style: "text-decoration=underline" }],
    toDOM() { return ["u", 0]; },
  })
  .addToEnd("highlight", {
    attrs: { color: { default: DEFAULT_HIGHLIGHT_COLOR } },
    parseDOM: [{
      tag: "mark",
      getAttrs(dom) {
        return { color: normalizeOr(dom.style.backgroundColor, DEFAULT_HIGHLIGHT_COLOR) };
      },
    }],
    toDOM(node) { return ["mark", { style: `background-color: ${node.attrs.color}` }, 0]; },
  });

// Étendre paragraph et heading avec l'attribut "align"
const customNodes = defaultSchema.spec.nodes
  .update("paragraph", {
    ...defaultSchema.spec.nodes.get("paragraph"),
    attrs: { align: { default: null } },
    parseDOM: [{
      tag: "p",
      getAttrs(dom) {
        return { align: dom.getAttribute("data-align") || dom.style?.textAlign || null };
      },
    }],
    toDOM(node) {
      const attrs = node.attrs.align ? { "data-align": node.attrs.align } : {};
      return ["p", attrs, 0];
    },
  })
  .update("heading", {
    ...defaultSchema.spec.nodes.get("heading"),
    attrs: { level: { default: 1 }, align: { default: null } },
    parseDOM: [1, 2, 3, 4, 5, 6].map(level => ({
      tag: `h${level}`,
      attrs: { level },
      getAttrs(dom) {
        return { level, align: dom.getAttribute("data-align") || null };
      },
    })),
    toDOM(node) {
      const attrs = node.attrs.align ? { "data-align": node.attrs.align } : {};
      return [`h${node.attrs.level}`, attrs, 0];
    },
  })
  .update("image", {
    ...defaultSchema.spec.nodes.get("image"),
    attrs: {
      src: {},
      alt: { default: "" },
      title: { default: null },
      width: { default: null },
      cssFilter: { default: null },
      cssTransform: { default: null },
    },
    parseDOM: [{
      tag: "img[src]",
      getAttrs(dom) {
        const style = dom.getAttribute("style") || "";
        const widthMatch = style.match(/(?:^|;\s*)width:\s*([^;]+)/);
        const filterMatch = style.match(/filter:\s*([^;]+)/);
        const transformMatch = style.match(/transform:\s*([^;]+)/);
        return {
          src: dom.getAttribute("src"),
          alt: dom.getAttribute("alt") || "",
          title: dom.getAttribute("title") || null,
          width: widthMatch?.[1]?.trim() || dom.getAttribute("width") || null,
          cssFilter: filterMatch?.[1]?.trim() || null,
          cssTransform: transformMatch?.[1]?.trim() || null,
        };
      },
    }],
    toDOM(node) {
      const styleParts = [];
      if (node.attrs.width) styleParts.push(`width: ${node.attrs.width}`);
      if (node.attrs.cssFilter) styleParts.push(`filter: ${node.attrs.cssFilter}`);
      if (node.attrs.cssTransform) styleParts.push(`transform: ${node.attrs.cssTransform}`);
      return ["img", {
        src: node.attrs.src,
        alt: node.attrs.alt || "",
        title: node.attrs.title || undefined,
        class: "pm-image",
        style: styleParts.length > 0 ? styleParts.join("; ") : undefined,
      }];
    },
  })
  .addBefore("horizontal_rule", "callout", {
    attrs: {
      bgColor: { default: DEFAULT_CALLOUT_BG },
      textColor: { default: null },
      borderColor: { default: null },
      bgImage: { default: null },
      gradient: { default: null },
    },
    content: "block+",
    group: "block",
    defining: true,
    parseDOM: [{
      tag: "div.callout",
      getAttrs(dom) {
        const style = dom.getAttribute("style") || "";
        const bgImageMatch = style.match(/background-image:\s*url\(["']?([^"')]+)["']?\)/);
        // extractBalanced respecte la balance des parenthèses, donc un gradient
        // contenant `rgb(...)` est correctement capturé (contrairement à un
        // regex [^)]+ qui couperait à la première ')' interne).
        const gradientInner = extractBalanced(style, "linear-gradient(");
        let gradient = null;
        if (gradientInner) {
          const parts = splitGradientParts(gradientInner);
          if (parts.length === 3) {
            const c1 = normalizeColorToHex(parts[1]);
            const c2 = normalizeColorToHex(parts[2]);
            if (c1 && c2) gradient = `linear-gradient(${parts[0].trim()}, ${c1}, ${c2})`;
          }
        }
        return {
          bgColor: normalizeOr(dom.style.backgroundColor, DEFAULT_CALLOUT_BG),
          textColor: normalizeColorToHex(dom.style.color) || null,
          borderColor: normalizeColorToHex(dom.style.borderLeftColor) || null,
          bgImage: bgImageMatch?.[1] || null,
          gradient,
        };
      },
    }],
    toDOM(node) {
      const parts = [];
      if (node.attrs.bgColor) parts.push(`background-color: ${node.attrs.bgColor}`);
      if (node.attrs.textColor) parts.push(`color: ${node.attrs.textColor}`);
      if (node.attrs.borderColor) parts.push(`border-left: 3px solid ${node.attrs.borderColor}`);
      const bgImages = [];
      if (node.attrs.gradient) bgImages.push(node.attrs.gradient);
      if (node.attrs.bgImage) bgImages.push(`url(${node.attrs.bgImage})`);
      if (bgImages.length) {
        parts.push(`background-image: ${bgImages.join(", ")}`);
        if (node.attrs.bgImage) {
          parts.push("background-size: cover");
          parts.push("background-position: center");
        }
      }
      return ["div", { class: "callout", style: parts.join("; ") }, 0];
    },
  })
  // ::: nom — un des [[block_styles]] de site.toml, ou un nom que le site ne connaît pas.
  .addBefore("horizontal_rule", "styled_block", {
    attrs: { name: {}, options: { default: "" } }, // options : ce qui suit le nom
    content: "block+",
    group: "block",
    defining: true,
    parseDOM: [{
      tag: "div[data-block-style]",
      getAttrs(dom) {
        return { name: dom.dataset.blockStyle, options: dom.dataset.options || "" };
      },
    }],
    toDOM(node) {
      const { name, options } = node.attrs;
      return ["div", { class: "styled-block", "data-block-style": name, "data-options": options || undefined, "data-label": name }, 0];
    },
  })
  .addBefore("horizontal_rule", "table", {
    content: "table_row+",
    group: "block",
    isolating: true,
    parseDOM: [{ tag: "table" }],
    toDOM() { return ["table", ["tbody", 0]]; },
  })
  .addBefore("horizontal_rule", "table_row", {
    content: "table_cell+",
    parseDOM: [{ tag: "tr" }],
    toDOM() { return ["tr", 0]; },
  })
  .addBefore("horizontal_rule", "table_cell", {
    attrs: { align: { default: null } },
    content: "(text | image)*", // une cellule Markdown tient sur une ligne
    isolating: true,
    parseDOM: [{
      tag: "td, th",
      getAttrs(dom) { return { align: dom.style.textAlign || null }; },
      contentElement: withoutBlocks,
    }],
    toDOM(node) {
      return ["td", node.attrs.align ? { style: `text-align: ${node.attrs.align}` } : {}, 0];
    },
  });

/** Contenu d'une cellule collée d'ailleurs, sans ses paragraphes ni ses listes. */
function withoutBlocks(cell) {
  const copy = cell.cloneNode(true);
  for (const block of copy.querySelectorAll("p, div, ul, ol, li, h1, h2, h3, h4, h5, h6, blockquote, pre, br, hr, table, thead, tbody, tr, td, th")) {
    block.replaceWith(...block.childNodes, " ");
  }
  return copy;
}

export const schema = new Schema({ nodes: customNodes, marks: customMarks });
