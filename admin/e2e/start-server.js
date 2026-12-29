#!/usr/bin/env node
// start-server.js — Prépare le contenu test puis lance le serveur Bascule
import { resetTestContent } from './global-setup.js';
import { execSync, spawn } from 'child_process';
import path from 'path';

const PROJECT_ROOT = path.resolve(import.meta.dirname, '../..');
const BINARY = path.join(PROJECT_ROOT, 'bascule', 'bascule');
const FRONTEND = path.join(PROJECT_ROOT, 'admin', 'dist');
const TEST_DIR = '/tmp/bascule-e2e-test';

// Toujours rebuilder le binaire : la compilation incrémentale Go est quasi-instantanée
// quand rien n'a changé, et on évite tout décalage entre sources et binaire qui
// passerait silencieusement à côté de changements backend (ex : verrou de session).
import fs from 'fs';
console.log('[start-server] Compilation du binaire Go...');
execSync('go build -o bascule ./cmd/bascule', {
  cwd: path.join(PROJECT_ROOT, 'bascule'),
  stdio: 'inherit',
});

// Compiler le frontend si nécessaire
if (!fs.existsSync(path.join(FRONTEND, 'index.html'))) {
  console.log('[start-server] Build du frontend...');
  execSync('npm run build', {
    cwd: path.join(PROJECT_ROOT, 'admin'),
    stdio: 'inherit',
  });
}

// Créer le contenu test
resetTestContent();
console.log('[start-server] Contenu test créé dans', TEST_DIR);

// Lancer le serveur Bascule
const server = spawn(BINARY, [
  'serve',
  '--root', TEST_DIR,
  '--frontend', FRONTEND,
  '--port', '3333',
], {
  stdio: 'inherit',
  env: { ...process.env, BASCULE_LOGIN_RATE_LIMIT: '1000' },
});

server.on('close', (code) => {
  process.exit(code || 0);
});

// Propager les signaux d'arrêt
process.on('SIGTERM', () => server.kill('SIGTERM'));
process.on('SIGINT', () => server.kill('SIGINT'));
