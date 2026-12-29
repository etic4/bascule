import { t } from "../stores/i18n.svelte.js";

/**
 * Formatte une date ISO en durée écoulée ("il y a 5 min"), dans la langue de l'UI.
 * Retourne "" si l'entrée est absente ou invalide.
 */
export function formatRelative(iso, now = Date.now()) {
  if (!iso) return "";
  const then = new Date(iso).getTime();
  if (Number.isNaN(then)) return "";
  const s = Math.floor(Math.max(0, now - then) / 1000);
  if (s < 10) return t("time_just_now");
  if (s < 60) return t("time_seconds", { n: s });
  const m = Math.floor(s / 60);
  if (m < 60) return t("time_minutes", { n: m });
  const h = Math.floor(m / 60);
  if (h < 24) return t("time_hours", { n: h });
  return t("time_days", { n: Math.floor(h / 24) });
}
