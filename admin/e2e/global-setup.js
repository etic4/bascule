// global-setup.js — Prépare l'environnement E2E (contenu test + binaire)
import { execSync } from 'child_process';
import fs from 'fs';
import path from 'path';

const PROJECT_ROOT = path.resolve(import.meta.dirname, '../..');
const TEST_DIR = '/tmp/bascule-e2e-test';

export default async function globalSetup() {
  console.log('[globalSetup] Démarrage...');
  // Compiler le binaire Bascule si nécessaire
  const binaryPath = path.join(PROJECT_ROOT, 'bascule', 'bascule');
  if (!fs.existsSync(binaryPath)) {
    execSync('go build -o bascule ./cmd/bascule', {
      cwd: path.join(PROJECT_ROOT, 'bascule'),
      stdio: 'inherit',
    });
  }

  // Compiler le frontend si nécessaire
  const distDir = path.join(PROJECT_ROOT, 'admin', 'dist');
  if (!fs.existsSync(path.join(distDir, 'index.html'))) {
    execSync('npm run build', {
      cwd: path.join(PROJECT_ROOT, 'admin'),
      stdio: 'inherit',
    });
  }

  // Créer le répertoire de test avec du contenu
  resetTestContent();
  console.log('[globalSetup] Terminé. Test dir:', TEST_DIR);
}

export function resetTestContent() {
  // Supprimer et recréer
  if (fs.existsSync(TEST_DIR)) {
    fs.rmSync(TEST_DIR, { recursive: true });
  }
  fs.mkdirSync(TEST_DIR, { recursive: true });

  // site.toml minimal
  fs.writeFileSync(path.join(TEST_DIR, 'site.toml'), `\
title = "Site E2E Test"
base_url = "http://localhost:3333"
`);

  // content/
  const contentDir = path.join(TEST_DIR, 'content');
  fs.mkdirSync(contentDir, { recursive: true });

  // Section racine
  fs.writeFileSync(path.join(contentDir, '_index.md'), `\
+++
title = "Accueil"
weight = 0
+++

Bienvenue sur le site de test.
`);

  // Section "articles"
  const articlesDir = path.join(contentDir, 'articles');
  fs.mkdirSync(articlesDir);
  fs.writeFileSync(path.join(articlesDir, '_index.md'), `\
+++
title = "Articles"
weight = 1
sort_by = "date"
+++
`);
  fs.writeFileSync(path.join(articlesDir, 'premier-article.md'), `\
+++
title = "Premier article"
weight = 1
+++

Contenu du premier article.
`);
  fs.writeFileSync(path.join(articlesDir, 'deuxieme-article.md'), `\
+++
title = "Deuxième article"
weight = 2
+++

Contenu du deuxième article.
`);

  // Section "a-propos" (sans pages)
  const aboutDir = path.join(contentDir, 'a-propos');
  fs.mkdirSync(aboutDir);
  fs.writeFileSync(path.join(aboutDir, '_index.md'), `\
+++
title = "À propos"
weight = 99
+++

Page à propos.
`);

  // Templates minimaux (pour que bascule build fonctionne)
  const templatesDir = path.join(TEST_DIR, 'templates');
  fs.mkdirSync(templatesDir);
  fs.writeFileSync(path.join(templatesDir, 'base.html'), `\
<!DOCTYPE html>
<html><head><title>{{ site.title }}</title></head>
<body>{% block content %}{% endblock %}</body></html>
`);
  fs.writeFileSync(path.join(templatesDir, 'index.html'), `\
{% extends "base.html" %}
{% block content %}<h1>{{ site.title }}</h1>{% endblock %}
`);
  fs.writeFileSync(path.join(templatesDir, 'section.html'), `\
{% extends "base.html" %}
{% block content %}<h1>{{ section.title }}</h1>{% endblock %}
`);
  fs.writeFileSync(path.join(templatesDir, 'page.html'), `\
{% extends "base.html" %}
{% block content %}<h1>{{ page.title }}</h1>{{ page.content }}{% endblock %}
`);

  // Créer un admin pour l'authentification E2E
  const binaryPath = path.join(PROJECT_ROOT, 'bascule', 'bascule');
  if (fs.existsSync(binaryPath)) {
    // Créer .bascule/ avant create-admin (le binaire lit users.json sans créer le dir).
    fs.mkdirSync(path.join(TEST_DIR, '.bascule'), { recursive: true, mode: 0o700 });
    execSync(`printf 'admin\\nadmin123\\n' | ${binaryPath} create-admin --root ${TEST_DIR}`, {
      shell: true,
      stdio: 'pipe',
    });
  }

  // Versionner le site en git pour que les tests voient GitOps activé
  // (= sidebar affiche "Sauvegardé le …" + chaque mutation déclenche un commit).
  try {
    execSync('git init -q', { cwd: TEST_DIR });
    execSync('git config user.email "e2e@test.local"', { cwd: TEST_DIR });
    execSync('git config user.name "E2E Test"', { cwd: TEST_DIR });
    execSync('git add .', { cwd: TEST_DIR });
    execSync('git commit -qm "initial E2E state"', { cwd: TEST_DIR });
  } catch (e) {
    console.warn('[globalSetup] git init skipped:', e.message);
  }
}
