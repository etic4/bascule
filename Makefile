.PHONY: frontend backend build serve clean

# Build le frontend (admin) et copie dans bascule/frontend/dist/
frontend:
	cd admin && npm run build
	rm -rf bascule/frontend/dist
	cp -r admin/dist bascule/frontend/dist

# Build le binaire Go (inclut le frontend embarqué)
backend: frontend
	cd bascule && CGO_ENABLED=0 go build -o bascule ./cmd/bascule

# Alias
build: backend

# Lance le serveur de dev (frontend déjà embarqué)
serve: build
	cd bascule && ./bascule serve --root $(ROOT) --port $(or $(PORT),8090)

# Dev frontend seul (hot reload, proxy vers backend Go)
dev-frontend:
	cd admin && npm run dev

# Tests
test-frontend:
	cd admin && npm test

test-backend:
	cd bascule && go test ./... -race -v

test: test-frontend test-backend

clean:
	rm -f bascule/bascule
	rm -rf bascule/frontend/dist admin/dist
