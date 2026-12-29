/**
 * Régression pour le bug « surligneur custom sans effet ».
 *
 * Symptôme original : cliquer la pastille custom ouvrait le picker natif du
 * navigateur, choisir une couleur et cliquer « Appliquer » ne produisait
 * aucun changement. Le picker émet plusieurs events `input` pendant
 * l'interaction et l'ancien handler utilisait `toggleHighlight` → oscillation
 * addMark/removeMark → état final souvent vide (parité paire).
 *
 * Fix : handler branché sur `setHighlightColor` (idempotent).
 */

import assert from 'node:assert/strict';
import { describe, it } from 'node:test';
import { EditorState, TextSelection } from '../static/vendor/prosemirror.js';
import { schema } from '../static/editor/schema.js';
import { setHighlightColor } from '../static/editor/setup.js';

function buildState(text = 'Hello world', from = 1, to = 6) {
  const para = schema.nodes.paragraph.create({}, schema.text(text));
  const doc = schema.nodes.doc.create({}, para);
  let state = EditorState.create({ doc, schema });
  const sel = TextSelection.create(state.doc, from, to);
  state = state.apply(state.tr.setSelection(sel));
  return state;
}

function makeFakeView(state) {
  return {
    state,
    dispatch(tr) { this.state = this.state.apply(tr); },
    focus() {},
  };
}

function findHighlightMark(doc, from, to) {
  let found = null;
  doc.nodesBetween(from, to, (node) => {
    if (!found) {
      const m = node.marks?.find((mk) => mk.type.name === 'highlight');
      if (m) found = m;
    }
  });
  return found;
}

function rangeHasHighlight(doc, from, to) {
  return doc.rangeHasMark(from, to, schema.marks.highlight);
}

describe('setHighlightColor — idempotence', () => {
  it('un seul appel pose la mark avec la bonne couleur', () => {
    const view = makeFakeView(buildState());
    setHighlightColor(view, '#fef08a');
    assert.equal(rangeHasHighlight(view.state.doc, 1, 6), true);
    assert.equal(findHighlightMark(view.state.doc, 1, 6).attrs.color, '#fef08a');
  });

  it('cascade de 4 events (parité paire) laisse la dernière couleur — pas d\'oscillation', () => {
    const view = makeFakeView(buildState());
    setHighlightColor(view, '#ff0000');
    setHighlightColor(view, '#ff3333');
    setHighlightColor(view, '#ff6666');
    setHighlightColor(view, '#ff9999');
    assert.equal(rangeHasHighlight(view.state.doc, 1, 6), true);
    assert.equal(findHighlightMark(view.state.doc, 1, 6).attrs.color, '#ff9999');
  });

  it('cascade de 3 events (parité impaire) laisse la dernière couleur', () => {
    const view = makeFakeView(buildState());
    setHighlightColor(view, '#ff0000');
    setHighlightColor(view, '#00ff00');
    setHighlightColor(view, '#0000ff');
    assert.equal(findHighlightMark(view.state.doc, 1, 6).attrs.color, '#0000ff');
  });

  it('préréglage puis custom : la couleur custom remplace, ne supprime pas', () => {
    const view = makeFakeView(buildState());
    setHighlightColor(view, '#fef08a');   // preset
    setHighlightColor(view, '#ff0000');   // custom
    assert.equal(rangeHasHighlight(view.state.doc, 1, 6), true);
    assert.equal(findHighlightMark(view.state.doc, 1, 6).attrs.color, '#ff0000');
  });

  it('sélection vide (from === to) : no-op', () => {
    const view = makeFakeView(buildState('Hello world', 1, 1));
    setHighlightColor(view, '#ff0000');
    assert.equal(rangeHasHighlight(view.state.doc, 1, 6), false);
  });
});
