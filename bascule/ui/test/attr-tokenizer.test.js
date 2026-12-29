import assert from 'node:assert/strict';
import { describe, it } from 'node:test';
import { parseContainerHeader, splitGradientParts, extractBalanced } from '../static/editor/attr-tokenizer.js';

describe('parseContainerHeader', () => {
  describe('nominal', () => {
    it('parse un nom seul', () => {
      assert.deepEqual(parseContainerHeader('callout'), { name: 'callout', attrs: {} });
    });

    it('parse un nom + attrs hex', () => {
      assert.deepEqual(parseContainerHeader('callout bg=#f0f4f8 text=#333'), {
        name: 'callout',
        attrs: { bg: '#f0f4f8', text: '#333' },
      });
    });

    it('parse un attribut gradient compact', () => {
      assert.deepEqual(parseContainerHeader('callout gradient=to-right,#ff0000,#0000ff'), {
        name: 'callout',
        attrs: { gradient: 'to-right,#ff0000,#0000ff' },
      });
    });
  });

  describe('valeurs avec espaces dans parenthèses (cœur du fix)', () => {
    it('capture bg=rgb(226, 232, 240) sans casser sur les espaces', () => {
      assert.deepEqual(parseContainerHeader('callout bg=rgb(226, 232, 240)').attrs, {
        bg: 'rgb(226, 232, 240)',
      });
    });

    it('capture rgba(r, g, b, a)', () => {
      assert.deepEqual(parseContainerHeader('callout bg=rgba(226, 232, 240, 0.5)').attrs, {
        bg: 'rgba(226, 232, 240, 0.5)',
      });
    });

    it('capture plusieurs valeurs rgb() sur la même ligne', () => {
      assert.deepEqual(parseContainerHeader('callout bg=rgb(0, 0, 0) text=rgb(255, 255, 255)').attrs, {
        bg: 'rgb(0, 0, 0)',
        text: 'rgb(255, 255, 255)',
      });
    });

    it('capture gradient avec rgb() interne', () => {
      assert.deepEqual(parseContainerHeader('callout gradient=to-right,rgb(255, 0, 0),rgb(0, 0, 255)').attrs, {
        gradient: 'to-right,rgb(255, 0, 0),rgb(0, 0, 255)',
      });
    });
  });

  describe('valeurs entre guillemets', () => {
    it('retire les guillemets d\'une valeur', () => {
      assert.deepEqual(parseContainerHeader('callout bg="rgb(1, 2, 3)"').attrs, {
        bg: 'rgb(1, 2, 3)',
      });
    });

    it('supporte un espace dans une valeur entre guillemets', () => {
      assert.deepEqual(parseContainerHeader('callout title="Hello world"').attrs, {
        title: 'Hello world',
      });
    });
  });

  describe('robustesse', () => {
    it('ignore les whitespaces multiples', () => {
      assert.deepEqual(parseContainerHeader('  callout   bg=#fff   text=#000  ').attrs, {
        bg: '#fff',
        text: '#000',
      });
    });

    it('ignore les tokens sans `=`', () => {
      assert.deepEqual(parseContainerHeader('callout bg=#fff garbage text=#000').attrs, {
        bg: '#fff',
        text: '#000',
      });
    });

    it('ligne vide → nom vide', () => {
      assert.deepEqual(parseContainerHeader(''), { name: '', attrs: {} });
    });

    it('ne plante pas sur parenthèse déséquilibrée', () => {
      assert.ok(parseContainerHeader('callout bg=rgb(1,2,3'));
    });
  });
});

describe('splitGradientParts', () => {
  it('split classique sur des #hex', () => {
    assert.deepEqual(splitGradientParts('to right, #ff0000, #0000ff'), [
      'to right', ' #ff0000', ' #0000ff',
    ]);
  });

  it('préserve rgb() avec virgules internes', () => {
    assert.deepEqual(splitGradientParts('to right, rgb(255, 0, 0), rgb(0, 0, 255)'), [
      'to right', ' rgb(255, 0, 0)', ' rgb(0, 0, 255)',
    ]);
  });

  it('préserve rgba() imbriqué', () => {
    assert.deepEqual(splitGradientParts('to bottom, rgba(0, 0, 0, 0.5), rgba(255, 255, 255, 1)'), ['to bottom', ' rgba(0, 0, 0, 0.5)', ' rgba(255, 255, 255, 1)']);
  });

  it('mixe hex et rgb', () => {
    assert.deepEqual(splitGradientParts('45deg, #ff0000, rgb(0, 255, 0)'), [
      '45deg', ' #ff0000', ' rgb(0, 255, 0)',
    ]);
  });

  it('chaîne vide → 1 part vide', () => {
    assert.deepEqual(splitGradientParts(''), ['']);
  });

  it('une seule part sans virgule', () => {
    assert.deepEqual(splitGradientParts('foo'), ['foo']);
  });

  it('ne plante pas sur parenthèse déséquilibrée', () => {
    assert.doesNotThrow(() => splitGradientParts('a, rgb(1,2'));
  });
});

describe('extractBalanced', () => {
  it('extrait un linear-gradient simple', () => {
    const style = 'background-image: linear-gradient(to right, #ff0000, #0000ff)';
    assert.equal(extractBalanced(style, 'linear-gradient('), 'to right, #ff0000, #0000ff');
  });

  it('extrait un linear-gradient contenant rgb() (parenthèses imbriquées)', () => {
    const style = 'background-image: linear-gradient(to right, rgb(255, 0, 0), rgb(0, 0, 255))';
    assert.equal(extractBalanced(style, 'linear-gradient('), 'to right, rgb(255, 0, 0), rgb(0, 0, 255)');
  });

  it('extrait un gradient avec rgba imbriqué', () => {
    const style = 'linear-gradient(45deg, rgba(0, 0, 0, 0.5), rgba(255, 255, 255, 1))';
    assert.equal(extractBalanced(style, 'linear-gradient('), '45deg, rgba(0, 0, 0, 0.5), rgba(255, 255, 255, 1)');
  });

  it('renvoie null si prefix absent', () => {
    assert.equal(extractBalanced('plain text', 'linear-gradient('), null);
  });

  it('renvoie null si non balancé', () => {
    assert.equal(extractBalanced('linear-gradient(to right, rgb(255, 0, 0', 'linear-gradient('), null);
  });

  it('gère du contenu avant/après le prefix', () => {
    const style = 'color: red; background-image: linear-gradient(to right, #fff, #000); padding: 1em';
    assert.equal(extractBalanced(style, 'linear-gradient('), 'to right, #fff, #000');
  });
});
