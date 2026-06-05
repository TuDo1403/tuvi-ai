DATABASE_URL ?= postgres://tuvi:tuvi@localhost:5434/tuvi?sslmode=disable
PORT ?= 8081
TUVI_MIGRATIONS_DIR ?= db/migrations
TUVI_AUTO_MIGRATE ?= true

.PHONY: test lint tidy run run-persistent db-up db-down db-logs

test:
	go test ./...
lint:
	go vet ./...
tidy:
	go mod tidy
run:
	PORT=$(PORT) go run ./cmd/server
run-persistent:
	PORT=$(PORT) DATABASE_URL="$(DATABASE_URL)" TUVI_MIGRATIONS_DIR="$(TUVI_MIGRATIONS_DIR)" TUVI_AUTO_MIGRATE="$(TUVI_AUTO_MIGRATE)" go run ./cmd/server
db-up:
	cd .. && docker compose up -d postgres
db-down:
	cd .. && docker compose down
db-logs:
	cd .. && docker compose logs -f postgres
