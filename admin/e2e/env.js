// env.js — Port et dossier de test, réglables pour lancer plusieurs suites à la fois
import fs from 'fs';
import path from 'path';

export const PORT = process.env.BASCULE_E2E_PORT || '3333';
export const TEST_DIR = path.resolve(process.env.BASCULE_E2E_DIR || '/tmp/bascule-e2e-test');
export const BASE_URL = `http://localhost:${PORT}`;

/** Supprime le dossier de test. Refuse tout dossier qui n'a pas été créé par ces tests. */
export function removeTestDir() {
  if (!fs.existsSync(TEST_DIR)) return;
  const config = path.join(TEST_DIR, 'site.toml');
  const isTest = fs.existsSync(config) && fs.readFileSync(config, 'utf8').includes('Site E2E Test');
  if (!isTest && fs.readdirSync(TEST_DIR).length > 0) {
    throw new Error(`${TEST_DIR} n'est pas un dossier de test : suppression refusée`);
  }
  fs.rmSync(TEST_DIR, { recursive: true });
}
