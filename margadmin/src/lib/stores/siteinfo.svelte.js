/** État des métadonnées du site (champs par section, port preview, etc.) */
import { getSiteInfo } from '../api.js';

let siteInfo = $state(null);
let loading = $state(false);
let error = $state(null);

export async function loadSiteInfo() {
  loading = true;
  error = null;
  try {
    siteInfo = await getSiteInfo();
  } catch (e) {
    error = e;
  } finally {
    loading = false;
  }
}

export function getSiteInfoState() {
  return {
    get info() { return siteInfo; },
    get loading() { return loading; },
    get error() { return error; },
  };
}

/** Extrait le nom de la section depuis un chemin (ex: "agenda/page.md" → "agenda") */
function sectionNameFromPath(path) {
  if (!path) return null;
  const parts = path.split('/');
  return parts[0] || null;
}

/** Retourne les FieldDef[] pour un chemin donné */
export function getFieldsForPath(path) {
  if (!siteInfo || !path) return null;
  const section = sectionNameFromPath(path);
  if (!section || !siteInfo.sections || !siteInfo.sections[section]) return null;

  const cfg = siteInfo.sections[section];
  const isSection = path.endsWith('/') || path.endsWith('_index.md');
  return isSection ? cfg.section_fields : cfg.page_fields;
}
