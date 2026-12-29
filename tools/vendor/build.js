// build.js — Rassemble ProseMirror et markdown-it dans un seul fichier lisible,
// et leurs licences dans un autre.
import { build } from 'esbuild';
import fs from 'fs';
import path from 'path';

const out = path.resolve(import.meta.dirname, '../../bascule/ui/static/vendor');

const { metafile } = await build({
  entryPoints: [path.join(import.meta.dirname, 'prosemirror.js')],
  outfile: path.join(out, 'prosemirror.js'),
  bundle: true,
  format: 'esm',
  target: 'es2022',
  charset: 'utf8',
  metafile: true,
  banner: { js: '// Fichier produit par tools/vendor, ne pas modifier. Versions et licences : prosemirror.LICENSES.txt' },
});

// Paquets dont du code est dans le fichier produit
const used = Object.entries(Object.values(metafile.outputs)[0].inputs)
  .filter(([, { bytesInOutput }]) => bytesInOutput > 0)
  .map(([file]) => file.match(/.*node_modules\/((@[^/]+\/)?[^/]+)/))
  .filter(Boolean);
const packages = [...new Map(used.map(([dir, name]) => [name, dir]))].sort();

const licenses = packages.map(([name, dir]) => {
  const { version } = JSON.parse(fs.readFileSync(path.join(dir, 'package.json')));
  const file = fs.readdirSync(dir).find((f) => /^licen[cs]e/i.test(f));
  return `${name} ${version}\n\n${fs.readFileSync(path.join(dir, file), 'utf8').trim()}\n`;
});
fs.writeFileSync(path.join(out, 'prosemirror.LICENSES.txt'), licenses.join(`\n${'-'.repeat(80)}\n\n`));
console.log(packages.map(([name]) => name).join(', '));
