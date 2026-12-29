import { describe, it, expect } from 'vitest';
import { formatRelative } from './relativeTime.js';

const now = Date.parse('2026-12-29T12:00:00Z');
const ago = (seconds) => new Date(now - seconds * 1000).toISOString();

describe('formatRelative', () => {
  it.each([
    [0, "à l'instant"],
    [-60, "à l'instant"], // horloges décalées
    [42, 'il y a 42 s'],
    [5 * 60, 'il y a 5 min'],
    [3 * 3600, 'il y a 3 h'],
    [50 * 3600, 'il y a 2 j'],
  ])('%i s → %s', (seconds, want) => {
    expect(formatRelative(ago(seconds), now)).toBe(want);
  });

  it('retourne une chaîne vide sans date valide', () => {
    expect(formatRelative(null, now)).toBe('');
    expect(formatRelative('pas une date', now)).toBe('');
  });
});
