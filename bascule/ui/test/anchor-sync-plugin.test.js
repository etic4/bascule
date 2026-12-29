import assert from 'node:assert/strict';
import { describe, it } from 'node:test';
import { EditorState } from '../static/vendor/prosemirror.js';
import { schema } from '../static/editor/schema.js';
import { anchorSyncPlugin } from '../static/editor/anchor-sync-plugin.js';
import { history, undo } from '../static/vendor/prosemirror.js';

/**
 * Create an EditorState with the anchorSync plugin and optional history.
 */
function createState(doc, withHistory = false) {
  const plugins = [anchorSyncPlugin()];
  if (withHistory) plugins.push(history());
  return EditorState.create({ doc, schema, plugins });
}

/**
 * Build a doc with headings and paragraphs containing optional anchor links.
 */
function buildDoc(blocks) {
  const nodes = blocks.map(b => {
    if (b.type === 'heading') {
      return schema.nodes.heading.create(
        { level: b.level || 2 },
        b.text ? [schema.text(b.text)] : []
      );
    }
    if (b.type === 'paragraph' && b.link) {
      const mark = schema.marks.link.create({ href: b.link.href });
      const linkText = schema.text(b.link.text, [mark]);
      return schema.nodes.paragraph.create(null, [linkText]);
    }
    if (b.type === 'paragraph') {
      return schema.nodes.paragraph.create(
        null,
        b.text ? [schema.text(b.text)] : []
      );
    }
    return null;
  }).filter(Boolean);
  return schema.nodes.doc.create(null, nodes);
}

/**
 * Replace the text content of the first heading matching oldText.
 */
function renameHeading(state, oldText, newText) {
  let targetPos = null;
  let targetNode = null;
  state.doc.descendants((node, pos) => {
    if (!targetPos && node.type.name === 'heading' && node.textContent === oldText) {
      targetPos = pos;
      targetNode = node;
    }
  });
  if (targetPos === null) throw new Error(`Heading "${oldText}" not found`);

  const from = targetPos + 1; // inside the heading node
  const to = from + targetNode.content.size;
  const tr = state.tr.replaceWith(from, to, schema.text(newText));
  return state.apply(tr);
}

/**
 * Delete the first heading matching text.
 */
function deleteHeading(state, text) {
  let targetPos = null;
  let targetNode = null;
  state.doc.descendants((node, pos) => {
    if (!targetPos && node.type.name === 'heading' && node.textContent === text) {
      targetPos = pos;
      targetNode = node;
    }
  });
  if (targetPos === null) throw new Error(`Heading "${text}" not found`);

  const tr = state.tr.delete(targetPos, targetPos + targetNode.nodeSize);
  return state.apply(tr);
}

/**
 * Get all anchor link hrefs from a state's doc.
 */
function getAnchorLinks(state) {
  const links = [];
  state.doc.descendants((node) => {
    node.marks.forEach(mark => {
      if (mark.type.name === 'link' && mark.attrs.href.startsWith('#')) {
        links.push(mark.attrs.href);
      }
    });
  });
  return links;
}

describe('anchorSyncPlugin', () => {
  it('updates anchor link when heading is renamed', () => {
    const doc = buildDoc([
      { type: 'heading', text: 'Intro' },
      { type: 'paragraph', link: { href: '#intro', text: 'voir intro' } },
    ]);

    const state = createState(doc);
    const newState = renameHeading(state, 'Intro', 'Introduction');

    assert.deepEqual(getAnchorLinks(newState), ['#introduction']);
  });

  it('does not modify links when heading text unchanged', () => {
    const doc = buildDoc([
      { type: 'heading', text: 'Intro' },
      { type: 'paragraph', link: { href: '#intro', text: 'voir intro' } },
      { type: 'paragraph', text: 'Some other change' },
    ]);

    const state = createState(doc);
    // Modify a paragraph, not a heading
    const from = state.doc.content.size - 2;
    const tr = state.tr.insertText('!', from);
    const newState = state.apply(tr);

    assert.deepEqual(getAnchorLinks(newState), ['#intro']);
  });

  it('leaves orphaned links when heading is deleted', () => {
    const doc = buildDoc([
      { type: 'heading', text: 'Intro' },
      { type: 'paragraph', link: { href: '#intro', text: 'voir intro' } },
    ]);

    const state = createState(doc);
    const newState = deleteHeading(state, 'Intro');

    // Link should remain unchanged (orphaned)
    assert.deepEqual(getAnchorLinks(newState), ['#intro']);
  });

  it('handles undo after rename', () => {
    const doc = buildDoc([
      { type: 'heading', text: 'Intro' },
      { type: 'paragraph', link: { href: '#intro', text: 'voir intro' } },
    ]);

    const state = createState(doc, true);
    const renamed = renameHeading(state, 'Intro', 'Introduction');

    assert.deepEqual(getAnchorLinks(renamed), ['#introduction']);

    // Undo: prosemirror-history's undo takes (state, dispatch)
    let undoneState = renamed;
    undo(renamed, (tr) => {
      undoneState = renamed.apply(tr);
    });

    // Verify undo actually changed the state
    assert.notDeepEqual(undoneState.doc, renamed.doc);

    // Heading text should be restored
    let headingText = null;
    undoneState.doc.descendants((node) => {
      if (node.type.name === 'heading') headingText = node.textContent;
    });
    assert.equal(headingText, 'Intro');

    // Link should be restored too
    assert.deepEqual(getAnchorLinks(undoneState), ['#intro']);
  });
});
