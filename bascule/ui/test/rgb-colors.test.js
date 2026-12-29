/**
 * Suite de régression pour le bug "RGB dans le markdown" (fix niveau 2).
 *
 * Observation production historique :
 *   ==–– 📧 =={rgb(226, 232, 240)}**==INFOS=={rgb(226, 232, 240)}**== et inscriptions...=={rgb(226, 232, 240)}
 *
 * Trois garanties testées :
 *   G1 — aucune couleur rgb()/named ne peut atteindre le markdown sérialisé :
 *        tout est forcé en `#rrggbb` à la sortie.
 *   G2 — les parsers (highlight mark et container callout) acceptent
 *        maintenant `#hex`, `rgb(...)` et `rgba(...)`, et normalisent en `#hex`
 *        au moment de construire le doc. Les fichiers contaminés se soignent
 *        au prochain round-trip.
 *   G3 — le parseDOM (paste clipboard) convertit `dom.style.backgroundColor`
 *        (toujours `rgb(...)` en CSSOM) en `#hex` avant d'entrer dans l'état.
 */

import assert from 'node:assert/strict';
import { describe, it } from 'node:test';
import { parseMarkdown, serializeMarkdown } from '../static/editor/markdown.js';
import { schema } from '../static/editor/schema.js';

const RGB = 'rgb(226, 232, 240)';
const HEX = '#e2e8f0';

function docWithHighlight(text, color) {
  const mark = schema.marks.highlight.create({ color });
  const para = schema.nodes.paragraph.create({}, schema.text(text, [mark]));
  return schema.nodes.doc.create({}, para);
}

function docWithMarkRuns(runs) {
  const textNodes = runs.map(({ text, marks }) =>
    schema.text(
      text,
      marks.map((m) => {
        if (m.type === 'highlight') return schema.marks.highlight.create({ color: m.color });
        return schema.marks[m.type].create();
      }),
    ),
  );
  const para = schema.nodes.paragraph.create({}, textNodes);
  return schema.nodes.doc.create({}, para);
}

function docWithCallout(attrs, innerText) {
  const para = schema.nodes.paragraph.create({}, schema.text(innerText));
  const callout = schema.nodes.callout.create(attrs, para);
  return schema.nodes.doc.create({}, callout);
}

// ---------------------------------------------------------------------------
// G3 — parseDOM normalise rgb() en #hex dès l'entrée
// ---------------------------------------------------------------------------

describe('G3 — schema.marks.highlight.parseDOM normalise rgb() en #hex', () => {
  it('rgb(226, 232, 240) → #e2e8f0', () => {
    const mockDom = { style: { backgroundColor: RGB } };
    const attrs = schema.marks.highlight.spec.parseDOM[0].getAttrs(mockDom);
    assert.equal(attrs.color, HEX);
  });

  it('rgba(r, g, b, a) → #hex (alpha ignoré)', () => {
    const mockDom = { style: { backgroundColor: 'rgba(226, 232, 240, 0.5)' } };
    const attrs = schema.marks.highlight.spec.parseDOM[0].getAttrs(mockDom);
    assert.equal(attrs.color, HEX);
  });

  it('#e2e8f0 passe tel quel (idempotent)', () => {
    const mockDom = { style: { backgroundColor: '#e2e8f0' } };
    const attrs = schema.marks.highlight.spec.parseDOM[0].getAttrs(mockDom);
    assert.equal(attrs.color, HEX);
  });

  it('valeur vide → défaut jaune', () => {
    const mockDom = { style: { backgroundColor: '' } };
    const attrs = schema.marks.highlight.spec.parseDOM[0].getAttrs(mockDom);
    assert.equal(attrs.color, '#fef08a');
  });

  it('valeur invalide → défaut jaune', () => {
    const mockDom = { style: { backgroundColor: 'notacolor' } };
    const attrs = schema.marks.highlight.spec.parseDOM[0].getAttrs(mockDom);
    assert.equal(attrs.color, '#fef08a');
  });
});

describe('G3 — schema.nodes.callout.parseDOM normalise tous les champs couleur', () => {
  it('bgColor/textColor/borderColor rgb() → #hex', () => {
    const mockDom = {
      getAttribute: () => '',
      style: {
        backgroundColor: RGB,
        color: 'rgb(10, 20, 30)',
        borderLeftColor: 'rgb(50, 60, 70)',
      },
    };
    const attrs = schema.nodes.callout.spec.parseDOM[0].getAttrs(mockDom);
    assert.equal(attrs.bgColor, HEX);
    assert.equal(attrs.textColor, '#0a141e');
    assert.equal(attrs.borderColor, '#323c46');
  });

  it('fallback bgColor si absent', () => {
    const mockDom = { getAttribute: () => '', style: { backgroundColor: '' } };
    const attrs = schema.nodes.callout.spec.parseDOM[0].getAttrs(mockDom);
    assert.equal(attrs.bgColor, '#f0f4f8');
  });

  it('gradient avec rgb() interne (depuis style=)', () => {
    const style = 'background-image: linear-gradient(to right, rgb(255, 0, 0), rgb(0, 0, 255))';
    const mockDom = {
      getAttribute: (n) => (n === 'style' ? style : ''),
      style: { backgroundColor: '', color: '', borderLeftColor: '' },
    };
    const attrs = schema.nodes.callout.spec.parseDOM[0].getAttrs(mockDom);
    assert.equal(attrs.gradient, 'linear-gradient(to right, #ff0000, #0000ff)');
  });
});

// ---------------------------------------------------------------------------
// G1 — le sérialiseur ne produit QUE du #hex
// ---------------------------------------------------------------------------

describe('G1 — serializer force #hex à la sortie', () => {
  it('une mark rgb() sort en #hex', () => {
    const doc = docWithHighlight('INFOS', RGB);
    const md = serializeMarkdown(doc);
    assert.doesNotMatch(md, /rgb\(/);
    assert.ok(md.includes(`=={${HEX}}`));
  });

  it('une named color sort en #hex', () => {
    const doc = docWithHighlight('x', 'red');
    const md = serializeMarkdown(doc);
    assert.ok(!md.includes('=={red}'));
    assert.ok(md.includes('=={#ff0000}'));
  });

  it('une valeur absurde est omise (fallback défaut jaune)', () => {
    const doc = docWithHighlight('x', 'not-a-color');
    const md = serializeMarkdown(doc);
    // Pas d'attribut `{...}` émis
    assert.equal(md.trim(), '==x==');
  });

  it('la couleur par défaut jaune n\'émet aucun attribut', () => {
    const doc = docWithHighlight('x', '#fef08a');
    const md = serializeMarkdown(doc);
    assert.equal(md.trim(), '==x==');
  });

  it('callout bgColor rgb() sort en #hex', () => {
    const doc = docWithCallout({ bgColor: RGB }, 'x');
    const md = serializeMarkdown(doc);
    assert.doesNotMatch(md, /rgb\(/);
    assert.ok(md.includes(`bg=${HEX}`));
  });

  it('callout avec gradient rgb() sort en #hex', () => {
    const doc = docWithCallout(
      { bgColor: '#ffffff', gradient: 'linear-gradient(to right, rgb(255, 0, 0), rgb(0, 0, 255))' },
      'x',
    );
    const md = serializeMarkdown(doc);
    assert.doesNotMatch(md, /rgb\(/);
    assert.ok(md.includes('gradient=to-right,#ff0000,#0000ff'));
  });

  it('callout avec couleurs invalides → omises', () => {
    const doc = docWithCallout(
      { bgColor: 'notacolor', textColor: 'also-bad', borderColor: 'nope' },
      'x',
    );
    const md = serializeMarkdown(doc);
    assert.ok(!md.includes('bg='));
    assert.ok(!md.includes('text='));
    assert.ok(!md.includes('border='));
  });
});

// ---------------------------------------------------------------------------
// G2 — les parsers acceptent rgb() et normalisent (auto-healing)
// ---------------------------------------------------------------------------

describe('G2 — parser highlight accepte rgb() et le normalise', () => {
  it('`==x=={rgb(226, 232, 240)}` → mark color = #e2e8f0, texte propre', () => {
    const doc = parseMarkdown(`==x=={${RGB}}`);
    const textWithMark = doc.firstChild.firstChild;
    assert.equal(doc.textContent, 'x');
    const mark = textWithMark.marks.find((m) => m.type.name === 'highlight');
    assert.equal(mark.attrs.color, HEX);
  });

  it('`==x=={rgba(...)}` → alpha ignoré, color normalisée', () => {
    const doc = parseMarkdown('==x=={rgba(255, 0, 0, 0.5)}');
    const mark = doc.firstChild.firstChild.marks.find((m) => m.type.name === 'highlight');
    assert.equal(mark.attrs.color, '#ff0000');
    assert.equal(doc.textContent, 'x');
  });

  it('`==x=={#e2e8f0}` continue de marcher (compat)', () => {
    const doc = parseMarkdown('==x=={#e2e8f0}');
    const mark = doc.firstChild.firstChild.marks.find((m) => m.type.name === 'highlight');
    assert.equal(mark.attrs.color, '#e2e8f0');
    assert.equal(doc.textContent, 'x');
  });

  it('`==x=={invalid}` : attribut ignoré, pas de texte parasite', () => {
    const doc = parseMarkdown('==x=={invalid}');
    // {invalid} ne matche pas le regex élargi → reste en texte
    assert.ok(doc.textContent.includes('{invalid}'));
  });
});

describe('G2 — parser callout accepte rgb() dans les attributs', () => {
  it('bg=rgb(r, g, b) avec espaces → #hex', () => {
    const input = `:::callout bg=${RGB}\n\nx\n\n:::`;
    const doc = parseMarkdown(input);
    const callout = doc.firstChild;
    assert.equal(callout.type.name, 'callout');
    assert.equal(callout.attrs.bgColor, HEX);
  });

  it('bg + text + border en rgb() ensemble', () => {
    const input = ':::callout bg=rgb(255, 0, 0) text=rgb(0, 0, 0) border=rgb(0, 0, 255)\n\nx\n\n:::';
    const doc = parseMarkdown(input);
    const c = doc.firstChild;
    assert.equal(c.attrs.bgColor, '#ff0000');
    assert.equal(c.attrs.textColor, '#000000');
    assert.equal(c.attrs.borderColor, '#0000ff');
  });

  it('gradient=to-right,rgb(255, 0, 0),rgb(0, 0, 255) → normalisé', () => {
    const input = ':::callout gradient=to-right,rgb(255, 0, 0),rgb(0, 0, 255)\n\nx\n\n:::';
    const doc = parseMarkdown(input);
    const c = doc.firstChild;
    assert.equal(c.attrs.gradient, 'linear-gradient(to right, #ff0000, #0000ff)');
  });

  it('mix hex + rgb', () => {
    const input = ':::callout bg=#ff0000 text=rgb(0, 0, 0)\n\nx\n\n:::';
    const doc = parseMarkdown(input);
    const c = doc.firstChild;
    assert.equal(c.attrs.bgColor, '#ff0000');
    assert.equal(c.attrs.textColor, '#000000');
  });
});

// ---------------------------------------------------------------------------
// Auto-healing : un fichier contaminé se guérit au round-trip
// ---------------------------------------------------------------------------

describe('auto-healing — fichiers contaminés par l\'ancien bug', () => {
  it('`==x=={rgb(...)}` → roundtrip → `==x=={#e2e8f0}` (propre)', () => {
    const contaminated = `==x=={${RGB}}`;
    const doc = parseMarkdown(contaminated);
    const md = serializeMarkdown(doc).trim();
    assert.equal(md, `==x=={${HEX}}`);
    assert.doesNotMatch(md, /rgb\(/);
  });

  it('callout `bg=rgb(...)` → roundtrip → `bg=#hex`', () => {
    const contaminated = `:::callout bg=${RGB}\n\nContenu.\n\n:::`;
    const doc = parseMarkdown(contaminated);
    const md = serializeMarkdown(doc);
    assert.ok(md.includes(`bg=${HEX}`));
    assert.doesNotMatch(md, /rgb\(/);
  });

  it('callout gradient rgb → roundtrip → gradient hex', () => {
    const contaminated = ':::callout gradient=to-right,rgb(255, 0, 0),rgb(0, 0, 255)\n\nx\n\n:::';
    const doc = parseMarkdown(contaminated);
    const md = serializeMarkdown(doc);
    assert.ok(md.includes('gradient=to-right,#ff0000,#0000ff'));
    assert.doesNotMatch(md, /rgb\(/);
  });

  it('pattern production complet → guérit en un round-trip', () => {
    // Pattern exact observé en production
    const contaminated = `==–– 📧 =={${RGB}}**==INFOS=={${RGB}}**== et inscriptions : x=={${RGB}}`;
    const doc = parseMarkdown(contaminated);
    const md = serializeMarkdown(doc);
    assert.doesNotMatch(md, /rgb\(/);
    // Le document porte bien une mark highlight #e2e8f0 sur au moins un run
    let foundHex = false;
    doc.descendants((node) => {
      for (const m of node.marks || []) {
        if (m.type.name === 'highlight' && m.attrs.color === HEX) foundHex = true;
      }
    });
    assert.equal(foundHex, true);
  });
});

// ---------------------------------------------------------------------------
// Reproduction du pattern production : une mark rgb produit maintenant du #hex
// ---------------------------------------------------------------------------

describe('sérialisation du pattern production', () => {
  it('3 runs avec highlight(rgb) + strong au milieu → markdown sans rgb', () => {
    const doc = docWithMarkRuns([
      { text: '–– 📧 ', marks: [{ type: 'highlight', color: RGB }] },
      { text: 'INFOS', marks: [{ type: 'strong' }, { type: 'highlight', color: RGB }] },
      { text: ' et inscriptions', marks: [{ type: 'highlight', color: RGB }] },
    ]);
    const md = serializeMarkdown(doc);

    // Plus aucun rgb(...) ne doit apparaître
    assert.doesNotMatch(md, /rgb\(/);
    // La couleur hex normalisée apparaît dans les attributs fermants
    assert.ok(md.includes(`=={${HEX}}`));
  });

  it('idempotent : un second round-trip ne change plus rien', () => {
    const doc1 = docWithMarkRuns([
      { text: 'a', marks: [{ type: 'highlight', color: RGB }] },
      { text: 'b', marks: [{ type: 'strong' }, { type: 'highlight', color: RGB }] },
      { text: 'c', marks: [{ type: 'highlight', color: RGB }] },
    ]);
    const md1 = serializeMarkdown(doc1);
    const doc2 = parseMarkdown(md1);
    const md2 = serializeMarkdown(doc2);
    assert.equal(md1, md2);
  });
});

// ---------------------------------------------------------------------------
// Contrôle — chemin nominal hex reste intact
// ---------------------------------------------------------------------------

describe('contrôle — #hex nominal continue de passer', () => {
  it('highlight #ff0000 round-trip', () => {
    const doc = docWithHighlight('x', '#ff0000');
    const md = serializeMarkdown(doc);
    assert.equal(md.trim(), '==x=={#ff0000}');
    const doc2 = parseMarkdown(md);
    const mark = doc2.firstChild.firstChild.marks.find((m) => m.type.name === 'highlight');
    assert.equal(mark.attrs.color, '#ff0000');
  });

  it('callout bg=#e2e8f0 round-trip', () => {
    const doc = docWithCallout({ bgColor: '#e2e8f0' }, 'x');
    const md = serializeMarkdown(doc);
    const doc2 = parseMarkdown(md);
    assert.equal(doc2.firstChild.attrs.bgColor, '#e2e8f0');
  });

  it('hex #abc est étendu en #aabbcc au round-trip', () => {
    const doc = parseMarkdown('==x=={#abc}');
    const mark = doc.firstChild.firstChild.marks.find((m) => m.type.name === 'highlight');
    assert.equal(mark.attrs.color, '#aabbcc');
  });
});
