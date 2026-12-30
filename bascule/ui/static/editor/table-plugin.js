// table-plugin.js — Clavier dans les tableaux. Un tableau est une suite de
// lignes de cellules ; la première est l'en-tête, comme en Markdown.
import { Plugin, TextSelection } from "../vendor/prosemirror.js";
import { schema } from "./schema.js";

const { table_row: tableRow, table_cell: tableCell, paragraph } = schema.nodes;

/** Profondeur de la cellule qui contient la position, 0 hors d'un tableau. */
function cellDepth($pos) {
  for (let d = $pos.depth; d > 0; d--) if ($pos.node(d).type === tableCell) return d;
  return 0;
}

export const inTable = (state) => !!cellDepth(state.selection.$from) || !!cellDepth(state.selection.$to);

function moveTo(tr, pos) {
  return tr.setSelection(TextSelection.near(tr.doc.resolve(pos))).scrollIntoView();
}

function emptyRow(row) {
  const cells = [];
  row.forEach((cell) => cells.push(tableCell.create({ align: cell.attrs.align })));
  return tableRow.create(null, cells);
}

/** Tab et Maj+Tab : cellule suivante ou précédente ; après la dernière, une ligne de plus. */
function nextCell(state, dispatch, direction) {
  const { $from } = state.selection;
  const depth = cellDepth($from);
  if (!depth) return false;
  const row = $from.node(depth - 1);
  const grid = $from.node(depth - 2);
  const isLast = $from.index(depth - 1) === row.childCount - 1 && $from.index(depth - 2) === grid.childCount - 1;
  const isFirst = !$from.index(depth - 1) && !$from.index(depth - 2);
  if (direction < 0) {
    if (!isFirst) dispatch(state.tr.setSelection(TextSelection.near(state.doc.resolve($from.before(depth)), -1)).scrollIntoView());
  } else if (isLast) {
    const end = $from.after(depth - 1);
    dispatch(moveTo(state.tr.insert(end, emptyRow(row)), end + 2));
  } else {
    dispatch(moveTo(state.tr, $from.after(depth)));
  }
  return true;
}

/** Entrée : la ligne du dessous, créée au besoin. Dans une dernière ligne vide, sort du tableau. */
function nextRow(state, dispatch) {
  const { $from } = state.selection;
  const depth = cellDepth($from);
  if (!depth) return false;
  const row = $from.node(depth - 1);
  const grid = $from.node(depth - 2);
  const index = $from.index(depth - 2);
  const end = $from.after(depth - 1);
  if (index < grid.childCount - 1) {
    const below = grid.child(index + 1);
    const column = Math.min($from.index(depth - 1), below.childCount - 1);
    let pos = end + 1;
    for (let i = 0; i < column; i++) pos += below.child(i).nodeSize;
    dispatch(moveTo(state.tr, pos + 1));
  } else if (index && !row.textContent && row.content.size === 2 * row.childCount) {
    const tr = state.tr.delete($from.before(depth - 1), end);
    const after = tr.mapping.map($from.after(depth - 2));
    dispatch(moveTo(tr.insert(after, paragraph.create()), after + 1));
  } else {
    dispatch(moveTo(state.tr.insert(end, emptyRow(row)), end + 2));
  }
  return true;
}

/**
 * Effacer ne réunit pas deux cellules. Au début d'une ligne vide, retour
 * arrière retire la ligne, et le tableau avec la dernière.
 */
function erase(state, dispatch, direction) {
  const { $from, $to, empty } = state.selection;
  const depth = cellDepth($from);
  if (!empty) {
    const other = cellDepth($to);
    if (!depth || !other || $from.before(depth) === $to.before(other)) return false;
    if ($from.before(depth - 2) !== $to.before(other - 2)) return false;
    const tr = state.tr;
    state.doc.nodesBetween($from.pos, $to.pos, (node, pos) => {
      if (node.type !== tableCell) return true;
      const from = Math.max($from.pos, pos + 1), to = Math.min($to.pos, pos + 1 + node.content.size);
      if (from < to) tr.delete(tr.mapping.map(from), tr.mapping.map(to));
      return false;
    });
    dispatch(moveTo(tr, $from.pos));
    return true;
  }
  if (!depth) return false;
  if ($from.pos !== (direction < 0 ? $from.start(depth) : $from.end(depth))) return false;
  const row = $from.node(depth - 1);
  if (direction < 0 && row.content.size === 2 * row.childCount) {
    const level = $from.node(depth - 2).childCount === 1 ? depth - 2 : depth - 1;
    const start = $from.before(level);
    const tr = state.tr;
    if (level === depth - 2) tr.replaceWith(start, $from.after(level), paragraph.create());
    else tr.delete(start, $from.after(level));
    dispatch(tr.setSelection(TextSelection.near(tr.doc.resolve(start), -1)).scrollIntoView());
  }
  return true;
}

const KEYS = {
  Tab: (state, dispatch, e) => nextCell(state, dispatch, e.shiftKey ? -1 : 1),
  Enter: nextRow,
  Backspace: (state, dispatch) => erase(state, dispatch, -1),
  Delete: (state, dispatch) => erase(state, dispatch, 1),
};

export function tablePlugin() {
  return new Plugin({
    props: {
      handleKeyDown(view, event) {
        return !event.isComposing && !!KEYS[event.key]?.(view.state, view.dispatch, event);
      },
      // Un collage sur plusieurs lignes ou blocs casserait la cellule : son texte suffit.
      handlePaste(view, event, slice) {
        const { state } = view;
        if (!inTable(state)) return false;
        if (slice.content.childCount === 1 && (slice.content.firstChild.isInline || slice.content.firstChild.type === paragraph)) return false;
        if (!slice.content.size) return false;
        const text = slice.content.textBetween(0, slice.content.size, " ", " ");
        view.dispatch(state.tr.insertText(text).scrollIntoView());
        return true;
      },
    },
  });
}
