# Makefile for TuVi Chart Analysis Project

# Variables with defaults
COMPONENT ?= all
PLATFORM ?= local
GOOS ?= $(shell go env GOOS)
GOARCH ?= $(shell go env GOARCH)
VERBOSE ?= false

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

.PHONY: help test build run clean docker deps qa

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

# Docker with component selection
docker: ## Build and run with docker-compose
	@echo "Starting services with Docker..."
	cd deployments && docker-compose up --build

docker-build: ## Build Docker images (COMPONENT=server|cli|all)
	@echo "Building Docker images for $(COMPONENT)..."
ifeq ($(COMPONENT),server)
	docker build -f deployments/Dockerfile.server -t tuvi-server:latest .
else ifeq ($(COMPONENT),cli)
	docker build -f deployments/Dockerfile.cli -t tuvi-cli:latest .
else
	docker build -f deployments/Dockerfile.server -t tuvi-server:latest .
	docker build -f deployments/Dockerfile.cli -t tuvi-cli:latest .
endif

docker-run: ## Run Docker container (COMPONENT=server|cli)
ifeq ($(COMPONENT),cli)
	@echo "Running CLI container (interactive)..."
	docker run -it --env-file .env tuvi-cli:latest
else
	@echo "Running server container..."
	docker run -p 8081:8081 --env-file .env tuvi-server:latest
endif

docker-down: ## Stop docker services
	cd deployments && docker-compose down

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