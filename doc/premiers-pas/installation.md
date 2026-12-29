# Installation

Bascule se compile depuis les sources. Il nécessite seulement Go 1.25 ou supérieur : l'interface d'administration est embarquée dans l'exécutable.

## Prérequis

- [Go](https://go.dev/dl/) 1.25+

## Compiler depuis les sources

```bash
git clone <url-du-depot> bascule
cd bascule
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
