.PHONY: help deps generate dev fmt lint test build clean docker-up docker-down

help:
	@echo "Targets: deps generate dev fmt lint test build clean docker-up docker-down"

deps:
	go mod download
	cd web && npm ci

generate:
	go run ./cmd/mytube-generate -out web/src/lib/generated/collection.json

dev: generate
	cd web && npm run dev

fmt:
	gofmt -w cmd internal
	cd web && npm run format

lint: generate
	go vet ./...
	cd web && npm run lint
	cd web && npm run check

test:
	go test ./... -count=1
	cd web && npm test

build: generate
	cd web && npm run build

clean:
	rm -rf cache web/build web/.vite web/src/lib/generated

docker-up:
	docker compose up --build -d

docker-down:
	docker compose down
