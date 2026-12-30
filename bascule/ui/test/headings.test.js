import assert from 'node:assert/strict';
import { readdirSync, readFileSync } from 'node:fs';
import { describe, it, test } from 'node:test';
import { extractHeadings } from '../static/editor/headings.js';
import { parseMarkdown } from '../static/editor/markdown.js';

// Minimal mock of a ProseMirror doc with descendants()
function mockDoc(headings) {
  return {
    descendants(callback) {
      for (const h of headings) {
        callback({
          type: { name: 'heading' },
          attrs: { level: h.level },
          textContent: h.text,
        });
      }
    },
  };
}

describe('extractHeadings', () => {
  it('extracts headings with correct slugs', () => {
    const doc = mockDoc([
      { level: 2, text: 'Introduction' },
      { level: 3, text: 'Détails' },
      { level: 2, text: 'Conclusion' },
    ]);

    assert.deepEqual(extractHeadings(doc), [
      { level: 2, text: 'Introduction', slug: 'introduction' },
      { level: 3, text: 'Détails', slug: 'details' },
      { level: 2, text: 'Conclusion', slug: 'conclusion' },
    ]);
  });

  it('handles duplicate headings with suffixes', () => {
    const doc = mockDoc([
      { level: 2, text: 'Note' },
      { level: 2, text: 'Note' },
      { level: 2, text: 'Note' },
    ]);

    assert.deepEqual(extractHeadings(doc), [
      { level: 2, text: 'Note', slug: 'note' },
      { level: 2, text: 'Note', slug: 'note-1' },
      { level: 2, text: 'Note', slug: 'note-2' },
    ]);
  });

  it('skips headings with empty slugs', () => {
    const doc = mockDoc([
      { level: 2, text: '---' },
      { level: 2, text: 'Valide' },
    ]);

    assert.deepEqual(extractHeadings(doc), [
      { level: 2, text: 'Valide', slug: 'valide' },
    ]);
  });

  it('preserves heading levels', () => {
    const doc = mockDoc([
      { level: 1, text: 'H1' },
      { level: 2, text: 'H2' },
      { level: 3, text: 'H3' },
      { level: 4, text: 'H4' },
    ]);

    const result = extractHeadings(doc);
    assert.deepEqual(result.map(h => h.level), [1, 2, 3, 4]);
  });

  it('returns empty array for doc with no headings', () => {
    const doc = {
      descendants(callback) {
        callback({ type: { name: 'paragraph' }, textContent: 'text' });
      },
    };

    assert.deepEqual(extractHeadings(doc), []);
  });
});

// Titres écrits à la main sur plusieurs lignes, que l'éditeur montre comme du texte.
const AUTRE_LECTURE = new Set(['fermeture en fin de texte', 'titre sur plusieurs paragraphes']);

// Un lien vers un titre doit mener au titre du site. Un titre sans texte n'est
// pas proposé ; sur le site, il s'appelle « heading ».
test('les ancres sont les identifiants du site', () => {
  const directory = new URL('../../pkg/ssg/testdata/render/', import.meta.url);
  let count = 0;
  for (const file of readdirSync(directory)) {
    let name, source;
    for (const part of `\n${readFileSync(new URL(file, directory), 'utf8')}`.split('\n@@@ ').slice(1)) {
      const [title, ...lines] = part.split('\n');
      if (title.startsWith('html, ')) continue;
      if (title !== 'html') {
        [name, source] = [title, lines.join('\n')];
        continue;
      }
      const ids = [...lines.join('\n').matchAll(/<h[1-6]( id="([^"]*)")?/g)].map((m) => m[2]).filter((id) => !/^heading(-\d+)?$/.test(id));
      if (AUTRE_LECTURE.has(name)) continue;
      assert.deepEqual(extractHeadings(parseMarkdown(source)).map(({ slug }) => slug), ids, `${file} : ${name}`);
      count += ids.length;
    }
  }
  assert.ok(count > 20);
});
