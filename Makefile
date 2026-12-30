.PHONY: build site serve test test-backend test-ui test-e2e clean

# L'interface d'administration est embarquée dans le binaire
build:
	cd bascule && CGO_ENABLED=0 go build -o bascule ./cmd/bascule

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
