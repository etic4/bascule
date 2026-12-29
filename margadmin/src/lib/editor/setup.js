import { EditorState, Plugin } from "prosemirror-state";
import { EditorView } from "prosemirror-view";
import { schema } from "./schema.js";
import { keymap } from "prosemirror-keymap";
import { baseKeymap, toggleMark, setBlockType, wrapIn, lift } from "prosemirror-commands";
import { history, undo, redo } from "prosemirror-history";
import {
  inputRules,
  wrappingInputRule,
  textblockTypeInputRule,
  smartQuotes,
  emDash,
  ellipsis,
} from "prosemirror-inputrules";
import { imagePlugin } from "./imagePlugin.js";
import { ImageNodeView } from "./imageNodeView.js";
import { CalloutNodeView } from "./calloutNodeView.js";

/**
 * Crée les input rules pour le markdown
 */
function buildInputRules() {
  const rules = [...smartQuotes, ellipsis, emDash];

  // > blockquote
  rules.push(wrappingInputRule(/^\s*>\s$/, schema.nodes.blockquote));

  // 1. ordered list
  rules.push(
    wrappingInputRule(
      /^(\d+)\.\s$/,
      schema.nodes.ordered_list,
      (match) => ({ order: +match[1] }),
      (match, node) => node.childCount + node.attrs.order === +match[1],
    ),
  );

  // - or * bullet list
  rules.push(wrappingInputRule(/^\s*([-*])\s$/, schema.nodes.bullet_list));

  // # heading
  rules.push(
    textblockTypeInputRule(/^(#{1,6})\s$/, schema.nodes.heading, (match) => ({
      level: match[1].length,
    })),
  );

  // ``` code block
  rules.push(textblockTypeInputRule(/^```$/, schema.nodes.code_block));

  return inputRules({ rules });
}

/**
 * Crée un EditorView ProseMirror dans l'élément donné
 * @param {HTMLElement} element
 * @param {import("prosemirror-model").Node} doc
 * @param {(state: EditorState) => void} onUpdate
 * @returns {EditorView}
 */
export function getActiveState(view) {
  const { state } = view;
  const { from, $from, to } = state.selection;

  const markActive = (type) => {
    if (state.selection.empty)
      return !!type.isInSet(state.storedMarks || $from.marks());
    return state.doc.rangeHasMark(from, to, type);
  };

  const parentNode = $from.parent;
  const hasAncestor = (nodeType) => {
    for (let d = $from.depth; d > 0; d--) {
      if ($from.node(d).type === nodeType) return true;
    }
    return false;
  };

  return {
    bold: markActive(schema.marks.strong),
    italic: markActive(schema.marks.em),
    underline: markActive(schema.marks.underline),
    code: markActive(schema.marks.code),
    link: markActive(schema.marks.link),
    highlight: markActive(schema.marks.highlight),
    heading: parentNode.type === schema.nodes.heading ? parentNode.attrs.level : 0,
    paragraph: parentNode.type === schema.nodes.paragraph,
    blockquote: hasAncestor(schema.nodes.blockquote),
    bulletList: hasAncestor(schema.nodes.bullet_list),
    orderedList: hasAncestor(schema.nodes.ordered_list),
    codeBlock: parentNode.type === schema.nodes.code_block,
    callout: hasAncestor(schema.nodes.callout),
    align: parentNode.attrs?.align || null,
    canUndo: undo(state),
    canRedo: redo(state),
  };
}

export function createEditor(element, doc, onUpdate, onTransaction, extraPlugins = [], options = {}) {
  const state = EditorState.create({
    doc,
    plugins: [
      buildInputRules(),
      imagePlugin(),
      ...extraPlugins,
      keymap({
        "Mod-z": undo,
        "Mod-y": redo,
        "Mod-Shift-z": redo,
        "Mod-b": toggleMark(schema.marks.strong),
        "Mod-i": toggleMark(schema.marks.em),
        "Mod-`": toggleMark(schema.marks.code),
        "Mod-u": toggleMark(schema.marks.underline),
      }),
      keymap(baseKeymap),
      history(),
    ],
  });

  const view = new EditorView(element, {
    state,
    nodeViews: {
      image(node, view, getPos) {
        return new ImageNodeView(node, view, getPos, options.onImageEdit);
      },
      callout(node, view, getPos) {
        return new CalloutNodeView(node, view, getPos, options.onCalloutEdit);
      },
    },
    dispatchTransaction(transaction) {
      const newState = view.state.apply(transaction);
      view.updateState(newState);
      if (transaction.docChanged && onUpdate) {
        onUpdate(newState);
      }
      if (onTransaction) onTransaction();
    },
  });

  return view;
}

export function createReadOnlyEditor(element, doc) {
  const state = EditorState.create({ doc, plugins: [] });

  return new EditorView(element, {
    state,
    editable: () => false,
    nodeViews: {
      image(node, view, getPos) {
        return new ImageNodeView(node, view, getPos, null);
      },
      callout(node, view, getPos) {
        return new CalloutNodeView(node, view, getPos, null);
      },
    },
  });
}

// --- Commandes toolbar exportées ---

export function toggleBold(view) {
  toggleMark(schema.marks.strong)(view.state, view.dispatch);
  view.focus();
}

export function toggleItalic(view) {
  toggleMark(schema.marks.em)(view.state, view.dispatch);
  view.focus();
}

export function toggleCode(view) {
  toggleMark(schema.marks.code)(view.state, view.dispatch);
  view.focus();
}

export function toggleUnderline(view) {
  toggleMark(schema.marks.underline)(view.state, view.dispatch);
  view.focus();
}

export function setHeading(view, level) {
  setBlockType(schema.nodes.heading, { level })(view.state, view.dispatch);
  view.focus();
}

export function setParagraph(view) {
  setBlockType(schema.nodes.paragraph)(view.state, view.dispatch);
  view.focus();
}

export function toggleBlockquote(view) {
  const blockquoteType = schema.nodes.blockquote;
  const { $from } = view.state.selection;
  for (let d = $from.depth; d > 0; d--) {
    if ($from.node(d).type === blockquoteType) {
      lift(view.state, view.dispatch);
      view.focus();
      return;
    }
  }
  wrapIn(blockquoteType)(view.state, view.dispatch);
  view.focus();
}

export function toggleBulletList(view) {
  wrapIn(schema.nodes.bullet_list)(view.state, view.dispatch);
  view.focus();
}

export function toggleOrderedList(view) {
  wrapIn(schema.nodes.ordered_list)(view.state, view.dispatch);
  view.focus();
}

export function insertHorizontalRule(view) {
  const { tr } = view.state;
  tr.replaceSelectionWith(schema.nodes.horizontal_rule.create());
  view.dispatch(tr);
  view.focus();
}

export function insertLink(view, href, title, text) {
  if (!href) return;
  const { from, to } = view.state.selection;
  const mark = schema.marks.link.create({ href, title: title || null });
  let tr;
  if (text && text !== view.state.doc.textBetween(from, to)) {
    tr = view.state.tr.replaceWith(from, to, schema.text(text, [mark]));
  } else {
    tr = view.state.tr.addMark(from, to, mark);
  }
  view.dispatch(tr);
  view.focus();
}

export function getLinkAtCursor(view) {
  const { $from } = view.state.selection;
  const linkType = schema.marks.link;
  const marks = $from.marks();
  const linkMark = linkType.isInSet(marks);
  if (!linkMark) return null;

  // Extend range to cover the full marked text
  let from = $from.pos;
  let to = $from.pos;
  const parent = $from.parent;
  const parentStart = $from.start();

  parent.forEach((node, offset) => {
    const nodeStart = parentStart + offset;
    const nodeEnd = nodeStart + node.nodeSize;
    if (linkType.isInSet(node.marks) && nodeStart <= $from.pos && nodeEnd >= $from.pos) {
      from = nodeStart;
      to = nodeEnd;
    }
  });

  return { href: linkMark.attrs.href, title: linkMark.attrs.title || "", from, to };
}

export function removeLink(view, from, to) {
  view.dispatch(view.state.tr.removeMark(from, to, schema.marks.link));
  view.focus();
}

export function linkPlugin(onLinkClick) {
  return new Plugin({
    props: {
      handleClick(view, pos, event) {
        const $pos = view.state.doc.resolve(pos);
        const linkType = schema.marks.link;
        const linkMark = linkType.isInSet($pos.marks());
        if (!linkMark) return false;

        // Find full range of the link mark
        let from = pos;
        let to = pos;
        const parent = $pos.parent;
        const parentStart = $pos.start();

        parent.forEach((node, offset) => {
          const nodeStart = parentStart + offset;
          const nodeEnd = nodeStart + node.nodeSize;
          if (linkType.isInSet(node.marks) && nodeStart <= pos && nodeEnd >= pos) {
            from = nodeStart;
            to = nodeEnd;
          }
        });

        const coords = view.coordsAtPos(pos);
        onLinkClick({
          href: linkMark.attrs.href,
          title: linkMark.attrs.title || "",
          from,
          to,
          coords: { top: coords.bottom, left: coords.left },
        });
        return true;
      },
    },
  });
}

export function insertImage(view, src, alt = "") {
  const node = schema.nodes.image.create({ src, alt });
  const tr = view.state.tr.replaceSelectionWith(node);
  view.dispatch(tr);
  view.focus();
}

export function setAlignment(view, align) {
  const { state, dispatch } = view;
  const { from, to } = state.selection;
  const tr = state.tr;
  state.doc.nodesBetween(from, to, (node, pos) => {
    if (node.type.name === "paragraph" || node.type.name === "heading") {
      const newAlign = node.attrs.align === align ? null : align;
      tr.setNodeMarkup(pos, null, { ...node.attrs, align: newAlign });
    }
  });
  dispatch(tr);
  view.focus();
}

// Idempotent : N appels avec la même couleur = un seul appel ; N avec des
// couleurs différentes = la dernière gagne. Nécessaire parce que
// <input type="color"> émet plusieurs events `input` pendant l'interaction
// avec le picker natif.
export function setHighlightColor(view, color) {
  const { from, to } = view.state.selection;
  if (from === to) return;
  const mark = schema.marks.highlight;
  const tr = view.state.tr.removeMark(from, to, mark).addMark(from, to, mark.create({ color }));
  view.dispatch(tr);
  view.focus();
}

export function removeHighlight(view) {
  const { from, to } = view.state.selection;
  view.dispatch(view.state.tr.removeMark(from, to, schema.marks.highlight));
  view.focus();
}

export function insertCallout(view, attrs = {}) {
  const calloutType = schema.nodes.callout;
  const { $from } = view.state.selection;

  // If already in a callout, unwrap (lift)
  for (let d = $from.depth; d > 0; d--) {
    if ($from.node(d).type === calloutType) {
      lift(view.state, view.dispatch);
      view.focus();
      return;
    }
  }

  // Wrap selection in a callout
  wrapIn(calloutType, attrs)(view.state, view.dispatch);
  view.focus();
}

export function updateCalloutAttrs(view, attrs) {
  const { $from } = view.state.selection;
  const calloutType = schema.nodes.callout;
  for (let d = $from.depth; d > 0; d--) {
    if ($from.node(d).type === calloutType) {
      const pos = $from.before(d);
      const tr = view.state.tr.setNodeMarkup(pos, null, { ...$from.node(d).attrs, ...attrs });
      view.dispatch(tr);
      view.focus();
      return;
    }
  }
}

export function getCalloutAttrs(view) {
  const { $from } = view.state.selection;
  const calloutType = schema.nodes.callout;
  for (let d = $from.depth; d > 0; d--) {
    if ($from.node(d).type === calloutType) {
      return $from.node(d).attrs;
    }
  }
  return null;
}

export function doUndo(view) {
  undo(view.state, view.dispatch);
  view.focus();
}

export function doRedo(view) {
  redo(view.state, view.dispatch);
  view.focus();
}

export function updateImageNode(view, pos, attrs) {
  const node = view.state.doc.nodeAt(pos);
  if (node && node.type === schema.nodes.image) {
    view.dispatch(view.state.tr.setNodeMarkup(pos, null, { ...node.attrs, ...attrs }));
  }
}
