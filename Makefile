# Makefile for TuVi Chart Analysis Project

# Variables with defaults
COMPONENT ?= all
PLATFORM ?= local
GOOS ?= $(shell go env GOOS)
GOARCH ?= $(shell go env GOARCH)
VERBOSE ?= false
COMPOSE ?= docker compose
COMPOSE_FILE ?= docker-compose.yml
API_SERVICE ?= api
DB_SERVICE ?= postgres
DB_USER ?= tuvi
DB_NAME ?= tuvi

# Platform mappings
ifeq ($(PLATFORM),linux)
	GOOS := linux
	GOARCH := amd64
endif
ifeq ($(PLATFORM),windows)
	GOOS := windows
	GOARCH := amd64
endif
ifeq ($(PLATFORM),darwin)
	GOOS := darwin
	GOARCH := amd64
endif

# Binary suffix for Windows
BINARY_SUFFIX :=
ifeq ($(GOOS),windows)
	BINARY_SUFFIX := .exe
endif

# Platform suffix for cross-compilation
PLATFORM_SUFFIX :=
ifneq ($(PLATFORM),local)
	PLATFORM_SUFFIX := -$(PLATFORM)
endif

# Verbose flag for tests
TEST_FLAGS :=
ifeq ($(VERBOSE),true)
	TEST_FLAGS := -v
endif

.PHONY: help test build run clean docker docker-build docker-run docker-down backend-build backend-up backend-down backend-logs backend-restart db-up db-shell db-reset deps qa

# Default target
help: ## Show available commands and usage
	@echo "TuVi Chart Analysis - Available Commands:"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'
	@echo ""
	@echo "Usage Examples:"
	@echo "  make build                           # Build both server and CLI for current platform"
	@echo "  make build COMPONENT=server          # Build only server"
	@echo "  make build COMPONENT=cli             # Build only CLI"
	@echo "  make build PLATFORM=linux           # Build for Linux"
	@echo "  make build PLATFORM=windows         # Build for Windows"
	@echo "  make build COMPONENT=server PLATFORM=linux  # Build server for Linux"
	@echo "  make test VERBOSE=true               # Run tests with verbose output"
	@echo "  make run COMPONENT=cli               # Run CLI instead of server"
	@echo "  make backend-up                      # Start API + persistent Postgres"
	@echo "  make db-shell                        # Open psql in the compose database"
	@echo ""
	@echo "Variables:"
	@echo "  COMPONENT: all, server, cli (default: all)"
	@echo "  PLATFORM:  local, linux, windows, darwin (default: local)"
	@echo "  VERBOSE:   true, false (default: false)"

# Test
test: ## Run tests (use VERBOSE=true for verbose output)
	@echo "Running tests..."
	go test $(TEST_FLAGS) ./...

test-coverage: ## Generate test coverage report
	@echo "Generating coverage report..."
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

# Build with flexible component and platform selection
build: ## Build applications (COMPONENT=server|cli|all, PLATFORM=local|linux|windows|darwin)
	@echo "Building $(COMPONENT) for $(PLATFORM)..."
	@mkdir -p bin/
ifeq ($(COMPONENT),server)
	@$(MAKE) _build-server
else ifeq ($(COMPONENT),cli)
	@$(MAKE) _build-cli
else
	@$(MAKE) _build-server
	@$(MAKE) _build-cli
endif

_build-server:
	GOOS=$(GOOS) GOARCH=$(GOARCH) go build -o bin/tuvi-server$(PLATFORM_SUFFIX)$(BINARY_SUFFIX) ./cmd/server
	@echo "Built: bin/tuvi-server$(PLATFORM_SUFFIX)$(BINARY_SUFFIX)"

_build-cli:
	GOOS=$(GOOS) GOARCH=$(GOARCH) go build -o bin/tuvi-cli$(PLATFORM_SUFFIX)$(BINARY_SUFFIX) ./cmd/cli
	@echo "Built: bin/tuvi-cli$(PLATFORM_SUFFIX)$(BINARY_SUFFIX)"

build-all-platforms: ## Build for all platforms (COMPONENT=server|cli|all)
	@echo "Building $(COMPONENT) for all platforms..."
	@$(MAKE) build PLATFORM=local
	@$(MAKE) build PLATFORM=linux
	@$(MAKE) build PLATFORM=windows
	@$(MAKE) build PLATFORM=darwin

# Run with component selection
run: ## Run application (COMPONENT=server|cli, default: server)
ifeq ($(COMPONENT),cli)
	@echo "Running CLI..."
	go run ./cmd/cli
else
	@echo "Running server..."
	go run ./cmd/server
endif

# Docker backend
docker: backend-up ## Build and run backend API + persistent Postgres

docker-build: backend-build ## Build backend Docker image

docker-run: backend-up ## Run backend Docker services

docker-down: backend-down ## Stop backend Docker services

backend-build: ## Build backend API Docker image
	$(COMPOSE) -f $(COMPOSE_FILE) build $(API_SERVICE)

backend-up: ## Start backend API with persistent Postgres
	$(COMPOSE) -f $(COMPOSE_FILE) up --build -d $(DB_SERVICE) $(API_SERVICE)

backend-down: ## Stop backend API and Postgres without deleting data
	$(COMPOSE) -f $(COMPOSE_FILE) down

backend-logs: ## Follow backend API logs
	$(COMPOSE) -f $(COMPOSE_FILE) logs -f $(API_SERVICE)

backend-restart: ## Restart backend API after code/config changes
	$(COMPOSE) -f $(COMPOSE_FILE) up --build -d $(API_SERVICE)

db-up: ## Start only the persistent Postgres service
	$(COMPOSE) -f $(COMPOSE_FILE) up -d $(DB_SERVICE)

db-shell: ## Open psql in the compose Postgres database
	$(COMPOSE) -f $(COMPOSE_FILE) exec $(DB_SERVICE) psql -U $(DB_USER) -d $(DB_NAME)

db-reset: ## Stop services and delete persisted Postgres volume
	$(COMPOSE) -f $(COMPOSE_FILE) down -v

# Dependencies
deps: ## Install and update dependencies
	@echo "Managing dependencies..."
	go mod download
	go mod tidy

# Quality Assurance
qa: ## Run quality checks (format, vet, test)
	@echo "Running quality assurance checks..."
	go fmt ./...
	go vet ./...
	go test ./...

# Clean with options
clean: ## Clean build artifacts (use COMPONENT=server|cli to clean specific binaries)
	@echo "Cleaning build artifacts..."
ifeq ($(COMPONENT),server)
	rm -f bin/tuvi-server* 
else ifeq ($(COMPONENT),cli)
	rm -f bin/tuvi-cli*
else
	rm -rf bin/
endif
	rm -f coverage.out coverage.html
	go clean -cache

# Setup
setup: ## Setup development environment
	@echo "Setting up development environment..."
	@if [ ! -f .env ]; then \
		cp .env.example .env; \
		echo "Created .env from .env.example - please edit with your API keys"; \
	fi
	go mod download

# Project info
info: ## Show project and build information
	@echo "TuVi Chart Analysis Project"
	@echo "Go version: $(shell go version)"
	@echo "Git branch: $(shell git branch --show-current 2>/dev/null || echo 'unknown')"
	@echo "Git commit: $(shell git rev-parse --short HEAD 2>/dev/null || echo 'unknown')"
	@echo "Current GOOS: $(shell go env GOOS)"
	@echo "Current GOARCH: $(shell go env GOARCH)"
	@echo ""
	@echo "Available binaries:"
	@ls -la bin/ 2>/dev/null || echo "No binaries built yet (run 'make build')"

# List available binaries
list: ## List built binaries
	@echo "Built binaries:"
	@ls -la bin/ 2>/dev/null || echo "No binaries found (run 'make build')"

.DEFAULT_GOAL := help
