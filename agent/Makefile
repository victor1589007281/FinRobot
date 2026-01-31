# ============================================
# FinRobot Agent - Makefile
# ============================================

# Binary name
BINARY_NAME=finrobot
BINARY_DIR=bin

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOCLEAN=$(GOCMD) clean
GOMOD=$(GOCMD) mod
GOVET=$(GOCMD) vet
GOFMT=gofmt

# Build info
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME=$(shell date -u '+%Y-%m-%dT%H:%M:%SZ')
GIT_COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")

# LDFLAGS
LDFLAGS=-ldflags "-w -s -X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME) -X main.gitCommit=$(GIT_COMMIT)"

# Docker
DOCKER_IMAGE=finrobot/agent
DOCKER_TAG ?= $(VERSION)

# Lint
GOLANGCI_LINT_VERSION=v1.62.2
GOLANGCI_LINT=$(shell which golangci-lint 2>/dev/null || echo "$(GOPATH)/bin/golangci-lint")

# Colors for output
GREEN=\033[0;32m
YELLOW=\033[0;33m
RED=\033[0;31m
NC=\033[0m # No Color

.PHONY: all build clean test lint fmt vet deps docker help

# Default target
all: lint test build

## Build targets
.PHONY: build build-linux build-darwin build-windows

build: ## Build the binary
	@echo "$(GREEN)Building $(BINARY_NAME)...$(NC)"
	@mkdir -p $(BINARY_DIR)
	$(GOBUILD) $(LDFLAGS) -o $(BINARY_DIR)/$(BINARY_NAME) ./cmd/main.go
	@echo "$(GREEN)Build complete: $(BINARY_DIR)/$(BINARY_NAME)$(NC)"

build-linux: ## Build for Linux (amd64)
	@echo "$(GREEN)Building for Linux...$(NC)"
	@mkdir -p $(BINARY_DIR)
	GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BINARY_DIR)/$(BINARY_NAME)-linux-amd64 ./cmd/main.go

build-darwin: ## Build for macOS (amd64 and arm64)
	@echo "$(GREEN)Building for macOS...$(NC)"
	@mkdir -p $(BINARY_DIR)
	GOOS=darwin GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BINARY_DIR)/$(BINARY_NAME)-darwin-amd64 ./cmd/main.go
	GOOS=darwin GOARCH=arm64 $(GOBUILD) $(LDFLAGS) -o $(BINARY_DIR)/$(BINARY_NAME)-darwin-arm64 ./cmd/main.go

build-windows: ## Build for Windows (amd64)
	@echo "$(GREEN)Building for Windows...$(NC)"
	@mkdir -p $(BINARY_DIR)
	GOOS=windows GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BINARY_DIR)/$(BINARY_NAME)-windows-amd64.exe ./cmd/main.go

build-all: build-linux build-darwin build-windows ## Build for all platforms

## Test targets
.PHONY: test test-unit test-integration test-coverage test-verbose

test: test-unit ## Run all tests (alias for test-unit)

test-unit: ## Run unit tests
	@echo "$(GREEN)Running unit tests...$(NC)"
	$(GOTEST) -v -race -short ./internal/...

test-integration: ## Run integration tests (requires API keys)
	@echo "$(YELLOW)Running integration tests...$(NC)"
	@echo "$(YELLOW)Note: Requires OPENAI_API_KEY, FINNHUB_API_KEY, FMP_API_KEY$(NC)"
	$(GOTEST) -v -race -tags=integration ./tests/integration/...

test-coverage: ## Run tests with coverage
	@echo "$(GREEN)Running tests with coverage...$(NC)"
	@mkdir -p coverage
	$(GOTEST) -v -race -coverprofile=coverage/coverage.out -covermode=atomic ./internal/...
	$(GOCMD) tool cover -html=coverage/coverage.out -o coverage/coverage.html
	$(GOCMD) tool cover -func=coverage/coverage.out
	@echo "$(GREEN)Coverage report: coverage/coverage.html$(NC)"

test-verbose: ## Run tests with verbose output
	@echo "$(GREEN)Running verbose tests...$(NC)"
	$(GOTEST) -v -race ./internal/... 2>&1 | tee test-output.log

## Lint targets
.PHONY: lint lint-install lint-fix

lint: lint-install ## Run linters
	@echo "$(GREEN)Running linters...$(NC)"
	$(GOLANGCI_LINT) run --config .golangci.yml ./...

lint-install: ## Install golangci-lint
	@if ! command -v golangci-lint &> /dev/null; then \
		echo "$(YELLOW)Installing golangci-lint $(GOLANGCI_LINT_VERSION)...$(NC)"; \
		go install github.com/golangci/golangci-lint/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION); \
	fi

lint-fix: lint-install ## Run linters and fix issues
	@echo "$(GREEN)Running linters with auto-fix...$(NC)"
	$(GOLANGCI_LINT) run --config .golangci.yml --fix ./...

## Format targets
.PHONY: fmt fmt-check

fmt: ## Format code
	@echo "$(GREEN)Formatting code...$(NC)"
	$(GOFMT) -w -s .
	$(GOCMD) mod tidy

fmt-check: ## Check code formatting
	@echo "$(GREEN)Checking code format...$(NC)"
	@test -z "$$($(GOFMT) -l .)" || (echo "$(RED)Code is not formatted. Run 'make fmt'$(NC)" && exit 1)

## Vet target
.PHONY: vet

vet: ## Run go vet
	@echo "$(GREEN)Running go vet...$(NC)"
	$(GOVET) ./...

## Dependency targets
.PHONY: deps deps-update deps-clean

deps: ## Download dependencies
	@echo "$(GREEN)Downloading dependencies...$(NC)"
	$(GOMOD) download
	$(GOMOD) tidy

deps-update: ## Update dependencies
	@echo "$(GREEN)Updating dependencies...$(NC)"
	$(GOMOD) tidy
	$(GOCMD) get -u ./...
	$(GOMOD) tidy

deps-clean: ## Clean module cache
	@echo "$(GREEN)Cleaning module cache...$(NC)"
	$(GOMOD) cache clean

## Docker targets
.PHONY: docker docker-build docker-push docker-run

docker: docker-build ## Build Docker image (alias)

docker-build: ## Build Docker image
	@echo "$(GREEN)Building Docker image $(DOCKER_IMAGE):$(DOCKER_TAG)...$(NC)"
	docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .
	docker tag $(DOCKER_IMAGE):$(DOCKER_TAG) $(DOCKER_IMAGE):latest
	@echo "$(GREEN)Docker image built: $(DOCKER_IMAGE):$(DOCKER_TAG)$(NC)"

docker-push: ## Push Docker image to registry
	@echo "$(GREEN)Pushing Docker image...$(NC)"
	docker push $(DOCKER_IMAGE):$(DOCKER_TAG)
	docker push $(DOCKER_IMAGE):latest

docker-run: ## Run Docker container locally
	@echo "$(GREEN)Running Docker container...$(NC)"
	docker run --rm -it \
		-e OPENAI_API_KEY=$(OPENAI_API_KEY) \
		-e FINNHUB_API_KEY=$(FINNHUB_API_KEY) \
		-e FMP_API_KEY=$(FMP_API_KEY) \
		-v $(PWD)/output:/app/output \
		$(DOCKER_IMAGE):$(DOCKER_TAG) --help

## Kubernetes targets
.PHONY: k8s-deploy k8s-delete k8s-logs

k8s-deploy: ## Deploy to Kubernetes
	@echo "$(GREEN)Deploying to Kubernetes...$(NC)"
	kubectl apply -k deploy/kubernetes/

k8s-delete: ## Delete from Kubernetes
	@echo "$(RED)Deleting from Kubernetes...$(NC)"
	kubectl delete -k deploy/kubernetes/

k8s-logs: ## View Kubernetes logs
	kubectl logs -f -n finrobot -l app.kubernetes.io/name=finrobot

## Clean targets
.PHONY: clean clean-all

clean: ## Clean build artifacts
	@echo "$(GREEN)Cleaning build artifacts...$(NC)"
	$(GOCLEAN)
	rm -rf $(BINARY_DIR)
	rm -rf coverage
	rm -f test-output.log

clean-all: clean deps-clean ## Clean everything including module cache

## Development helpers
.PHONY: run dev

run: build ## Build and run
	@echo "$(GREEN)Running $(BINARY_NAME)...$(NC)"
	./$(BINARY_DIR)/$(BINARY_NAME) --help

dev: ## Run with live reload (requires air)
	@if command -v air &> /dev/null; then \
		air; \
	else \
		echo "$(YELLOW)Air not installed. Install with: go install github.com/cosmtrek/air@latest$(NC)"; \
		$(MAKE) run; \
	fi

## CI targets
.PHONY: ci ci-lint ci-test ci-build

ci: ci-lint ci-test ci-build ## Run full CI pipeline

ci-lint: lint-install ## CI lint step
	@echo "$(GREEN)[CI] Running lint...$(NC)"
	$(GOLANGCI_LINT) run --config .golangci.yml --out-format=github-actions ./...

ci-test: ## CI test step
	@echo "$(GREEN)[CI] Running tests...$(NC)"
	$(GOTEST) -v -race -coverprofile=coverage.out -covermode=atomic ./internal/...

ci-build: ## CI build step
	@echo "$(GREEN)[CI] Building...$(NC)"
	CGO_ENABLED=0 $(GOBUILD) $(LDFLAGS) -o $(BINARY_DIR)/$(BINARY_NAME) ./cmd/main.go

## Help
.PHONY: help

help: ## Display this help
	@echo "$(GREEN)FinRobot Agent - Available Commands$(NC)"
	@echo ""
	@awk 'BEGIN {FS = ":.*##"; printf "Usage:\n  make $(YELLOW)<target>$(NC)\n\nTargets:\n"} /^[a-zA-Z_-]+:.*?##/ { printf "  $(YELLOW)%-20s$(NC) %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

# Default goal
.DEFAULT_GOAL := help
