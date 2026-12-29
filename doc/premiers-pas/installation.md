# Installation

Bascule se compile depuis les sources. Il nécessite Go 1.25 ou supérieur et Node.js pour le build de l'interface d'administration.

## Prérequis

- [Go](https://go.dev/dl/) 1.25+
- [Node.js](https://nodejs.org/) 18+ (pour compiler le frontend)

## Compiler depuis les sources

Cloner le dépôt et compiler le frontend puis le backend :

```bash
git clone <url-du-depot> bascule
```

Compiler l'interface d'administration :

```bash
npm --prefix admin install
npm --prefix admin run build
```

Compiler le binaire Go (le frontend compilé est embarqué automatiquement) :

```bash
go -C bascule build -o bascule ./cmd/bascule
```

L'exécutable `bascule/bascule` est prêt à l'emploi.

## Vérifier l'installation

```bash
bascule/bascule help
```

Affiche :

```
Usage : bascule <commande> [options]

Commandes :
  build          Générer le site statique
  serve          Démarrer le serveur d'administration
  init           Créer un nouveau site depuis un template
  create-admin   Créer un compte administrateur
```

## Installer dans le PATH

Pour utiliser `bascule` depuis n'importe quel répertoire :

```bash
cp bascule/bascule /usr/local/bin/
```

Ou dans un répertoire utilisateur :

```bash
mkdir -p ~/.local/bin
cp bascule/bascule ~/.local/bin/
```

Vérifier que le répertoire est dans le `PATH`, puis tester :

```bash
bascule help
```
