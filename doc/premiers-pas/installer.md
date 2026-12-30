# Installer

Il n'y a pas encore d'exécutable à télécharger : Bascule se compile depuis ses sources. Il faut [Go](https://go.dev/dl/) 1.25 ou plus récent, et rien d'autre (ni Node, ni base de données).

```bash
git clone <adresse-du-depot> bascule
cd bascule
make build
```

L'exécutable est `bascule/bascule`, dans le sous-dossier du même nom. Sans `make`, la commande équivalente est `cd bascule && CGO_ENABLED=0 go build -o bascule ./cmd/bascule`.

Il est autonome. Copiez-le dans un dossier de votre `PATH` pour l'appeler de partout :

```bash
mkdir -p ~/.local/bin
cp bascule/bascule ~/.local/bin/
```

Vérifiez :

```bash
bascule help
```

La réponse est la liste des commandes. Si le terminal répond « commande introuvable », `~/.local/bin` n'est pas dans votre `PATH` : ajoutez `export PATH="$HOME/.local/bin:$PATH"` à votre `~/.bashrc` ou `~/.zshrc`, puis ouvrez un nouveau terminal.

Suite : [Un premier site](premier-site.md).
