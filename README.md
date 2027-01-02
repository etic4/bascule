# Bascule

Bascule est un générateur de site statique, dans la lignée de Hugo, Zola et Jekyll, auquel s'ajoute une interface d'administration facultative. Du Markdown et des templates entrent, un dossier de fichiers HTML sort. Un seul exécutable Go fait les deux.

Il vise les petits sites aux templates écrits sur mesure, dont le contenu est tenu par quelqu'un d'autre que la personne qui les a développés. Il n'a ni thèmes, ni taxonomies, ni gestion de plusieurs langues : la page [Limites](doc/reference/limites.md) dit ce qui manque.

## Essayer

[Téléchargez l'exécutable](https://github.com/etic4/bascule/releases/latest) de votre système, ou compilez-le avec `make build` (Go 1.25 ou plus récent) : voir [Installer](doc/premiers-pas/installer.md).

```bash
bascule init mon-site
bascule build --root mon-site    # construit mon-site/public/
bascule serve --root mon-site    # administration sur http://localhost:8090
```

## Documentation

- [Premiers pas](doc/premiers-pas/README.md), pour qui n'a jamais utilisé de générateur de site statique
- [Tutoriel](doc/tutoriel/README.md) : un site à partir d'un dossier vide
- [Sommaire complet](doc/README.md) : du démarrage d'un projet à sa maintenance, puis la référence

L'installation sur un serveur est décrite dans [doc/mise-en-ligne/serveur.md](doc/mise-en-ligne/serveur.md), le script qui la prépare dans [deploiement/README.md](deploiement/README.md), et le passage de Margo à Bascule dans [doc/maintenance/mettre-a-jour.md](doc/maintenance/mettre-a-jour.md).

## Développer

| Dossier | Contenu |
|---------|---------|
| `bascule/` | code Go |
| `bascule/ui/` | pages de l'administration, embarquées dans l'exécutable |
| `e2e/` | parcours dans le navigateur, avec Playwright |
| `tools/vendor/` | fabrication de la copie de ProseMirror gardée dans le dépôt |
| `doc/` | documentation |
| `deploiement/` | script d'installation sur un serveur |
| `site/` | habillage du site de la documentation, construit par `make site` |

```bash
make test        # Go, et scripts de l'administration (Node)
make test-e2e    # après npm ci dans e2e/
bascule/bascule serve --root mon-site --ui bascule/ui    # relit l'administration à chaque page
```

Le Markdown est converti par goldmark, les templates sont lus par pongo2, le serveur utilise Echo, l'éditeur ProseMirror, et l'historique est une base SQLite.

## Licence

Copyright © 2026 etica et les personnes qui contribuent à Bascule.

| Partie | Licence |
|--------|---------|
| Code | [AGPL-3.0-or-later](LICENSE) : la version 3 de la GNU Affero General Public License, ou toute version ultérieure |
| Modèles de site de `bascule init` | [CC0 1.0](bascule/pkg/starter/LICENSE) : aucune condition |
| Documentation (`doc/`) | [CC BY-SA 4.0](doc/LICENSE) |

**Les sites construits avec Bascule appartiennent à leurs auteurs.** Ni leur contenu, ni leurs templates, ni les pages produites ne sont soumis à l'AGPL.

Qui met en ligne une version modifiée de Bascule doit en proposer le code source aux personnes qui utilisent son administration : l'adresse affichée par le menu « Code source » est la constante `sourceURL`, dans `bascule/ui/ui.go`. Une version non modifiée n'impose rien de tel.

Bascule est fourni sans aucune garantie. L'exécutable contient d'autres logiciels libres, dont `bascule licenses` affiche les licences.
