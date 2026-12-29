// setup.spec.js — Site sans compte. Lance son propre serveur, le site commun ayant déjà un compte.
import { spawn } from 'child_process';
import fs from 'fs';
import os from 'os';
import path from 'path';
import { test, expect } from '@playwright/test';
import { PORT } from './env.js';

const BINARY = path.resolve(import.meta.dirname, '../../bascule/bascule');
const FRONTEND = path.resolve(import.meta.dirname, '../dist');
const SETUP_PORT = Number(PORT) + 1;
const URL = `http://localhost:${SETUP_PORT}/`;

let server, dir;

test.beforeEach(async () => {
  dir = fs.mkdtempSync(path.join(os.tmpdir(), 'bascule-setup-'));
  fs.mkdirSync(path.join(dir, 'content'));
  fs.writeFileSync(path.join(dir, 'site.toml'), 'title = "Site neuf"\nbase_url = "http://localhost"\n');
  fs.writeFileSync(path.join(dir, 'content/_index.md'), '+++\ntitle = "Accueil"\n+++\n');
  server = spawn(BINARY, ['serve', '--root', dir, '--frontend', FRONTEND, '--port', String(SETUP_PORT)], { stdio: 'ignore' });
  await expect.poll(() => fetch(URL).then((r) => r.ok, () => false)).toBe(true);
});

test.afterEach(async () => {
  const closed = new Promise((resolve) => server.on('close', resolve));
  server.kill('SIGTERM');
  await closed;
  fs.rmSync(dir, { recursive: true });
});

test('créer le premier compte ouvre l\'administration', async ({ page }) => {
  await page.goto(URL);
  await page.getByRole('button', { name: 'Créer un utilisateur', exact: true }).click();
  await page.fill('#setup-username', 'alice');
  await page.fill('#setup-password', 'secret-1');
  await page.fill('#setup-confirm', 'autre');
  await page.getByRole('button', { name: 'Créer le compte' }).click();
  await expect(page.locator('.login-error')).toHaveText('Les mots de passe ne correspondent pas');

  await page.fill('#setup-confirm', 'secret-1');
  await page.getByRole('button', { name: 'Créer le compte' }).click();
  await expect(page.locator('.user-menu-btn')).toContainText('alice');
  await expect(page.locator('.sidebar-sub-item', { hasText: 'Utilisateurs' })).toBeVisible();
  const [user] = JSON.parse(fs.readFileSync(path.join(dir, '.bascule/users.json'), 'utf8'));
  expect(user).toMatchObject({ username: 'alice', role: 'admin' });
});
