import { describe, it, expect } from 'vitest';
import { slugify } from './slugify.js';

// Test vectors shared with bascule/pkg/ssg/extensions/slugify_test.go
// to guarantee Go/JS parity.
describe('slugify', () => {
  const vectors = [
    ['Déploiement', 'deploiement'],
    ['À propos de nous', 'a-propos-de-nous'],
    ['  Espaces  multiples  ', 'espaces-multiples'],
    ["L'été en Méditerranée", 'lete-en-mediterranee'],          // apostrophe ASCII U+0027
    ["L\u2019été en Méditerranée", 'lete-en-mediterranee'],     // apostrophe typographique U+2019
    ['FAQ & Questions', 'faq-questions'],
    ['123 Numéros', '123-numeros'],
    ['---Tirets---', 'tirets'],
    ['', ''],
    ['Œuvres récentes', 'uvres-recentes'],
    ['Heading with CAPS', 'heading-with-caps'],
    ['café crème', 'cafe-creme'],
    ['Événements à venir', 'evenements-a-venir'],
    ['Mot\u00A0collé', 'mot-colle'],                                // non-breaking space U+00A0
    ['Retour\r\nchariot', 'retour-chariot'],                        // CRLF
  ];

  vectors.forEach(([input, expected]) => {
    it(`"${input}" → "${expected}"`, () => {
      expect(slugify(input)).toBe(expected);
    });
  });
});
