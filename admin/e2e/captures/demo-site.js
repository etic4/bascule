// demo-site.js — Site de démonstration, toujours identique, pour les captures d'écran
import { execFileSync } from 'child_process';
import fs from 'fs';
import path from 'path';
import { makePng } from '../png.js';

const page = (fields, body = '') => `+++\n${fields}\n+++\n\n${body}\n`;

const FILES = {
  'site.toml': 'title = "Le jardin partagé"\nbase_url = "http://localhost"\n',
  'content/_index.md': page('title = "Accueil"\nweight = 0', 'Bienvenue au **jardin partagé**.'),
  'content/journal/_index.md': page('title = "Journal"\nweight = 10\nsort_by = "date"', 'Les nouvelles du jardin.'),
  'content/journal/semis.md': page('title = "Semis de printemps"\nweight = 10\ndate = "2026-03-21"\ndescription = "Quoi semer, et quand"\ntags = ["semis", "printemps"]', `## Préparer la terre

Aérez le sol **sans le retourner**, puis ajoutez du *compost*. Voir [le calendrier](https://example.org/ "Calendrier") et le ==paillage=={#bbf7d0}.

> La patience est la première qualité du jardinier.

::: callout bg="#dcfce7" text="#166534" border="#22c55e"
**À retenir** : pas de semis en pleine terre avant les dernières gelées.
:::

![Le potager](/medias/potager.png)

### Matériel

- une griffe ;
- un arrosoir ;
- de la ficelle.

1. Tracer les sillons
2. Semer
3. Arroser

\`\`\`
rang 1 : radis
rang 2 : carottes
\`\`\`

<p style="text-align: center">Bonne saison !</p>

---

Fin.`),
  'content/journal/recolte.md': page('title = "Première récolte"\nweight = 20\ndate = "2026-06-02"\ntags = ["été"]', 'Des radis, enfin.'),
  'content/journal/brouillon.md': page('title = "Idées pour l’automne"\nweight = 30\ndraft = true', 'À écrire.'),
  'content/pratique/_index.md': page('title = "Informations pratiques et réglement intérieur"\nweight = 20', 'Horaires et accès.'),
  'content/pratique/acces.md': page('title = "Accès"\nweight = 10\ncontent_source = "journal/recolte"'),
  'content/pratique/outils/_index.md': page('title = "Outils"\nweight = 20', 'La cabane à outils.'),
  'content/pratique/outils/pret.md': page('title = "Prêt d’outils"\nweight = 10', 'Demandez la clé.'),
  'templates/base.html': '<!DOCTYPE html><html><head><title>{{ site.title }}</title><style>body{font:18px sans-serif;margin:2rem}img{max-width:100%}</style></head><body>{% block content %}{% endblock %}</body></html>',
  'templates/index.html': '{% extends "base.html" %}{% block content %}<h1>{{ site.title }}</h1>{% endblock %}',
  'templates/section.html': '{% extends "base.html" %}{% block content %}<h1>{{ section.title }}</h1>{% endblock %}',
  'templates/page.html': '{% extends "base.html" %}{% block content %}<h1>{{ page.title }}</h1>{{ page.content | safe }}{% endblock %}',
  'medias/potager.png': makePng(640, 360, (x, y) => (y < 180 ? [150, 200, 235] : [90 + (x % 80), 150 - (y % 60), 70])),
  'medias/cabane.png': makePng(400, 400, (x, y) => [180, 120 + y / 5, 80 + x / 5]),
  'medias/plan-du-jardin-avec-un-nom-tres-long.png': makePng(800, 300, (x, y) => [230 - x / 8, 220, 180 + y / 6]),
  'medias/reglement.txt': 'Règlement\n',
};

/** Crée le site dans dir. Sans account, l'administration propose d'en créer un. */
export function createDemoSite(dir, { binary, dataDir, account = true, empty = false }) {
  for (const [name, content] of Object.entries(FILES)) {
    if (empty && name.startsWith('medias/')) continue;
    fs.mkdirSync(path.dirname(path.join(dir, name)), { recursive: true });
    fs.writeFileSync(path.join(dir, name), content);
  }
  if (!account) return;
  fs.mkdirSync(path.join(dir, dataDir), { recursive: true, mode: 0o700 });
  execFileSync(binary, ['create-admin', '--root', dir], { input: 'admin\nadmin123\n', stdio: ['pipe', 'ignore', 'inherit'] });
}
