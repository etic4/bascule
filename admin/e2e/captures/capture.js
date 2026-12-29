#!/usr/bin/env node
// capture.js — Photographie l'administration dans ses différents états.
//
//   node e2e/captures/capture.js <dossier> [--binary <fichier>] [--frontend <dossier>] [--margo]
//
// Chaque groupe a son propre serveur : une seule session est permise par site.
import { chromium } from '@playwright/test';
import { execFileSync, spawn } from 'child_process';
import fs from 'fs';
import os from 'os';
import path from 'path';
import { parseArgs } from 'util';
import { createDemoSite } from './demo-site.js';
import * as states from './states.js';

const ROOT = path.resolve(import.meta.dirname, '../../..');
const { values: options, positionals: [out] } = parseArgs({
  allowPositionals: true,
  options: {
    binary: { type: 'string', default: path.join(ROOT, 'bascule/bascule') },
    frontend: { type: 'string' },
    margo: { type: 'boolean', default: false },
    port: { type: 'string', default: '3500' },
  },
});
if (!out) throw new Error('usage : capture.js <dossier> [--binary <fichier>] [--frontend <dossier>] [--margo]');

const WIDE = { width: 1440, height: 900 };
const PHONE = { width: 390, height: 844 };
const editorStates = Object.entries(states.EDITOR);
const half = Math.ceil(editorStates.length / 2);
const GROUPS = {
  'large-pages': { size: WIDE, states: states.ADMIN_PAGES },
  'large-editeur': { size: WIDE, states: Object.fromEntries(editorStates.slice(0, half)) },
  'large-editeur-suite': { size: WIDE, states: Object.fromEntries(editorStates.slice(half)) },
  'mobile': { size: PHONE, states: states.MOBILE },
  'theme-shadcn': { size: WIDE, states: { ...states.MAIN, ...states.HISTORY }, theme: 'shadcn' },
  'theme-classique': { size: WIDE, states: { ...states.MAIN, ...states.HISTORY }, theme: 'classique' },
  'anglais': { size: WIDE, states: { ...states.MAIN, ...states.HISTORY }, locale: 'en' },
  'connexion': { size: WIDE, states: states.LOGGED_OUT, anonymous: true },
  'connexion-mobile': { size: PHONE, states: states.LOGGED_OUT, anonymous: true },
  'site-neuf': { size: WIDE, states: states.NO_ACCOUNT, anonymous: true, site: { account: false } },
  'sans-media': { size: WIDE, states: { 'medias': async (p) => { await p.locator('.sidebar-sub-item', { hasText: 'Médias' }).click(); await p.locator('.medias-empty').waitFor(); } }, site: { empty: true } },
};

/** Remplace dates et durées, qui changent à chaque lancement. */
function freezeTexts() {
  const rules = [
    [/\d{1,2}\/\d{1,2}\/(\d{4}|\d{2}),? (à )?\d{1,2}:\d{2}(:\d{2})?( [AP]M)?/g, '02/01/2026 10:00'],
    [/\d{1,2} \p{L}+\.? 20\d{2}(,| à| at)? \d{1,2}:\d{2}/gu, '2 janvier 2026 à 10:00'],
    [/à l'instant|il y a \d+ (s|min|h|j)\b/g, 'il y a 5 min'],
    [/just now|\d+ ?(s|sec|min|h|d) ago/g, '5 min ago'],
    [/· (< 1|\d+) min/g, '· 5 min'],
  ];
  const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  for (let node = walker.nextNode(); node; node = walker.nextNode()) {
    let text = node.data;
    for (const [pattern, fixed] of rules) text = text.replace(pattern, fixed);
    if (text !== node.data) node.data = text;
  }
}

async function runGroup(browser, name, group, port) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'bascule-captures-'));
  createDemoSite(dir, { binary: options.binary, dataDir: options.margo ? '.margo' : '.bascule', ...group.site });
  if (options.margo) { // son journal d'activité vient de git
    const git = (...args) => execFileSync('git', ['-C', dir, ...args], { stdio: 'ignore' });
    git('init', '-q');
    git('config', 'user.name', 'admin');
    git('config', 'user.email', 'admin@test.local');
    git('add', '.');
    git('commit', '-qm', 'Site de démonstration');
  }
  const args = ['serve', '--root', dir, '--port', String(port)];
  if (options.frontend) args.push('--frontend', options.frontend);
  const server = spawn(options.binary, args, {
    stdio: 'ignore',
    env: { ...process.env, BASCULE_LOGIN_RATE_LIMIT: '1000', MARGO_LOGIN_RATE_LIMIT: '1000' },
  });
  const url = `http://localhost:${port}/`;
  const failures = [];
  try {
    while (!(await fetch(url).then((r) => r.ok, () => false))) {
      if (server.exitCode !== null) throw new Error(`le serveur ${name} s'est arrêté`);
      await new Promise((r) => setTimeout(r, 50));
    }
    const context = await browser.newContext({ viewport: group.size, locale: 'fr-FR', reducedMotion: 'reduce' });
    context.setDefaultTimeout(5000);
    let page = await context.newPage();
    await page.goto(url);
    if (!group.anonymous) {
      await states.login(page);
      if (group.size !== PHONE) await states.seed(page).catch(() => failures.push(`${name} : préparation incomplète`));
      if (group.theme) {
        await states.MAIN.preferences(page);
        await page.locator('.theme-card').nth(group.theme === 'shadcn' ? 1 : 2).click();
        await page.locator(`html.theme-${group.theme} .theme-card.active`).waitFor();
      }
      if (group.locale) {
        await states.MAIN.preferences(page);
        await page.locator('.pref-select').selectOption(group.locale);
        await page.locator(`html[lang="${group.locale}"]`).waitFor();
      }
    }
    fs.mkdirSync(path.join(out, name), { recursive: true });
    for (const [state, reach] of Object.entries(group.states)) {
      await page.close(); // l'état de la barre latérale est propre à l'onglet
      page = await context.newPage();
      await page.goto(url);
      await page.locator(group.anonymous ? '.login-form' : '.user-menu-btn').waitFor();
      try {
        await reach(page);
      } catch (e) {
        failures.push(`${name}/${state} : ${e.message.split('\n').slice(0, 6).join(' ')}`);
        continue;
      }
      // Facultatif : une image ou un aperçu peut garder une connexion ouverte.
      await page.waitForLoadState('networkidle', { timeout: 1500 }).catch(() => {});
      await page.waitForTimeout(250); // fin des transitions
      await page.evaluate(freezeTexts);
      await page.screenshot({ path: path.join(out, name, `${state}.png`), animations: 'disabled', caret: 'hide' });
    }
  } finally {
    server.kill('SIGTERM');
    if (server.exitCode === null) await new Promise((resolve) => server.on('close', resolve));
    fs.rmSync(dir, { recursive: true });
  }
  return failures;
}

const browser = await chromium.launch();
const results = await Promise.all(Object.entries(GROUPS).map(([name, group], i) =>
  runGroup(browser, name, group, Number(options.port) + i).catch((e) => [`${name} : ${e.message}`])));
await browser.close();
const failures = results.flat();
for (const failure of failures) console.error('absent —', failure);
console.log(`captures dans ${out}, ${failures.length} absente(s)`);
