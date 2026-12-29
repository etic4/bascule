// Reprend les préférences enregistrées dans le navigateur par Margo, l'ancien
// nom de Bascule. À supprimer une fois tous les sites migrés.
const KEYS = ['theme', 'locale', 'sidebar-width'];

export function migrateLegacyStorage(storage) {
  try {
    for (const key of KEYS) {
      const oldKey = `margadmin-${key}`;
      const value = storage.getItem(oldKey);
      if (value === null) continue;
      if (storage.getItem(`bascule-${key}`) === null) {
        // Le thème par défaut s'appelait « margo ».
        storage.setItem(`bascule-${key}`, value.replaceAll('"margo"', '"bascule"'));
      }
      storage.removeItem(oldKey);
    }
    storage.removeItem('margadmin-token');
  } catch { /* stockage indisponible : préférences par défaut */ }
}
