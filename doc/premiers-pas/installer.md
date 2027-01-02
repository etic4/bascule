# Installer

Bascule est un seul fichier exécutable, qui n'a besoin de rien d'autre.

## Télécharger

La [dernière version](https://github.com/etic4/bascule/releases/latest) existe pour plusieurs systèmes :

| Système | Fichier |
|---------|---------|
| Linux, processeur Intel ou AMD | `bascule-linux-amd64` |
| Linux, processeur ARM 64 bits | `bascule-linux-arm64` |
| macOS, puce Apple | `bascule-darwin-arm64` |
| macOS, processeur Intel | `bascule-darwin-amd64` |
| Windows | `bascule-windows-amd64.exe` |

Seules les versions Linux pour Intel et AMD ont été essayées. Sous Linux ou macOS, rangez le fichier dans un dossier de votre `PATH`, sous le nom `bascule` :

```bash
mkdir -p ~/.local/bin
curl -fL -o ~/.local/bin/bascule https://github.com/etic4/bascule/releases/latest/download/bascule-linux-amd64
chmod +x ~/.local/bin/bascule
```

Pour contrôler le téléchargement, `SHA256SUMS`, sur la même page, donne l'empreinte de chaque fichier.

## Vérifier

```bash
bascule help
```

La réponse est la liste des commandes. Si le terminal répond « commande introuvable », `~/.local/bin` n'est pas dans votre `PATH` : ajoutez `export PATH="$HOME/.local/bin:$PATH"` à votre `~/.bashrc` ou `~/.zshrc`, puis ouvrez un nouveau terminal.

## Compiler soi-même

Il faut [Go](https://go.dev/dl/) 1.25 ou plus récent, et rien d'autre (ni Node, ni base de données).

```bash
git clone https://github.com/etic4/bascule.git
cd bascule
make build
cp bascule/bascule ~/.local/bin/
```

L'exécutable est `bascule/bascule`, dans le sous-dossier du même nom. Sans `make`, la commande équivalente est `cd bascule && CGO_ENABLED=0 go build -o bascule ./cmd/bascule`.

Suite : [Un premier site](premier-site.md).
