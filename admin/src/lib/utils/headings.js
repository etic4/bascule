import { slugify } from '../../../../bascule/ui/static/slugify.js';

/**
 * Extract headings from a ProseMirror document with computed slugs.
 * Duplicate slugs get suffixed -1, -2, etc. (matches Go FrenchIDs logic).
 */
export function extractHeadings(doc) {
  const headings = [];
  const slugCounts = {};

  doc.descendants((node) => {
    if (node.type.name === 'heading') {
      const text = node.textContent;
      const base = slugify(text);
      if (!base) return;

      const count = slugCounts[base] || 0;
      slugCounts[base] = count + 1;

      headings.push({
        level: node.attrs.level,
        text,
        slug: count === 0 ? base : `${base}-${count}`,
      });
    }
  });

  return headings;
}
