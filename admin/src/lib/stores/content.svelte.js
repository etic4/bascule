import { listContent, reorderContent } from "../api.js";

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

/** Les index sont ceux des sections affichées, sans la page d'accueil. */
export function reorderSections(fromIndex, toIndex) {
  return reorder(tree.filter((n) => n.is_section).map((n) => `${n.path}_index.md`), fromIndex, toIndex);
}

/** Les index sont ceux des pages affichées, sans les sous-sections. */
export function reorderPages(sectionName, fromIndex, toIndex) {
  const section = tree.find((s) => s.name === sectionName);
  return reorder(section.children.filter((n) => !n.is_section).map((n) => n.path), fromIndex, toIndex);
}

async function reorder(paths, fromIndex, toIndex) {
  paths.splice(toIndex, 0, ...paths.splice(fromIndex, 1));
  try {
    await reorderContent(paths);
    await refreshContent();
  } catch (e) {
    await refreshContent();
    error = e;
  }
}
