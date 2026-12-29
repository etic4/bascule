import { describe, it, expect } from 'vitest';
import { normalizeColorToHex, hexToRgb, hexToHsl, hslToHex, contrastRatio } from './colorUtils.js';

describe('normalizeColorToHex', () => {
  describe('#hex', () => {
    it('conserve un hex 6 chiffres en minuscules', () => {
      expect(normalizeColorToHex('#abcdef')).toBe('#abcdef');
      expect(normalizeColorToHex('#ABCDEF')).toBe('#abcdef');
    });

    it('étend un hex 3 chiffres en 6 chiffres', () => {
      expect(normalizeColorToHex('#abc')).toBe('#aabbcc');
      expect(normalizeColorToHex('#F00')).toBe('#ff0000');
      expect(normalizeColorToHex('#fff')).toBe('#ffffff');
    });

    it('ignore le canal alpha (#hex8)', () => {
      expect(normalizeColorToHex('#aabbccdd')).toBe('#aabbcc');
    });

    it('tolère les espaces autour', () => {
      expect(normalizeColorToHex('  #ff0000  ')).toBe('#ff0000');
    });

    it('rejette un hex 4, 5 ou 7 chiffres', () => {
      expect(normalizeColorToHex('#abcd')).toBeNull();
      expect(normalizeColorToHex('#abcde')).toBeNull();
      expect(normalizeColorToHex('#abcdefg')).toBeNull();
    });

    it('rejette un hex invalide', () => {
      expect(normalizeColorToHex('#zzzzzz')).toBeNull();
      expect(normalizeColorToHex('#')).toBeNull();
      expect(normalizeColorToHex('abc')).toBeNull();
    });
  });

  describe('rgb(...) / rgba(...)', () => {
    it('convertit rgb(r, g, b) en #hex', () => {
      expect(normalizeColorToHex('rgb(255, 0, 0)')).toBe('#ff0000');
      expect(normalizeColorToHex('rgb(0, 0, 0)')).toBe('#000000');
      expect(normalizeColorToHex('rgb(255, 255, 255)')).toBe('#ffffff');
      expect(normalizeColorToHex('rgb(226, 232, 240)')).toBe('#e2e8f0');
    });

    it('tolère les variations de whitespace', () => {
      expect(normalizeColorToHex('rgb(255,0,0)')).toBe('#ff0000');
      expect(normalizeColorToHex('rgb(  255 ,  0 ,  0  )')).toBe('#ff0000');
      expect(normalizeColorToHex('RGB(255, 0, 0)')).toBe('#ff0000');
    });

    it('convertit rgba(...) en ignorant l\'alpha', () => {
      expect(normalizeColorToHex('rgba(255, 0, 0, 0.5)')).toBe('#ff0000');
      expect(normalizeColorToHex('rgba(226, 232, 240, 1)')).toBe('#e2e8f0');
      expect(normalizeColorToHex('rgba(0, 0, 0, 0)')).toBe('#000000');
    });

    it('pad les valeurs à 2 chiffres', () => {
      expect(normalizeColorToHex('rgb(1, 2, 3)')).toBe('#010203');
      expect(normalizeColorToHex('rgb(15, 15, 15)')).toBe('#0f0f0f');
    });

    it('rejette les valeurs hors bornes', () => {
      expect(normalizeColorToHex('rgb(256, 0, 0)')).toBeNull();
      expect(normalizeColorToHex('rgb(0, 999, 0)')).toBeNull();
    });

    it('rejette les formes incomplètes', () => {
      expect(normalizeColorToHex('rgb(255, 0)')).toBeNull();
      expect(normalizeColorToHex('rgb()')).toBeNull();
      expect(normalizeColorToHex('rgb(255, 0, 0')).toBeNull();
    });

    it('rejette les unités % (non supportées)', () => {
      expect(normalizeColorToHex('rgb(100%, 0%, 0%)')).toBeNull();
    });
  });

  describe('named colors', () => {
    it('convertit les noms communs', () => {
      expect(normalizeColorToHex('red')).toBe('#ff0000');
      expect(normalizeColorToHex('black')).toBe('#000000');
      expect(normalizeColorToHex('white')).toBe('#ffffff');
      expect(normalizeColorToHex('yellow')).toBe('#ffff00');
    });

    it('accepte la casse', () => {
      expect(normalizeColorToHex('RED')).toBe('#ff0000');
      expect(normalizeColorToHex('Red')).toBe('#ff0000');
    });

    it('accepte grey ET gray', () => {
      expect(normalizeColorToHex('grey')).toBe('#808080');
      expect(normalizeColorToHex('gray')).toBe('#808080');
    });

    it('rejette les noms inconnus', () => {
      expect(normalizeColorToHex('burntsienna')).toBeNull();
      expect(normalizeColorToHex('foo')).toBeNull();
    });
  });

  describe('inputs invalides', () => {
    it('renvoie null pour null / undefined / vide', () => {
      expect(normalizeColorToHex(null)).toBeNull();
      expect(normalizeColorToHex(undefined)).toBeNull();
      expect(normalizeColorToHex('')).toBeNull();
      expect(normalizeColorToHex('   ')).toBeNull();
    });

    it('renvoie null pour hsl(...) (non supporté)', () => {
      expect(normalizeColorToHex('hsl(120, 50%, 50%)')).toBeNull();
    });

    it('renvoie null pour expressions CSS hostiles', () => {
      expect(normalizeColorToHex('url(bad.png)')).toBeNull();
      expect(normalizeColorToHex('javascript:alert(1)')).toBeNull();
      expect(normalizeColorToHex('expression(1)')).toBeNull();
    });

    it('renvoie null pour un nombre ou un objet', () => {
      expect(normalizeColorToHex(123)).toBeNull();
      expect(normalizeColorToHex({})).toBeNull();
      expect(normalizeColorToHex([])).toBeNull();
    });
  });

  describe('idempotence', () => {
    it('normalize(normalize(x)) === normalize(x)', () => {
      const cases = ['#abc', '#ABCDEF', 'rgb(1, 2, 3)', 'rgba(4, 5, 6, 0.7)', 'red', 'gray'];
      for (const v of cases) {
        const once = normalizeColorToHex(v);
        const twice = normalizeColorToHex(once);
        expect(twice).toBe(once);
      }
    });
  });
});

describe('hexToRgb (existant, contrôle de non-régression)', () => {
  it('décompose un hex en r/g/b', () => {
    expect(hexToRgb('#ff0000')).toEqual({ r: 255, g: 0, b: 0 });
    expect(hexToRgb('#e2e8f0')).toEqual({ r: 226, g: 232, b: 240 });
  });
});

describe('hexToHsl / hslToHex (existant, contrôle de non-régression)', () => {
  it('round-trip raisonnable', () => {
    const { h, s, l } = hexToHsl('#ff0000');
    const back = hslToHex(h, s, l);
    expect(back).toBe('#ff0000');
  });
});

describe('contrastRatio (existant, contrôle de non-régression)', () => {
  it('noir sur blanc = 21', () => {
    expect(contrastRatio('#000000', '#ffffff')).toBeCloseTo(21, 0);
  });
});
