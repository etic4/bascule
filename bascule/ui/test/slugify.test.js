import assert from 'node:assert/strict';
import { test } from 'node:test';
import { slugify } from '../static/slugify.js';

// Test vectors shared with bascule/pkg/ssg/extensions/slugify_test.go
// to guarantee Go/JS parity.
test('slugify', () => {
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
    ['Œuvres récentes', 'oeuvres-recentes'],
    ['Le cœur, Straße, Ærø', 'le-coeur-strasse-aero'],
    ['Heading with CAPS', 'heading-with-caps'],
    ['café crème', 'cafe-creme'],
    ['Événements à venir', 'evenements-a-venir'],
    ['Mot\u00A0collé', 'mot-colle'],                                // non-breaking space U+00A0
    ['Retour\r\nchariot', 'retour-chariot'],                        // CRLF
  ];

  for (const [input, expected] of vectors) assert.equal(slugify(input), expected);
});
