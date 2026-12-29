import { Plugin } from 'prosemirror-state';
import { Mapping } from 'prosemirror-transform';
import { slugify } from '../../../../bascule/ui/static/slugify.js';

/**
 * Collect headings with their positions, node references, and computed slugs.
 * Duplicate slugs get suffixed -1, -2, etc. (matches Go FrenchIDs logic).
 */
function collectHeadingSlugs(doc) {
  const headings = [];
  const slugCounts = {};
  doc.descendants((node, pos) => {
    if (node.type.name === 'heading') {
      const base = slugify(node.textContent);
      if (!base) return;
      const count = slugCounts[base] || 0;
      slugCounts[base] = count + 1;
      headings.push({
        pos,
        node,
        slug: count === 0 ? base : `${base}-${count}`,
      });
    }
  });
  return headings;
}

/**
 * ProseMirror plugin that auto-updates anchor links (#slug) when headings change.
 * Uses appendTransaction to produce a grouped transaction (undo reverses both).
 */
export function anchorSyncPlugin() {
  return new Plugin({
    appendTransaction(transactions, oldState, newState) {
      if (!transactions.some(tr => tr.docChanged)) return null;

      // Cumulative mapping: old positions → new positions
      const mapping = new Mapping(
        transactions.flatMap(tr => [...tr.mapping.maps])
      );

      const oldHeadings = collectHeadingSlugs(oldState.doc);

      // Quick count of headings in new doc (no slugify needed)
      let newHeadingCount = 0;
      newState.doc.descendants(node => {
        if (node.type.name === 'heading') newHeadingCount++;
      });

      // Short-circuit: check if any heading actually changed.
      // ProseMirror structural sharing: unmodified nodes keep the same reference.
      let anyChanged = oldHeadings.length !== newHeadingCount;
      if (!anyChanged) {
        for (const oh of oldHeadings) {
          const mappedPos = mapping.map(oh.pos);
          const $pos = newState.doc.resolve(mappedPos);
          const newNode = $pos.nodeAfter;
          if (!newNode || newNode.type.name !== 'heading' || newNode !== oh.node) {
            anyChanged = true;
            break;
          }
        }
      }
      if (!anyChanged) return null;

      // Build complete slug map of the new doc (all headings)
      // so duplicate counters are correct even with added headings.
      const newHeadingsByPos = {};
      const newSlugCounts = {};
      newState.doc.descendants((node, pos) => {
        if (node.type.name === 'heading') {
          const base = slugify(node.textContent);
          if (!base) return;
          const count = newSlugCounts[base] || 0;
          newSlugCounts[base] = count + 1;
          newHeadingsByPos[pos] = count === 0 ? base : `${base}-${count}`;
        }
      });

      // Compare old → new via mapping to find renames
      const renames = {};
      for (const oh of oldHeadings) {
        const mappedPos = mapping.map(oh.pos);
        const newSlug = newHeadingsByPos[mappedPos];
        if (newSlug && newSlug !== oh.slug) {
          renames['#' + oh.slug] = '#' + newSlug;
        }
      }

      if (Object.keys(renames).length === 0) return null;

      // Collect replacements in one pass (snapshot of original hrefs)
      // to avoid double-renaming when duplicate suffixes cascade.
      const updates = [];
      newState.doc.descendants((node, pos) => {
        node.marks.forEach(mark => {
          if (mark.type.name === 'link' && renames[mark.attrs.href]) {
            updates.push({
              pos,
              end: pos + node.nodeSize,
              mark,
              newHref: renames[mark.attrs.href],
            });
          }
        });
      });

      if (updates.length === 0) return null;

      // Apply all replacements
      const tr = newState.tr;
      for (const { pos, end, mark, newHref } of updates) {
        tr.removeMark(pos, end, mark);
        tr.addMark(pos, end,
          mark.type.create({ ...mark.attrs, href: newHref })
        );
      }

      return tr.steps.length > 0 ? tr : null;
    },
  });
}
