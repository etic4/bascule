import { describe, it, expect } from 'vitest';
import { parseContainerHeader, splitGradientParts, extractBalanced } from './attrTokenizer.js';

describe('parseContainerHeader', () => {
  describe('nominal', () => {
    it('parse un nom seul', () => {
      expect(parseContainerHeader('callout')).toEqual({ name: 'callout', attrs: {} });
    });

    it('parse un nom + attrs hex', () => {
      expect(parseContainerHeader('callout bg=#f0f4f8 text=#333')).toEqual({
        name: 'callout',
        attrs: { bg: '#f0f4f8', text: '#333' },
      });
    });

    it('parse un attribut gradient compact', () => {
      expect(parseContainerHeader('callout gradient=to-right,#ff0000,#0000ff')).toEqual({
        name: 'callout',
        attrs: { gradient: 'to-right,#ff0000,#0000ff' },
      });
    });
  });

  describe('valeurs avec espaces dans parenthèses (cœur du fix)', () => {
    it('capture bg=rgb(226, 232, 240) sans casser sur les espaces', () => {
      expect(parseContainerHeader('callout bg=rgb(226, 232, 240)').attrs).toEqual({
        bg: 'rgb(226, 232, 240)',
      });
    });

    it('capture rgba(r, g, b, a)', () => {
      expect(parseContainerHeader('callout bg=rgba(226, 232, 240, 0.5)').attrs).toEqual({
        bg: 'rgba(226, 232, 240, 0.5)',
      });
    });

    it('capture plusieurs valeurs rgb() sur la même ligne', () => {
      expect(
        parseContainerHeader('callout bg=rgb(0, 0, 0) text=rgb(255, 255, 255)').attrs,
      ).toEqual({
        bg: 'rgb(0, 0, 0)',
        text: 'rgb(255, 255, 255)',
      });
    });

    it('capture gradient avec rgb() interne', () => {
      expect(
        parseContainerHeader('callout gradient=to-right,rgb(255, 0, 0),rgb(0, 0, 255)').attrs,
      ).toEqual({
        gradient: 'to-right,rgb(255, 0, 0),rgb(0, 0, 255)',
      });
    });
  });

  describe('valeurs entre guillemets', () => {
    it('retire les guillemets d\'une valeur', () => {
      expect(parseContainerHeader('callout bg="rgb(1, 2, 3)"').attrs).toEqual({
        bg: 'rgb(1, 2, 3)',
      });
    });

    it('supporte un espace dans une valeur entre guillemets', () => {
      expect(parseContainerHeader('callout title="Hello world"').attrs).toEqual({
        title: 'Hello world',
      });
    });
  });

  describe('robustesse', () => {
    it('ignore les whitespaces multiples', () => {
      expect(parseContainerHeader('  callout   bg=#fff   text=#000  ').attrs).toEqual({
        bg: '#fff',
        text: '#000',
      });
    });

    it('ignore les tokens sans `=`', () => {
      expect(parseContainerHeader('callout bg=#fff garbage text=#000').attrs).toEqual({
        bg: '#fff',
        text: '#000',
      });
    });

    it('ligne vide → nom vide', () => {
      expect(parseContainerHeader('')).toEqual({ name: '', attrs: {} });
    });

    it('ne plante pas sur parenthèse déséquilibrée', () => {
      expect(parseContainerHeader('callout bg=rgb(1,2,3')).toBeDefined();
    });
  });
});

describe('splitGradientParts', () => {
  it('split classique sur des #hex', () => {
    expect(splitGradientParts('to right, #ff0000, #0000ff')).toEqual([
      'to right', ' #ff0000', ' #0000ff',
    ]);
  });

  it('préserve rgb() avec virgules internes', () => {
    expect(splitGradientParts('to right, rgb(255, 0, 0), rgb(0, 0, 255)')).toEqual([
      'to right', ' rgb(255, 0, 0)', ' rgb(0, 0, 255)',
    ]);
  });

  it('préserve rgba() imbriqué', () => {
    expect(splitGradientParts('to bottom, rgba(0, 0, 0, 0.5), rgba(255, 255, 255, 1)'))
      .toEqual(['to bottom', ' rgba(0, 0, 0, 0.5)', ' rgba(255, 255, 255, 1)']);
  });

  it('mixe hex et rgb', () => {
    expect(splitGradientParts('45deg, #ff0000, rgb(0, 255, 0)')).toEqual([
      '45deg', ' #ff0000', ' rgb(0, 255, 0)',
    ]);
  });

  it('chaîne vide → 1 part vide', () => {
    expect(splitGradientParts('')).toEqual(['']);
  });

  it('une seule part sans virgule', () => {
    expect(splitGradientParts('foo')).toEqual(['foo']);
  });

  it('ne plante pas sur parenthèse déséquilibrée', () => {
    expect(() => splitGradientParts('a, rgb(1,2')).not.toThrow();
  });
});

describe('extractBalanced', () => {
  it('extrait un linear-gradient simple', () => {
    const style = 'background-image: linear-gradient(to right, #ff0000, #0000ff)';
    expect(extractBalanced(style, 'linear-gradient(')).toBe('to right, #ff0000, #0000ff');
  });

  it('extrait un linear-gradient contenant rgb() (parenthèses imbriquées)', () => {
    const style = 'background-image: linear-gradient(to right, rgb(255, 0, 0), rgb(0, 0, 255))';
    expect(extractBalanced(style, 'linear-gradient(')).toBe(
      'to right, rgb(255, 0, 0), rgb(0, 0, 255)',
    );
  });

  it('extrait un gradient avec rgba imbriqué', () => {
    const style = 'linear-gradient(45deg, rgba(0, 0, 0, 0.5), rgba(255, 255, 255, 1))';
    expect(extractBalanced(style, 'linear-gradient(')).toBe(
      '45deg, rgba(0, 0, 0, 0.5), rgba(255, 255, 255, 1)',
    );
  });

  it('renvoie null si prefix absent', () => {
    expect(extractBalanced('plain text', 'linear-gradient(')).toBeNull();
  });

  it('renvoie null si non balancé', () => {
    expect(extractBalanced('linear-gradient(to right, rgb(255, 0, 0', 'linear-gradient(')).toBeNull();
  });

  it('gère du contenu avant/après le prefix', () => {
    const style = 'color: red; background-image: linear-gradient(to right, #fff, #000); padding: 1em';
    expect(extractBalanced(style, 'linear-gradient(')).toBe('to right, #fff, #000');
  });
});
