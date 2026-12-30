import assert from 'node:assert/strict';
import { describe, it } from 'node:test';
import { parseMarkdown, serializeMarkdown } from '../static/editor/markdown.js';

describe('parseMarkdown', () => {
  it('parses a simple paragraph', () => {
    const doc = parseMarkdown('Hello world');
    assert.ok(doc);
    assert.equal(doc.type.name, 'doc');
    assert.ok(doc.content.size > 0);
    assert.equal(doc.textContent, 'Hello world');
  });

  it('parses a heading', () => {
    const doc = parseMarkdown('# Title');
    const firstChild = doc.firstChild;
    assert.equal(firstChild.type.name, 'heading');
    assert.equal(firstChild.attrs.level, 1);
    assert.equal(firstChild.textContent, 'Title');
  });

  it('parses bold text', () => {
    const doc = parseMarkdown('**bold**');
    const paragraph = doc.firstChild;
    assert.equal(paragraph.type.name, 'paragraph');
    // Check that strong mark is present
    const textNode = paragraph.firstChild;
    const marks = textNode.marks.map((m) => m.type.name);
    assert.ok(marks.includes('strong'));
  });

  it('parses a bullet list', () => {
    const doc = parseMarkdown('- item 1\n- item 2');
    const list = doc.firstChild;
    assert.equal(list.type.name, 'bullet_list');
    assert.equal(list.childCount, 2);
  });

  it('handles empty input', () => {
    const doc = parseMarkdown('');
    assert.ok(doc);
    assert.equal(doc.type.name, 'doc');
  });

  it('handles null/undefined input', () => {
    const doc = parseMarkdown(null);
    assert.ok(doc);
    assert.equal(doc.type.name, 'doc');
  });
});

describe('serializeMarkdown', () => {
  it('round-trips a simple paragraph', () => {
    const doc = parseMarkdown('Hello world');
    const md = serializeMarkdown(doc);
    assert.equal(md.trim(), 'Hello world');
  });

  it('round-trips a heading', () => {
    const doc = parseMarkdown('# Title');
    const md = serializeMarkdown(doc);
    assert.equal(md.trim(), '# Title');
  });

  it('round-trips bold text', () => {
    const doc = parseMarkdown('**bold**');
    const md = serializeMarkdown(doc);
    assert.equal(md.trim(), '**bold**');
  });

  it('round-trips a multi-paragraph document', () => {
    const input = 'First paragraph\n\nSecond paragraph';
    const doc = parseMarkdown(input);
    const md = serializeMarkdown(doc);
    assert.equal(md.trim(), input);
  });
});

describe('callout (:::callout)', () => {
  it('parses a callout block', () => {
    const input = ':::callout bg=#f0f4f8 text=#333 border=#3b82f6\n\nTexte encadré.\n\n:::';
    const doc = parseMarkdown(input);
    const callout = doc.firstChild;
    assert.equal(callout.type.name, 'callout');
    assert.equal(callout.attrs.bgColor, '#f0f4f8');
    // Couleurs normalisées en 6 chiffres à l'entrée
    assert.equal(callout.attrs.textColor, '#333333');
    assert.equal(callout.attrs.borderColor, '#3b82f6');
    assert.equal(callout.textContent, 'Texte encadré.');
  });

  it('round-trips a callout', () => {
    const input = ':::callout bg=#f0f4f8\n\nContenu.\n\n:::';
    const doc = parseMarkdown(input);
    const md = serializeMarkdown(doc);
    assert.ok(md.includes(':::callout bg=#f0f4f8'));
    assert.ok(md.includes('Contenu.'));
    assert.equal(md.trim().endsWith(':::'), true);
  });
});

describe('highlight (==texte==)', () => {
  it('parses highlight mark', () => {
    const doc = parseMarkdown('Un ==mot== ici.');
    const para = doc.firstChild;
    let found = false;
    para.forEach((node) => {
      if (node.marks.some(m => m.type.name === 'highlight')) found = true;
    });
    assert.equal(found, true);
  });

  it('parses highlight with custom color', () => {
    const doc = parseMarkdown('==texte=={#ff0000}');
    const para = doc.firstChild;
    const highlighted = para.firstChild;
    const mark = highlighted.marks.find(m => m.type.name === 'highlight');
    assert.ok(mark);
    assert.equal(mark.attrs.color, '#ff0000');
  });

  it('round-trips highlight with default color', () => {
    const input = 'Un ==mot== ici.';
    const doc = parseMarkdown(input);
    const md = serializeMarkdown(doc);
    assert.equal(md.trim(), input);
  });

  it('round-trips highlight with custom color', () => {
    const doc = parseMarkdown('==texte=={#ff0000}');
    const md = serializeMarkdown(doc);
    assert.ok(md.includes('==texte=={#ff0000}'));
  });
});

describe('image with alignment', () => {
  it('serializes centered image with align attr', () => {
    const input = '![sketch](/medias/sketch.jpeg){width="597px" align="center"}';
    const doc = parseMarkdown(input);
    const para = doc.firstChild;
    assert.equal(para.type.name, 'paragraph');
    assert.equal(para.attrs.align, 'center');
    const img = para.firstChild;
    assert.equal(img.type.name, 'image');
    assert.equal(img.attrs.width, '597px');
  });

  it('round-trips centered image', () => {
    const input = '![sketch](/medias/sketch.jpeg){width="597px" align="center"}';
    const doc = parseMarkdown(input);
    const md = serializeMarkdown(doc);
    assert.ok(md.includes('![sketch](/medias/sketch.jpeg){width="597px" align="center"}'));
    // Should NOT contain <p style=...> wrapper
    assert.ok(!md.includes('<p style='));
  });
});

describe('underline (++texte++)', () => {
  it('parses underline mark', () => {
    const doc = parseMarkdown('Un ++mot++ ici.');
    const para = doc.firstChild;
    let found = false;
    para.forEach((node) => {
      if (node.marks.some(m => m.type.name === 'underline')) found = true;
    });
    assert.equal(found, true);
  });

  it('round-trips underline', () => {
    const input = 'Un ++mot++ ici.';
    const doc = parseMarkdown(input);
    const md = serializeMarkdown(doc);
    assert.equal(md.trim(), input);
  });
});

describe('callout with bgimage and gradient', () => {
  it('parses a callout with bgimage', () => {
    const input = ':::callout bg=#f0f4f8 bgimage=/medias/photo.jpg\n\nTexte.\n\n:::';
    const doc = parseMarkdown(input);
    const callout = doc.firstChild;
    assert.equal(callout.type.name, 'callout');
    assert.equal(callout.attrs.bgColor, '#f0f4f8');
    assert.equal(callout.attrs.bgImage, '/medias/photo.jpg');
  });

  it('parses a callout with gradient', () => {
    const input = ':::callout gradient=to-right,#ff0000,#0000ff\n\nTexte.\n\n:::';
    const doc = parseMarkdown(input);
    const callout = doc.firstChild;
    assert.equal(callout.type.name, 'callout');
    assert.equal(callout.attrs.gradient, 'linear-gradient(to right, #ff0000, #0000ff)');
  });

  it('round-trips a callout with bgimage and gradient', () => {
    const input = ':::callout bg=#f0f4f8 bgimage=/medias/photo.jpg gradient=to-right,#ff0000,#0000ff\n\nTexte.\n\n:::';
    const doc = parseMarkdown(input);
    const md = serializeMarkdown(doc);
    assert.ok(md.includes('bgimage=/medias/photo.jpg'));
    assert.ok(md.includes('gradient=to-right,#ff0000,#0000ff'));
    assert.ok(md.includes('bg=#f0f4f8'));
  });

  it('round-trips a callout with all attrs', () => {
    const input = ':::callout bg=#f0f4f8 text=#333 border=#3b82f6 bgimage=/medias/bg.png gradient=to-bottom,#000000,#ffffff\n\nContenu.\n\n:::';
    const doc = parseMarkdown(input);
    const callout = doc.firstChild;
    assert.equal(callout.attrs.bgColor, '#f0f4f8');
    assert.equal(callout.attrs.textColor, '#333333');
    assert.equal(callout.attrs.borderColor, '#3b82f6');
    assert.equal(callout.attrs.bgImage, '/medias/bg.png');
    assert.equal(callout.attrs.gradient, 'linear-gradient(to bottom, #000000, #ffffff)');
  });
});

describe('edge cases', () => {
  it('unclosed container is not parsed as callout', () => {
    const input = ':::callout bg=#f0f4f8\n\nContenu sans fermeture.\n\n# Titre qui suit';
    const doc = parseMarkdown(input);
    // Should NOT be a callout since there is no closing :::
    const first = doc.firstChild;
    assert.notEqual(first.type.name, 'callout');
  });

  it('highlight inside underline', () => {
    const input = '++==texte==++';
    const doc = parseMarkdown(input);
    const para = doc.firstChild;
    const textNode = para.firstChild;
    const markNames = textNode.marks.map(m => m.type.name);
    assert.ok(markNames.includes('underline'));
    assert.ok(markNames.includes('highlight'));
  });
});

describe('blocs alignés', () => {
  const roundTrip = (md) => serializeMarkdown(parseMarkdown(md));

  for (const md of [
    String.raw`<p style="text-align: center">\*</p>`,
    String.raw`<p style="text-align: center">\\\\</p>`,
    '<p style="text-align: center">**À VENIR** et *Mony Elkaïm*</p>',
    '<p style="text-align: right">[++Lien++](https://exemple.be) ==important=={#fed7aa}</p>',
    '<p style="text-align: center">un <br> deux</p>',
    '<p style="text-align: center">un\\\ndeux **trois**</p>',
    '<p style="text-align: center"></p>',
    '<h2 style="text-align: center">**Titre** *important*</h2>',
  ]) {
    it(`reste identique après enregistrement : ${md}`, () => {
      assert.equal(roundTrip(md), md);
    });
  }

  it('lit la mise en forme et les caractères échappés', () => {
    const p = parseMarkdown(String.raw`<p style="text-align: center">**gras** \*</p>`).firstChild;
    assert.equal(p.attrs.align, 'center');
    assert.equal(p.textContent, 'gras *');
    assert.equal(p.firstChild.marks[0].type.name, 'strong');
  });

  it("n'ajoute des barres obliques qu'une fois à ce qui est tapé", () => {
    const once = roundTrip('<p style="text-align: center">2 * 3 *</p>');
    assert.equal(roundTrip(once), once);
  });
});

describe('soulignement et surlignage dans un lien', () => {
  for (const md of [
    '[++Boîte à outils++](https://exemple.be/a). Suite *du* texte',
    '[==surligné=={#fed7aa}](https://exemple.be) puis ++souligné++',
    'avant [un ++deux++ trois](https://exemple.be) après',
  ]) {
    it(`reste identique : ${md}`, () => {
      assert.equal(serializeMarkdown(parseMarkdown(md)), md);
    });
  }
});

it('garde les balises HTML au milieu du texte', () => {
  assert.equal(serializeMarkdown(parseMarkdown('un <br> deux')), 'un <br> deux');
});

describe('blocs stylés et tableaux', () => {
  const rewrite = (markdown) => serializeMarkdown(parseMarkdown(markdown));

  it('garde un bloc stylé, son nom, ses options et son contenu', () => {
    const doc = parseMarkdown('::: note type=x\nUn **mot**\n\n* un\n* deux\n:::\n\nfin');
    assert.equal(doc.firstChild.type.name, 'styled_block');
    assert.deepEqual({ ...doc.firstChild.attrs }, { name: 'note', options: 'type=x' });
    const markdown = serializeMarkdown(doc);
    assert.match(markdown, /^::: note type=x\nUn \*\*mot\*\*\n\n\* un\n\* deux\n\n:::\n\nfin$/);
    assert.ok(parseMarkdown(markdown).eq(doc));
  });

  it('garde un tableau, ses alignements et la mise en forme des cellules', () => {
    const table = '| Nom | Prix |\n| :--- | ---: |\n| **a** `x\\|y` | 1 \\| 2 |\n|  | ==b== |';
    assert.equal(rewrite(table), table);
  });

  it('complète les lignes trop courtes', () => {
    assert.equal(rewrite('| a | b |\n|---|---|\n| 1 |'), '| a | b |\n| --- | --- |\n| 1 |  |');
  });

  it('garde un tableau dans une citation, une liste ou un bloc', () => {
    for (const markdown of [
      '> | a |\n> | --- |\n> | 1 |',
      '* texte\n\n  | a |\n  | --- |\n  | 1 |',
      '::: note\n| a |\n| --- |\n| 1 |\n\n:::',
    ]) assert.equal(rewrite(markdown), markdown);
  });
});

describe('description d\'une image', () => {
  it('garde tout le texte, sans sa mise en forme', () => {
    const markdown = '![d *e* `f` \\*g\\* &amp; ==h==\ni](/a.png)';
    const image = parseMarkdown(markdown).firstChild.firstChild;
    assert.equal(image.attrs.alt, 'd e f *g* & h i');
    const saved = serializeMarkdown(parseMarkdown(markdown));
    assert.equal(parseMarkdown(saved).firstChild.firstChild.attrs.alt, 'd e f *g* & h i');
  });
});
