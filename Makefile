.PHONY: proto lint test run migrate-up migrate-down docker-up docker-down build clean

# Proto generation
proto:
	buf generate

# Linting
lint:
	buf lint

# Tests
test:
	go test ./... -v -race -count=1

# Build
build:
	go build -o bin/server ./cmd/server

# Run locally
run:
	go run ./cmd/server

# Migrations (requires GOOSE_DBSTRING env var or pass via CLI)
GOOSE_DRIVER ?= postgres
GOOSE_DBSTRING ?= postgres://tms:tms@localhost:5432/tms?sslmode=disable
GOOSE_MIGRATION_DIR ?= migrations

migrate-up:
	goose -dir $(GOOSE_MIGRATION_DIR) $(GOOSE_DRIVER) "$(GOOSE_DBSTRING)" up

migrate-down:
	goose -dir $(GOOSE_MIGRATION_DIR) $(GOOSE_DRIVER) "$(GOOSE_DBSTRING)" down

migrate-status:
	goose -dir $(GOOSE_MIGRATION_DIR) $(GOOSE_DRIVER) "$(GOOSE_DBSTRING)" status

# Docker
docker-up:
	docker-compose up --build -d

docker-down:
	docker-compose down -v

# Clean
clean:
	rm -rf bin/ gen/
