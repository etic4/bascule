# Fichiers et dossiers

```
mon-site/
├── site.toml                 réglages
├── content/                  textes
│   ├── _index.md             accueil
│   └── journal/              une section
│       ├── _index.md         son titre et son texte
│       ├── _schema.toml      description de ses champs
│       ├── freins.md         une page
│       └── archives/         une sous-section
│           └── _index.md
├── templates/                structure HTML
│   ├── index.html            accueil, obligatoire
│   ├── section.html          sections sans template à leur nom
│   ├── page.html             pages sans template à leur nom
│   ├── journal.html          la section « journal »
│   ├── journal-page.html     ses pages
│   └── 404.html              adresse introuvable, facultatif
├── css/                      copié dans public/css/
├── static/                   copié dans public/static/
├── medias/                   copié dans public/medias/, avec les réductions
├── racine/                   copié dans public/ : robots.txt…
├── public/                   site construit, remplacé à chaque build
├── bascule.defaults.toml     champs déduits, écrit par serve
└── .bascule/                 comptes et historique
    ├── users.json
    └── snapshots.db
```

| Élément | À écrire | À versionner | Dans un snapshot |
|---------|:-:|:-:|:-:|
| `site.toml`, `content/`, `templates/`, `css/`, `static/`, `medias/`, `racine/` | oui | oui | oui |
| `public/` | non | non | non |
| `bascule.defaults.toml` | non | non | non |
| `.bascule/` | non | **jamais** | non |

Seuls `site.toml`, `content/` et `templates/` sont indispensables.

Un build utilise deux dossiers temporaires, `.public.tmp` et `.public.old`. S'il en reste un après une panne, le build suivant s'en occupe.
