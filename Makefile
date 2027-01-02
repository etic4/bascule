.PHONY: build executables site serve test test-backend test-ui test-e2e clean

# L'interface d'administration est embarquée dans le binaire
build:
	cd bascule && CGO_ENABLED=0 go build -o bascule ./cmd/bascule

# Fichiers à joindre à une version sur GitHub, dans build/telechargements/
SYSTEMES = linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64
executables:
	rm -rf build/telechargements && mkdir -p build/telechargements
	cd bascule && for s in $(SYSTEMES); do \
		os=$${s%/*}; arch=$${s#*/}; ext=; [ $$os != windows ] || ext=.exe; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -trimpath -ldflags="-s -w" \
			-o ../build/telechargements/bascule-$$os-$$arch$$ext ./cmd/bascule || exit 1; \
	done
	cp deploiement/installer.sh build/telechargements/
	cd build/telechargements && sha256sum * > SHA256SUMS

serve: build
	cd bascule && ./bascule serve --root $(ROOT) --port $(or $(PORT),8090)

test: test-backend test-ui

test-backend:
	cd bascule && go test ./... -race

# Site de la documentation, dans build/site/public/
site:
	cd bascule && go run ./cmd/docsite

# Scripts de l'interface (Node, sans paquet npm)
test-ui:
	node --test "bascule/ui/test/*.test.js"

# Parcours dans le navigateur (npm ci au préalable)
test-e2e:
	cd e2e && npm test

clean:
	rm -f bascule/bascule
