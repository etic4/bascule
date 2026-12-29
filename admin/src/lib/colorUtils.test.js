import { describe, it, expect } from 'vitest';
import { hexToRgb, hexToHsl, hslToHex, contrastRatio } from './colorUtils.js';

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
