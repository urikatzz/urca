PREFIX ?= $(HOME)/.local/bin

.PHONY: build web test install

build: web
	go build -o bin/urca ./cmd/urca

web: web/node_modules
	cd web && npm run build

web/node_modules: web/package.json web/package-lock.json
	cd web && npm ci --no-audit --no-fund
	touch web/node_modules

test:
	go vet ./...
	go test -race ./...
	node --test web/test/*.test.ts

# Replacing the file, not overwriting it, keeps a running copy intact.
install: build
	mkdir -p $(PREFIX)
	cp bin/urca $(PREFIX)/urca.new
	mv $(PREFIX)/urca.new $(PREFIX)/urca
