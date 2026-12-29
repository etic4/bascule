import { listContent, reorderItems } from "../api.js";

/** Arbre de contenu (sections + pages) */
let tree = $state([]);
let loading = $state(false);
let error = $state(null);

export function getContentTree() {
  return {
    get tree() { return tree; },
    get loading() { return loading; },
    get error() { return error; },
  };
}

export async function refreshContent() {
  loading = true;
  error = null;
  try {
    tree = (await listContent()) || [];
  } catch (e) {
    error = e;
    tree = [];
  } finally {
    loading = false;
  }
}

export async function reorderSections(fromIndex, toIndex) {
  // Move section in the array
  const items = [...tree];
  const [moved] = items.splice(fromIndex, 1);
  items.splice(toIndex, 0, moved);
  tree = items;

  // Recalculate weights and persist
  const updates = items.map((section, i) => ({
    path: section.path.replace(/\/$/, "") + "/_index.md",
    weight: (i + 1) * 10,
  }));

  try {
    await reorderItems(updates);
    await refreshContent();
  } catch (e) {
    error = e;
    await refreshContent();
  }
}

export async function reorderPages(sectionName, fromIndex, toIndex) {
  // Find the section and move the page
  const sectionIndex = tree.findIndex(s => s.name === sectionName);
  if (sectionIndex === -1) return;

  const section = tree[sectionIndex];
  const pages = [...section.children];
  const [moved] = pages.splice(fromIndex, 1);
  pages.splice(toIndex, 0, moved);

  // Update tree optimistically
  tree = tree.map((s, i) =>
    i === sectionIndex ? { ...s, children: pages } : s
  );

  // Recalculate weights and persist
  const updates = pages.map((page, i) => ({
    path: page.path,
    weight: (i + 1) * 10,
  }));

  try {
    await reorderItems(updates);
    await refreshContent();
  } catch (e) {
    error = e;
    await refreshContent();
  }
}
