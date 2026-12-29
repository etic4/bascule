// Formatage de dates pour affichage dans l'UI.

/**
 * Formatte une date ISO en "JJ/MM/YY à HH:MM" (locale fr-FR).
 * Retourne "--" si l'entrée est absente ou invalide.
 */
export function formatDateTime(iso) {
  if (!iso) return "--";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "--";
  const date = d.toLocaleDateString("fr-FR", {
    day: "2-digit",
    month: "2-digit",
    year: "2-digit",
  });
  const time = d.toLocaleTimeString("fr-FR", {
    hour: "2-digit",
    minute: "2-digit",
  });
  return `${date} à ${time}`;
}
