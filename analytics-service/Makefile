.PHONY: help build test clean docker-build docker-up docker-down schema-init kafka-topic logs

APP_NAME=analytics-service
DOCKER_IMAGE=creatorhub/$(APP_NAME)
KAFKA_TOPIC=analytics.events

help: ## Show this help message
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-20s %s\n", $$1, $$2}'

build: ## Build the application with Maven
	@echo "Building $(APP_NAME)..."
	@mvn clean package -DskipTests
	@echo "Build complete: target/$(APP_NAME)-1.0.0.jar"

test: ## Run tests
	@echo "Running tests..."
	@mvn test
	@echo "Tests complete"

clean: ## Clean build artifacts
	@echo "Cleaning..."
	@mvn clean
	@rm -rf target/
	@echo "Clean complete"

docker-build: ## Build Docker image
	@echo "Building Docker image..."
	@docker build -t $(DOCKER_IMAGE):latest .
	@echo "Docker image built: $(DOCKER_IMAGE):latest"

docker-up: ## Start all services with docker-compose
	@echo "Starting services..."
	@docker-compose up -d
	@echo "Services started"
	@echo "Waiting for Cassandra to be ready (60s)..."
	@sleep 60
	@make schema-init
	@echo "Waiting for Kafka to be ready (30s)..."
	@sleep 30
	@make kafka-topic
	@echo ""
	@echo "==================================================="
	@echo "Analytics Service is running!"
	@echo "WebSocket: ws://localhost:8082/analytics"
	@echo "Kafka UI: http://localhost:8080"
	@echo "==================================================="

docker-down: ## Stop all services
	@echo "Stopping services..."
	@docker-compose down
	@echo "Services stopped"

docker-down-v: ## Stop services and remove volumes
	@echo "Stopping services and removing volumes..."
	@docker-compose down -v
	@echo "Services stopped, volumes removed"

schema-init: ## Initialize Cassandra schema
	@echo "Initializing Cassandra schema..."
	@docker exec creatorhub-cassandra cqlsh -f /schema/cassandra_schema.cql
	@echo "Schema initialized"

kafka-topic: ## Create Kafka topic
	@echo "Creating Kafka topic: $(KAFKA_TOPIC)..."
	@docker exec creatorhub-kafka kafka-topics \
		--create \
		--if-not-exists \
		--topic $(KAFKA_TOPIC) \
		--bootstrap-server localhost:9092 \
		--partitions 4 \
		--replication-factor 1
	@echo "Kafka topic created"

kafka-produce: ## Produce test events to Kafka (interactive)
	@docker exec -it creatorhub-kafka kafka-console-producer \
		--topic $(KAFKA_TOPIC) \
		--bootstrap-server localhost:9092

kafka-consume: ## Consume events from Kafka (for testing)
	@docker exec -it creatorhub-kafka kafka-console-consumer \
		--topic $(KAFKA_TOPIC) \
		--bootstrap-server localhost:9092 \
		--from-beginning

logs: ## View docker-compose logs
	@docker-compose logs -f analytics-service

logs-all: ## View all service logs
	@docker-compose logs -f

stats: ## Show container stats
	@docker stats creatorhub-analytics creatorhub-kafka creatorhub-cassandra creatorhub-redis

run-local: ## Run service locally (requires external dependencies)
	@echo "Running $(APP_NAME) locally..."
	@mvn exec:java -Dexec.mainClass="com.creatorhub.analytics.AnalyticsServiceMain"

.DEFAULT_GOAL := help
