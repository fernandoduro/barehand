.PHONY: build web test dev

build: web
	go build -o bin/barehand ./cmd/barehand

web:
	cd web && npm ci && npm run build

test:
	go test ./...

dev:
	go run ./cmd/barehand
