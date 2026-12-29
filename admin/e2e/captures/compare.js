#!/usr/bin/env node
// compare.js — Page « avant / après » à partir de deux dossiers de captures.
//
//   node e2e/captures/compare.js <avant> <après> <page.html>
//
// L'écart en pixels ne sert qu'à trier : c'est l'œil qui juge.
import { chromium } from '@playwright/test';
import fs from 'fs';
import path from 'path';

const [before, after, output] = process.argv.slice(2);
if (!output) throw new Error('usage : compare.js <avant> <après> <page.html>');

const list = (dir) => fs.readdirSync(dir, { recursive: true }).filter((f) => f.endsWith('.png'));
const names = [...new Set([...list(before), ...list(after)])].sort();
const dataUrl = (file) => (fs.existsSync(file) ? `data:image/png;base64,${fs.readFileSync(file, 'base64')}` : null);

/** Part de pixels nettement différents, entre 0 et 1. */
async function difference(a, b) {
  const load = async (src) => {
    const img = new Image();
    img.src = src;
    await img.decode();
    const canvas = new OffscreenCanvas(img.width, img.height);
    const ctx = canvas.getContext('2d');
    ctx.drawImage(img, 0, 0);
    return ctx.getImageData(0, 0, img.width, img.height);
  };
  const [x, y] = await Promise.all([load(a), load(b)]);
  if (x.width !== y.width || x.height !== y.height) return 1;
  let count = 0;
  for (let i = 0; i < x.data.length; i += 4) {
    if (Math.abs(x.data[i] - y.data[i]) + Math.abs(x.data[i + 1] - y.data[i + 1]) + Math.abs(x.data[i + 2] - y.data[i + 2]) > 48) count++;
  }
  return count / (x.data.length / 4);
}

const browser = await chromium.launch();
const page = await browser.newPage();
const rows = [];
for (const name of names) {
  const a = dataUrl(path.join(before, name));
  const b = dataUrl(path.join(after, name));
  const diff = a && b ? await page.evaluate(`(${difference})(${JSON.stringify(a)}, ${JSON.stringify(b)})`) : null;
  rows.push({ name: name.replace(/\.png$/, ''), a, b, diff });
}
await browser.close();
rows.sort((r, s) => (s.diff ?? 2) - (r.diff ?? 2));

const percent = (diff) => (diff === null ? 'une seule capture' : `${(diff * 100).toFixed(2)} %`);
const figure = (src) => (src ? `<img src="${src}" loading="lazy">` : '<p>absente</p>');
fs.writeFileSync(output, `<!DOCTYPE html>
<html lang="fr"><head><meta charset="utf-8"><title>Avant / après</title>
<style>
  body { font: 15px system-ui, sans-serif; margin: 24px; background: #eee; color: #222; }
  section { background: #fff; padding: 16px; margin-bottom: 24px; border-radius: 6px; }
  h2 { font-size: 16px; margin: 0 0 12px; } h2 small { color: #666; font-weight: normal; }
  .pair { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; align-items: start; }
  img { max-width: 100%; max-height: 90vh; border: 1px solid #ccc; }
</style></head><body>
<h1>Avant (à gauche) / après (à droite)</h1>
<p>${rows.length} écrans, les plus différents d'abord.</p>
${rows.map((r) => `<section><h2>${r.name} <small>${percent(r.diff)}</small></h2><div class="pair">${figure(r.a)}${figure(r.b)}</div></section>`).join('\n')}
</body></html>
`);
for (const r of rows) console.log(percent(r.diff).padStart(18), r.name);
