.PHONY: help deps dev-backend dev-frontend fmt lint test build clean docker-up docker-down

help:
	@echo "Targets: deps dev-backend dev-frontend fmt lint test build clean docker-up docker-down"

deps:
	go mod download
	cd web && npm ci

dev-backend:
	MYTUBE_CONFIG=./data/videos.yaml MYTUBE_CACHE=./cache go run ./cmd/mytube

dev-frontend:
	cd web && npm run dev

fmt:
	gofmt -w cmd internal
	cd web && npm run format

lint:
	go vet ./...
	cd web && npm run check

test:
	go test ./... -count=1
	cd web && npm test

build:
	go build -trimpath -o mytube ./cmd/mytube
	cd web && npm run build

clean:
	rm -rf mytube cache web/build web/.svelte-kit

docker-up:
	docker compose up --build -d

docker-down:
	docker compose down
