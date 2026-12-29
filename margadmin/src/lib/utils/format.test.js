import { describe, it, expect } from 'vitest';
import { formatDateTime } from './format.js';

describe('formatDateTime', () => {
  it('formats an ISO date as JJ/MM/YY à HH:MM (fr-FR)', () => {
    // Construire localement une date précise pour éviter les décalages timezone.
    const d = new Date(2026, 3, 17, 9, 5); // 17 avril 2026, 09:05 local
    const iso = d.toISOString();
    expect(formatDateTime(iso)).toBe('17/04/26 à 09:05');
  });

  it('pads single-digit month/day/hour/minute', () => {
    const d = new Date(2026, 0, 1, 0, 0); // 1er janvier minuit
    const iso = d.toISOString();
    expect(formatDateTime(iso)).toBe('01/01/26 à 00:00');
  });

  it('handles end-of-year dates', () => {
    const d = new Date(2026, 11, 31, 23, 59);
    const iso = d.toISOString();
    expect(formatDateTime(iso)).toBe('31/12/26 à 23:59');
  });

  it('returns "--" for empty input', () => {
    expect(formatDateTime('')).toBe('--');
    expect(formatDateTime(null)).toBe('--');
    expect(formatDateTime(undefined)).toBe('--');
  });

  it('returns "--" for invalid ISO string', () => {
    expect(formatDateTime('not a date')).toBe('--');
    expect(formatDateTime('2026-99-99')).toBe('--');
  });
});
