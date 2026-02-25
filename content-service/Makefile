.PHONY: help build run test clean docker-build docker-up docker-down schema-init

APP_NAME=content-service
BINARY=bin/$(APP_NAME)
DOCKER_IMAGE=creatorhub/$(APP_NAME)

help: ## Show this help message
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-15s %s\n", $$1, $$2}'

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

clean: ## Clean build artifacts
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -f coverage.out
	@echo "Clean complete"

docker-build: ## Build Docker image
	@echo "Building Docker image..."
	@docker build -t $(DOCKER_IMAGE):latest .
	@echo "Docker image built: $(DOCKER_IMAGE):latest"

docker-up: ## Start services with docker-compose
	@echo "Starting services..."
	@docker-compose up -d
	@echo "Services started"
	@echo "Waiting for Cassandra to be ready..."
	@sleep 60
	@make schema-init

docker-down: ## Stop services with docker-compose
	@echo "Stopping services..."
	@docker-compose down
	@echo "Services stopped"

docker-logs: ## View docker-compose logs
	@docker-compose logs -f

schema-init: ## Initialize Cassandra schema
	@echo "Initializing Cassandra schema..."
	@docker exec -it creatorhub-cassandra cqlsh -f /schema/cassandra_schema.cql
	@echo "Schema initialized"

.DEFAULT_GOAL := help
