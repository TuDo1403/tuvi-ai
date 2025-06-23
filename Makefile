# Makefile for TuVi Chart Analysis Project

.PHONY: help test test-chart test-verbose test-short build clean fmt vet lint deps run dev docker-build docker-run

# Default target
help: ## Show this help message
	@echo "Available targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

# Test targets
test: ## Run all tests
	go test ./...

test-chart: ## Run tests for chart package specifically
	go test -v ./internal/tool/chart/...

test-verbose: ## Run all tests with verbose output
	go test -v ./...

test-short: ## Run tests in short mode (skip long-running tests)
	go test -short ./...

test-coverage: ## Run tests with coverage report
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

test-bench: ## Run benchmark tests
	go test -bench=. ./internal/tool/chart/...

# Build targets
build: ## Build the application
	go build -o bin/tuvi ./cmd/...

build-linux: ## Build for Linux
	GOOS=linux GOARCH=amd64 go build -o bin/tuvi-linux ./cmd/...

build-windows: ## Build for Windows
	GOOS=windows GOARCH=amd64 go build -o bin/tuvi.exe ./cmd/...

build-all: build build-linux build-windows ## Build for all platforms

# Development targets
run: ## Run the application
	go run ./cmd/...

dev: ## Run in development mode with hot reload (if available)
	go run ./cmd/...

fmt: ## Format Go code
	go fmt ./...

vet: ## Run go vet
	go vet ./...

lint: ## Run golangci-lint (requires golangci-lint to be installed)
	golangci-lint run

# Dependency management
deps: ## Download dependencies
	go mod download

deps-update: ## Update dependencies
	go get -u ./...
	go mod tidy

deps-verify: ## Verify dependencies
	go mod verify

# Clean targets
clean: ## Clean build artifacts
	rm -rf bin/
	rm -f coverage.out coverage.html

clean-cache: ## Clean Go build cache
	go clean -cache

# Docker targets
docker-build: ## Build Docker image
	docker build -t tuvi:latest .

docker-run: ## Run Docker container
	docker run -p 8080:8080 tuvi:latest

# Quality assurance
qa: fmt vet test ## Run quality assurance checks (format, vet, test)

ci: deps qa test-coverage ## Run CI pipeline (deps, qa, coverage)

# Chart-specific targets
chart-test: ## Run chart package tests with detailed output
	@echo "Running chart package tests..."
	cd internal/tool/chart/test && go test -v .

chart-bench: ## Run chart package benchmarks
	@echo "Running chart package benchmarks..."
	cd internal/tool/chart && go test -bench=. -benchmem .

chart-profile: ## Profile chart package performance
	@echo "Profiling chart package..."
	cd internal/tool/chart && go test -cpuprofile=cpu.prof -memprofile=mem.prof -bench=.

# Documentation
docs: ## Generate documentation
	go doc -all ./internal/tool/chart > docs/chart-api.txt
	@echo "Documentation generated in docs/"

# Git hooks
install-hooks: ## Install git pre-commit hooks
	@echo "Installing git hooks..."
	@echo '#!/bin/sh\nmake qa' > .git/hooks/pre-commit
	@chmod +x .git/hooks/pre-commit
	@echo "Pre-commit hook installed"

# Project info
info: ## Show project information
	@echo "Project: TuVi Chart Analysis"
	@echo "Go version: $(shell go version)"
	@echo "Git branch: $(shell git branch --show-current 2>/dev/null || echo 'unknown')"
	@echo "Git commit: $(shell git rev-parse --short HEAD 2>/dev/null || echo 'unknown')"
	@echo "Build time: $(shell date)"

# Default target when no target is specified
.DEFAULT_GOAL := help 