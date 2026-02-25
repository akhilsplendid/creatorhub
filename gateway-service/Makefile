.PHONY: help build run test clean docker-build docker-up docker-down install lint

# Variables
APP_NAME=gateway-service
BINARY=bin/$(APP_NAME)
DOCKER_IMAGE=creatorhub/$(APP_NAME)

help: ## Show this help message
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-15s %s\n", $$1, $$2}'

install: ## Install Go dependencies
	go mod download
	go mod tidy

build: ## Build the application
	@echo "Building $(APP_NAME)..."
	@mkdir -p bin
	@go build -o $(BINARY) ./cmd/server
	@echo "Build complete: $(BINARY)"

run: ## Run the application locally
	@echo "Running $(APP_NAME)..."
	@go run ./cmd/server

test: ## Run tests
	@echo "Running tests..."
	@go test -v -race -coverprofile=coverage.out ./...
	@go tool cover -func=coverage.out

test-coverage: ## Generate HTML coverage report
	@echo "Generating coverage report..."
	@go test -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

lint: ## Run linter
	@echo "Running linter..."
	@golangci-lint run ./...

clean: ## Clean build artifacts
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -f coverage.out coverage.html
	@echo "Clean complete"

docker-build: ## Build Docker image
	@echo "Building Docker image..."
	@docker build -t $(DOCKER_IMAGE):latest .
	@echo "Docker image built: $(DOCKER_IMAGE):latest"

docker-up: ## Start services with docker-compose
	@echo "Starting services..."
	@docker-compose up -d
	@echo "Services started"

docker-down: ## Stop services with docker-compose
	@echo "Stopping services..."
	@docker-compose down
	@echo "Services stopped"

docker-logs: ## View docker-compose logs
	@docker-compose logs -f

dev: ## Run in development mode with hot reload (requires air)
	@air

benchmark: ## Run benchmarks
	@echo "Running benchmarks..."
	@go test -bench=. -benchmem ./...

.DEFAULT_GOAL := help
