# Makefile for gemini-markdownify

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=$(GOCMD) fmt

# Binary names
BINARY_NAME=gemini-markdownify
CLI_BINARY=cmd/$(BINARY_NAME)/$(BINARY_NAME)

# Build targets
.PHONY: all build clean test cover lint fmt help install example

all: fmt lint test build ## Build everything

build: ## Build the CLI binary
	$(GOBUILD) -o $(CLI_BINARY) -v ./cmd/$(BINARY_NAME)

clean: ## Clean build artifacts
	$(GOCLEAN)
	rm -f $(CLI_BINARY)

test: ## Run tests
	$(GOTEST) -v ./...

cover: ## Run tests with coverage
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

lint: ## Run linter (requires golangci-lint)
	@which golangci-lint > /dev/null || (echo "Please install golangci-lint: https://golangci-lint.run/usage/install/" && exit 1)
	golangci-lint run

fmt: ## Format code
	$(GOFMT) ./...

deps: ## Download dependencies
	$(GOMOD) download
	$(GOMOD) tidy

install: build ## Install CLI binary to GOPATH/bin
	cp $(CLI_BINARY) $(GOPATH)/bin/$(BINARY_NAME)

example: ## Run simple example
	$(GOCMD) run ./examples/simple/main.go

# CLI usage examples
demo: build ## Run demo with example URLs
	@echo "Demo: Converting golang.org to standard markdown"
	./$(CLI_BINARY) --style standard https://golang.org/
	@echo "\n\nDemo: Converting golang.org to GitHub style markdown with metadata"
	./$(CLI_BINARY) --style github --metadata https://golang.org/

# Development targets
dev-setup: ## Setup development environment
	$(GOGET) -u github.com/golangci/golangci-lint/cmd/golangci-lint

help: ## Show this help message
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'