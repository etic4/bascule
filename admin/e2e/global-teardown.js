// global-teardown.js — Nettoyage après les tests E2E
import { removeTestDir } from './env.js';

export default function globalTeardown() {
  removeTestDir();
}
