.PHONY: frontend backend build serve clean

# Build le frontend (margadmin) et copie dans margo/frontend/dist/
frontend:
	cd margadmin && npm run build
	rm -rf margo/frontend/dist
	cp -r margadmin/dist margo/frontend/dist

# Build le binaire Go (inclut le frontend embarqué)
backend: frontend
	cd margo && CGO_ENABLED=0 go build -o margo ./cmd/margo

# Alias
build: backend

# Lance le serveur de dev (frontend déjà embarqué)
serve: build
	cd margo && ./margo serve --root $(ROOT) --port $(or $(PORT),8090)

# Dev frontend seul (hot reload, proxy vers backend Go)
dev-frontend:
	cd margadmin && npm run dev

# Tests
test-frontend:
	cd margadmin && npm test

test-backend:
	cd margo && go test ./... -race -v

test: test-frontend test-backend

clean:
	rm -f margo/margo
	rm -rf margo/frontend/dist margadmin/dist
