import { describe, it, expect } from 'vitest';
import { migrateLegacyStorage } from './legacyStorage.js';

function fakeStorage(initial) {
  const data = new Map(Object.entries(initial));
  return {
    getItem: (k) => (data.has(k) ? data.get(k) : null),
    setItem: (k, v) => data.set(k, v),
    removeItem: (k) => data.delete(k),
    dump: () => Object.fromEntries(data),
  };
}

describe('migrateLegacyStorage', () => {
  it('reprend les préférences et renomme le thème', () => {
    const s = fakeStorage({
      'margadmin-theme': '{"theme":"margo","accents":{"margo":"#7B1FA2","shadcn":null}}',
      'margadmin-locale': 'en',
      'margadmin-sidebar-width': '300',
      'margadmin-token': 'perime',
    });
    migrateLegacyStorage(s);
    expect(s.dump()).toEqual({
      'bascule-theme': '{"theme":"bascule","accents":{"bascule":"#7B1FA2","shadcn":null}}',
      'bascule-locale': 'en',
      'bascule-sidebar-width': '300',
    });
  });

  it("n'écrase pas les nouvelles préférences", () => {
    const s = fakeStorage({ 'margadmin-locale': 'en', 'bascule-locale': 'fr' });
    migrateLegacyStorage(s);
    expect(s.dump()).toEqual({ 'bascule-locale': 'fr' });
  });
});
