import assert from 'node:assert/strict';
import { describe, it } from 'node:test';
import { normalizeColorToHex } from '../static/editor/colors.js';

describe('normalizeColorToHex', () => {
  describe('#hex', () => {
    it('conserve un hex 6 chiffres en minuscules', () => {
      assert.equal(normalizeColorToHex('#abcdef'), '#abcdef');
      assert.equal(normalizeColorToHex('#ABCDEF'), '#abcdef');
    });

    it('étend un hex 3 chiffres en 6 chiffres', () => {
      assert.equal(normalizeColorToHex('#abc'), '#aabbcc');
      assert.equal(normalizeColorToHex('#F00'), '#ff0000');
      assert.equal(normalizeColorToHex('#fff'), '#ffffff');
    });

    it('ignore le canal alpha (#hex8)', () => {
      assert.equal(normalizeColorToHex('#aabbccdd'), '#aabbcc');
    });

    it('tolère les espaces autour', () => {
      assert.equal(normalizeColorToHex('  #ff0000  '), '#ff0000');
    });

    it('rejette un hex 4, 5 ou 7 chiffres', () => {
      assert.equal(normalizeColorToHex('#abcd'), null);
      assert.equal(normalizeColorToHex('#abcde'), null);
      assert.equal(normalizeColorToHex('#abcdefg'), null);
    });

    it('rejette un hex invalide', () => {
      assert.equal(normalizeColorToHex('#zzzzzz'), null);
      assert.equal(normalizeColorToHex('#'), null);
      assert.equal(normalizeColorToHex('abc'), null);
    });
  });

  describe('rgb(...) / rgba(...)', () => {
    it('convertit rgb(r, g, b) en #hex', () => {
      assert.equal(normalizeColorToHex('rgb(255, 0, 0)'), '#ff0000');
      assert.equal(normalizeColorToHex('rgb(0, 0, 0)'), '#000000');
      assert.equal(normalizeColorToHex('rgb(255, 255, 255)'), '#ffffff');
      assert.equal(normalizeColorToHex('rgb(226, 232, 240)'), '#e2e8f0');
    });

    it('tolère les variations de whitespace', () => {
      assert.equal(normalizeColorToHex('rgb(255,0,0)'), '#ff0000');
      assert.equal(normalizeColorToHex('rgb(  255 ,  0 ,  0  )'), '#ff0000');
      assert.equal(normalizeColorToHex('RGB(255, 0, 0)'), '#ff0000');
    });

    it('convertit rgba(...) en ignorant l\'alpha', () => {
      assert.equal(normalizeColorToHex('rgba(255, 0, 0, 0.5)'), '#ff0000');
      assert.equal(normalizeColorToHex('rgba(226, 232, 240, 1)'), '#e2e8f0');
      assert.equal(normalizeColorToHex('rgba(0, 0, 0, 0)'), '#000000');
    });

    it('pad les valeurs à 2 chiffres', () => {
      assert.equal(normalizeColorToHex('rgb(1, 2, 3)'), '#010203');
      assert.equal(normalizeColorToHex('rgb(15, 15, 15)'), '#0f0f0f');
    });

    it('rejette les valeurs hors bornes', () => {
      assert.equal(normalizeColorToHex('rgb(256, 0, 0)'), null);
      assert.equal(normalizeColorToHex('rgb(0, 999, 0)'), null);
    });

    it('rejette les formes incomplètes', () => {
      assert.equal(normalizeColorToHex('rgb(255, 0)'), null);
      assert.equal(normalizeColorToHex('rgb()'), null);
      assert.equal(normalizeColorToHex('rgb(255, 0, 0'), null);
    });

    it('rejette les unités % (non supportées)', () => {
      assert.equal(normalizeColorToHex('rgb(100%, 0%, 0%)'), null);
    });
  });

  describe('named colors', () => {
    it('convertit les noms communs', () => {
      assert.equal(normalizeColorToHex('red'), '#ff0000');
      assert.equal(normalizeColorToHex('black'), '#000000');
      assert.equal(normalizeColorToHex('white'), '#ffffff');
      assert.equal(normalizeColorToHex('yellow'), '#ffff00');
    });

    it('accepte la casse', () => {
      assert.equal(normalizeColorToHex('RED'), '#ff0000');
      assert.equal(normalizeColorToHex('Red'), '#ff0000');
    });

    it('accepte grey ET gray', () => {
      assert.equal(normalizeColorToHex('grey'), '#808080');
      assert.equal(normalizeColorToHex('gray'), '#808080');
    });

    it('rejette les noms inconnus', () => {
      assert.equal(normalizeColorToHex('burntsienna'), null);
      assert.equal(normalizeColorToHex('foo'), null);
    });
  });

  describe('inputs invalides', () => {
    it('renvoie null pour null / undefined / vide', () => {
      assert.equal(normalizeColorToHex(null), null);
      assert.equal(normalizeColorToHex(undefined), null);
      assert.equal(normalizeColorToHex(''), null);
      assert.equal(normalizeColorToHex('   '), null);
    });

    it('renvoie null pour hsl(...) (non supporté)', () => {
      assert.equal(normalizeColorToHex('hsl(120, 50%, 50%)'), null);
    });

    it('renvoie null pour expressions CSS hostiles', () => {
      assert.equal(normalizeColorToHex('url(bad.png)'), null);
      assert.equal(normalizeColorToHex('javascript:alert(1)'), null);
      assert.equal(normalizeColorToHex('expression(1)'), null);
    });

    it('renvoie null pour un nombre ou un objet', () => {
      assert.equal(normalizeColorToHex(123), null);
      assert.equal(normalizeColorToHex({}), null);
      assert.equal(normalizeColorToHex([]), null);
    });
  });

  describe('idempotence', () => {
    it('normalize(normalize(x)) === normalize(x)', () => {
      const cases = ['#abc', '#ABCDEF', 'rgb(1, 2, 3)', 'rgba(4, 5, 6, 0.7)', 'red', 'gray'];
      for (const v of cases) {
        const once = normalizeColorToHex(v);
        const twice = normalizeColorToHex(once);
        assert.equal(twice, once);
      }
    });
  });
});
