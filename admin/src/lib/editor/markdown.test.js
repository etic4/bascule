import { describe, it, expect } from 'vitest';
import { parseMarkdown, serializeMarkdown } from './markdown.js';

describe('parseMarkdown', () => {
  it('parses a simple paragraph', () => {
    const doc = parseMarkdown('Hello world');
    expect(doc).toBeDefined();
    expect(doc.type.name).toBe('doc');
    expect(doc.content.size).toBeGreaterThan(0);
    expect(doc.textContent).toBe('Hello world');
  });

  it('parses a heading', () => {
    const doc = parseMarkdown('# Title');
    const firstChild = doc.firstChild;
    expect(firstChild.type.name).toBe('heading');
    expect(firstChild.attrs.level).toBe(1);
    expect(firstChild.textContent).toBe('Title');
  });

  it('parses bold text', () => {
    const doc = parseMarkdown('**bold**');
    const paragraph = doc.firstChild;
    expect(paragraph.type.name).toBe('paragraph');
    // Check that strong mark is present
    const textNode = paragraph.firstChild;
    const marks = textNode.marks.map((m) => m.type.name);
    expect(marks).toContain('strong');
  });

  it('parses a bullet list', () => {
    const doc = parseMarkdown('- item 1\n- item 2');
    const list = doc.firstChild;
    expect(list.type.name).toBe('bullet_list');
    expect(list.childCount).toBe(2);
  });

  it('handles empty input', () => {
    const doc = parseMarkdown('');
    expect(doc).toBeDefined();
    expect(doc.type.name).toBe('doc');
  });

  it('handles null/undefined input', () => {
    const doc = parseMarkdown(null);
    expect(doc).toBeDefined();
    expect(doc.type.name).toBe('doc');
  });
});

describe('serializeMarkdown', () => {
  it('round-trips a simple paragraph', () => {
    const doc = parseMarkdown('Hello world');
    const md = serializeMarkdown(doc);
    expect(md.trim()).toBe('Hello world');
  });

  it('round-trips a heading', () => {
    const doc = parseMarkdown('# Title');
    const md = serializeMarkdown(doc);
    expect(md.trim()).toBe('# Title');
  });

  it('round-trips bold text', () => {
    const doc = parseMarkdown('**bold**');
    const md = serializeMarkdown(doc);
    expect(md.trim()).toBe('**bold**');
  });

  it('round-trips a multi-paragraph document', () => {
    const input = 'First paragraph\n\nSecond paragraph';
    const doc = parseMarkdown(input);
    const md = serializeMarkdown(doc);
    expect(md.trim()).toBe(input);
  });
});

describe('callout (:::callout)', () => {
  it('parses a callout block', () => {
    const input = ':::callout bg=#f0f4f8 text=#333 border=#3b82f6\n\nTexte encadré.\n\n:::';
    const doc = parseMarkdown(input);
    const callout = doc.firstChild;
    expect(callout.type.name).toBe('callout');
    expect(callout.attrs.bgColor).toBe('#f0f4f8');
    // Couleurs normalisées en 6 chiffres à l'entrée
    expect(callout.attrs.textColor).toBe('#333333');
    expect(callout.attrs.borderColor).toBe('#3b82f6');
    expect(callout.textContent).toBe('Texte encadré.');
  });

  it('round-trips a callout', () => {
    const input = ':::callout bg=#f0f4f8\n\nContenu.\n\n:::';
    const doc = parseMarkdown(input);
    const md = serializeMarkdown(doc);
    expect(md).toContain(':::callout bg=#f0f4f8');
    expect(md).toContain('Contenu.');
    expect(md.trim().endsWith(':::')).toBe(true);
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
    expect(found).toBe(true);
  });

  it('parses highlight with custom color', () => {
    const doc = parseMarkdown('==texte=={#ff0000}');
    const para = doc.firstChild;
    const highlighted = para.firstChild;
    const mark = highlighted.marks.find(m => m.type.name === 'highlight');
    expect(mark).toBeDefined();
    expect(mark.attrs.color).toBe('#ff0000');
  });

  it('round-trips highlight with default color', () => {
    const input = 'Un ==mot== ici.';
    const doc = parseMarkdown(input);
    const md = serializeMarkdown(doc);
    expect(md.trim()).toBe(input);
  });

  it('round-trips highlight with custom color', () => {
    const doc = parseMarkdown('==texte=={#ff0000}');
    const md = serializeMarkdown(doc);
    expect(md).toContain('==texte=={#ff0000}');
  });
});

describe('image with alignment', () => {
  it('serializes centered image with align attr', () => {
    const input = '![sketch](/medias/sketch.jpeg){width="597px" align="center"}';
    const doc = parseMarkdown(input);
    const para = doc.firstChild;
    expect(para.type.name).toBe('paragraph');
    expect(para.attrs.align).toBe('center');
    const img = para.firstChild;
    expect(img.type.name).toBe('image');
    expect(img.attrs.width).toBe('597px');
  });

  it('round-trips centered image', () => {
    const input = '![sketch](/medias/sketch.jpeg){width="597px" align="center"}';
    const doc = parseMarkdown(input);
    const md = serializeMarkdown(doc);
    expect(md).toContain('![sketch](/medias/sketch.jpeg){width="597px" align="center"}');
    // Should NOT contain <p style=...> wrapper
    expect(md).not.toContain('<p style=');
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
    expect(found).toBe(true);
  });

  it('round-trips underline', () => {
    const input = 'Un ++mot++ ici.';
    const doc = parseMarkdown(input);
    const md = serializeMarkdown(doc);
    expect(md.trim()).toBe(input);
  });
});

describe('callout with bgimage and gradient', () => {
  it('parses a callout with bgimage', () => {
    const input = ':::callout bg=#f0f4f8 bgimage=/medias/photo.jpg\n\nTexte.\n\n:::';
    const doc = parseMarkdown(input);
    const callout = doc.firstChild;
    expect(callout.type.name).toBe('callout');
    expect(callout.attrs.bgColor).toBe('#f0f4f8');
    expect(callout.attrs.bgImage).toBe('/medias/photo.jpg');
  });

  it('parses a callout with gradient', () => {
    const input = ':::callout gradient=to-right,#ff0000,#0000ff\n\nTexte.\n\n:::';
    const doc = parseMarkdown(input);
    const callout = doc.firstChild;
    expect(callout.type.name).toBe('callout');
    expect(callout.attrs.gradient).toBe('linear-gradient(to right, #ff0000, #0000ff)');
  });

  it('round-trips a callout with bgimage and gradient', () => {
    const input = ':::callout bg=#f0f4f8 bgimage=/medias/photo.jpg gradient=to-right,#ff0000,#0000ff\n\nTexte.\n\n:::';
    const doc = parseMarkdown(input);
    const md = serializeMarkdown(doc);
    expect(md).toContain('bgimage=/medias/photo.jpg');
    expect(md).toContain('gradient=to-right,#ff0000,#0000ff');
    expect(md).toContain('bg=#f0f4f8');
  });

  it('round-trips a callout with all attrs', () => {
    const input = ':::callout bg=#f0f4f8 text=#333 border=#3b82f6 bgimage=/medias/bg.png gradient=to-bottom,#000000,#ffffff\n\nContenu.\n\n:::';
    const doc = parseMarkdown(input);
    const callout = doc.firstChild;
    expect(callout.attrs.bgColor).toBe('#f0f4f8');
    expect(callout.attrs.textColor).toBe('#333333');
    expect(callout.attrs.borderColor).toBe('#3b82f6');
    expect(callout.attrs.bgImage).toBe('/medias/bg.png');
    expect(callout.attrs.gradient).toBe('linear-gradient(to bottom, #000000, #ffffff)');
  });
});

describe('edge cases', () => {
  it('unclosed container is not parsed as callout', () => {
    const input = ':::callout bg=#f0f4f8\n\nContenu sans fermeture.\n\n# Titre qui suit';
    const doc = parseMarkdown(input);
    // Should NOT be a callout since there is no closing :::
    const first = doc.firstChild;
    expect(first.type.name).not.toBe('callout');
  });

  it('highlight inside underline', () => {
    const input = '++==texte==++';
    const doc = parseMarkdown(input);
    const para = doc.firstChild;
    const textNode = para.firstChild;
    const markNames = textNode.marks.map(m => m.type.name);
    expect(markNames).toContain('underline');
    expect(markNames).toContain('highlight');
  });
});

describe('blocs alignés', () => {
  const roundTrip = (md) => serializeMarkdown(parseMarkdown(md));

  it.each([
    String.raw`<p style="text-align: center">\*</p>`,
    String.raw`<p style="text-align: center">\\\\</p>`,
    '<p style="text-align: center">**À VENIR** et *Mony Elkaïm*</p>',
    '<p style="text-align: right">[++Lien++](https://exemple.be) ==important=={#fed7aa}</p>',
    '<p style="text-align: center">un <br> deux</p>',
    '<p style="text-align: center">un\\\ndeux **trois**</p>',
    '<p style="text-align: center"></p>',
    '<h2 style="text-align: center">**Titre** *important*</h2>',
  ])('reste identique après enregistrement : %s', (md) => {
    expect(roundTrip(md)).toBe(md);
  });

  it('lit la mise en forme et les caractères échappés', () => {
    const p = parseMarkdown(String.raw`<p style="text-align: center">**gras** \*</p>`).firstChild;
    expect(p.attrs.align).toBe('center');
    expect(p.textContent).toBe('gras *');
    expect(p.firstChild.marks[0].type.name).toBe('strong');
  });

  it("n'ajoute des barres obliques qu'une fois à ce qui est tapé", () => {
    const once = roundTrip('<p style="text-align: center">2 * 3 *</p>');
    expect(roundTrip(once)).toBe(once);
  });
});

describe('soulignement et surlignage dans un lien', () => {
  it.each([
    '[++Boîte à outils++](https://exemple.be/a). Suite *du* texte',
    '[==surligné=={#fed7aa}](https://exemple.be) puis ++souligné++',
    'avant [un ++deux++ trois](https://exemple.be) après',
  ])('reste identique : %s', (md) => {
    expect(serializeMarkdown(parseMarkdown(md))).toBe(md);
  });
});

it('garde les balises HTML au milieu du texte', () => {
  expect(serializeMarkdown(parseMarkdown('un <br> deux'))).toBe('un <br> deux');
});
