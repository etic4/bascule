# Installation

Margo se compile depuis les sources. Il nécessite Go 1.24 ou supérieur et Node.js pour le build de l'interface d'administration.

## Prérequis

- [Go](https://go.dev/dl/) 1.24+
- [Node.js](https://nodejs.org/) 18+ (pour compiler le frontend)

## Compiler depuis les sources

Cloner le dépôt et compiler le frontend puis le backend :

```bash
git clone https://github.com/margocms/margo.git
```

Compiler l'interface d'administration :

```bash
npm --prefix margadmin install
npm --prefix margadmin run build
```

Compiler le binaire Go (le frontend compilé est embarqué automatiquement) :

```bash
go -C margo build -o margo ./cmd/margo
```

L'exécutable `margo/margo` est prêt à l'emploi.

## Vérifier l'installation

```bash
margo/margo help
```

Affiche :

```
Usage : margo <commande> [options]

Commandes :
  build          Générer le site statique
  serve          Démarrer le serveur d'administration
  init           Créer un nouveau site depuis un template
  create-admin   Créer un compte administrateur
```

## Installer dans le PATH

Pour utiliser `margo` depuis n'importe quel répertoire :

```bash
cp margo/margo /usr/local/bin/
```

Ou dans un répertoire utilisateur :

```bash
mkdir -p ~/.local/bin
cp margo/margo ~/.local/bin/
```

Vérifier que le répertoire est dans le `PATH`, puis tester :

```bash
margo help
```
