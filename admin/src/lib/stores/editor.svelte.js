import { writeFile } from "../api.js";

/** État du fichier en cours d'édition */
let currentPath = $state(null);
/** Change à chaque chargement, même du même fichier (rechargement, restauration) */
let loadId = $state(0);
let frontMatter = $state(null);
let body = $state("");
let hash = $state("");
let dirty = $state(false);
let saving = $state(false);
let lastSavedAt = $state(null);

/** État de référence pour détecter les modifications réelles */
let initialBody = $state("");
let initialFrontMatter = $state(null);

function isClean(currentBody, currentFm) {
  if (currentBody !== initialBody) return false;
  return JSON.stringify(currentFm) === JSON.stringify(initialFrontMatter);
}

export function getEditorState() {
  return {
    get currentPath() { return currentPath; },
    get loadId() { return loadId; },
    get frontMatter() { return frontMatter; },
    get body() { return body; },
    get hash() { return hash; },
    get dirty() { return dirty; },
    get saving() { return saving; },
    get lastSavedAt() { return lastSavedAt; },
  };
}

export function setCurrentFile(path, fm, content, fileHash = "") {
  currentPath = path;
  loadId += 1;
  frontMatter = fm ? { ...fm } : null;
  body = content;
  hash = fileHash;
  initialBody = content;
  initialFrontMatter = fm ? { ...fm } : null;
  dirty = false;
}

export function updateFrontMatter(fm) {
  frontMatter = { ...fm };
  dirty = !isClean(body, frontMatter);
}

export function updateBody(content) {
  body = content;
  dirty = !isClean(content, frontMatter);
}

export function setSaving(val) {
  saving = val;
}

export function setClean() {
  dirty = false;
  initialBody = body;
  initialFrontMatter = frontMatter ? { ...frontMatter } : null;
  lastSavedAt = new Date().toISOString();
}

export function clearEditor() {
  currentPath = null;
  frontMatter = null;
  body = "";
  hash = "";
  initialBody = "";
  initialFrontMatter = null;
  dirty = false;
  saving = false;
  lastSavedAt = null;
}

export function updateHash(newHash) {
  hash = newHash;
}

export function setInitialBody(content) {
  initialBody = content;
}

// Sauvegarde silencieuse (sans publish) des modifs courantes si dirty.
// Utilisée par le heartbeat avant logout pour inactivité : best-effort,
// on ne veut pas bloquer la déconnexion sur un conflit ou une erreur réseau.
export async function autoSaveIfDirty() {
  if (!dirty || !currentPath) return;
  try {
    const res = await writeFile(currentPath, frontMatter, body, hash);
    if (res?.hash) hash = res.hash;
    setClean();
  } catch (_) {
    // Perte assumée : log silencieux puis on laisse le logout continuer.
  }
}
