// global-teardown.js — Nettoyage après les tests E2E
import fs from 'fs';

const TEST_DIR = '/tmp/bascule-e2e-test';

export default function globalTeardown() {
  if (fs.existsSync(TEST_DIR)) {
    fs.rmSync(TEST_DIR, { recursive: true });
  }
}
