import { describe, it, expect } from 'vitest';
import { extractHeadings } from './headings.js';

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

    expect(extractHeadings(doc)).toEqual([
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

    expect(extractHeadings(doc)).toEqual([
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

    expect(extractHeadings(doc)).toEqual([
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
    expect(result.map(h => h.level)).toEqual([1, 2, 3, 4]);
  });

  it('returns empty array for doc with no headings', () => {
    const doc = {
      descendants(callback) {
        callback({ type: { name: 'paragraph' }, textContent: 'text' });
      },
    };

    expect(extractHeadings(doc)).toEqual([]);
  });
});
