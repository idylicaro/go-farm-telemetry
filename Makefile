# Makefile for Farm Telemetry System

.PHONY: help build start stop restart logs clean test deps dev-setup go-deps go-tidy go-run-simulator go-run-api go-run-processor

# Default target
help: ## Show this help message
	@echo "Farm Telemetry System - Available Commands:"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

# Docker commands
build: ## Build all Docker images
	@echo "🔨 Building all services..."
	@docker-compose build

start: ## Start all services
	@echo "🚀 Starting Farm Telemetry System..."
	@docker-compose up -d
	@echo "✅ All services started!"
	@echo "📊 RabbitMQ Management: http://localhost:15672"
	@echo "🌐 API Health Check: http://localhost:8080/health"

stop: ## Stop all services
	@echo "🛑 Stopping all services..."
	@docker-compose down

restart: stop start ## Restart all services

logs: ## Show logs from all services
	@docker-compose logs -f

logs-api: ## Show logs from ingestion API only
	@docker-compose logs -f ingestion-api

logs-processor: ## Show logs from data processor only
	@docker-compose logs -f data-processor

logs-simulator: ## Show logs from telemetry simulator only
	@docker-compose logs -f telemetry-simulator

clean: ## Stop services and remove volumes
	@echo "🧹 Cleaning up..."
	@docker-compose down -v
	@docker system prune -f

test-api: ## Test the ingestion API with sample data
	@echo "🧪 Testing ingestion API..."
	@curl -X POST http://localhost:8080/telemetry \
		-H "Content-Type: application/json" \
		-d '{"device_id":"TEST_DEVICE","moisture":65.5,"temperature":23.2,"humidity":78.3,"ph_level":6.8,"latitude":-23.5505199,"longitude":-46.6333094,"battery_level":85.2}' \
		&& echo ""

health: ## Check health of all services
	@echo "🏥 Checking service health..."
	@echo "API Health:"
	@curl -s http://localhost:8080/health | jq '.' || echo "❌ API not responding"
	@echo ""
	@echo "Database Status:"
	@docker-compose exec postgres pg_isready -U telemetry_user -d farm_telemetry || echo "❌ Database not ready"
	@echo ""
	@echo "RabbitMQ Status:"
	@docker-compose exec rabbitmq rabbitmq-diagnostics ping || echo "❌ RabbitMQ not ready"

deps: ## Install Go dependencies for all services
	@echo "📦 Installing dependencies..."
	@cd services/telemetry-simulator && go mod tidy
	@cd services/ingestion-api && go mod tidy
	@cd services/data-processor && go mod tidy
	@cd services/db-analytics && go mod tidy

db-connect: ## Connect to PostgreSQL database
	@docker-compose exec postgres psql -U telemetry_user -d farm_telemetry

db-query: ## Run a sample query to show recent telemetry data
	@docker-compose exec postgres psql -U telemetry_user -d farm_telemetry -c "SELECT device_id, timestamp, moisture, temperature, battery_level FROM telemetry_data ORDER BY timestamp DESC LIMIT 10;"

rabbitmq-stats: ## Show RabbitMQ queue statistics
	@docker-compose exec rabbitmq rabbitmqctl list_queues

analytics: ## Generate comprehensive database analytics and statistics report
	@echo "📊 Generating Database Analytics Report..."
	@echo "📈 This will analyze telemetry data and show comprehensive statistics"
	@echo ""
	@cd services/db-analytics && \
		POSTGRES_URL="postgres://telemetry_user:telemetry_secret_2024@localhost:5432/farm_telemetry?sslmode=disable" \
		go run main.go

# Go Development Commands
go-deps: ## Download Go dependencies for all services
	@echo "📦 Downloading Go dependencies for all services..."
	@cd services/telemetry-simulator && go mod download
	@cd services/ingestion-api && go mod download
	@cd services/data-processor && go mod download
	@cd services/db-analytics && go mod download
	@echo "✅ All dependencies downloaded!"

go-tidy: ## Clean up Go modules for all services
	@echo "🧹 Tidying Go modules for all services..."
	@cd services/telemetry-simulator && go mod tidy
	@cd services/ingestion-api && go mod tidy
	@cd services/data-processor && go mod tidy
	@cd services/db-analytics && go mod tidy
	@echo "✅ All modules tidied!"

go-run-simulator: ## Run telemetry simulator locally
	@echo "🌾 Starting telemetry simulator..."
	@cd services/telemetry-simulator && go run main.go

go-run-api: ## Run ingestion API locally
	@echo "🚀 Starting ingestion API..."
	@cd services/ingestion-api && go run main.go

go-run-processor: ## Run data processor locally
	@echo "⚙️ Starting data processor..."
	@cd services/data-processor && go run main.go

go-run-analytics: ## Run database analytics locally (requires database)
	@echo "📊 Starting database analytics locally..."
	@echo "📈 Make sure PostgreSQL is running first: make start-infra"
	@cd services/db-analytics && \
		POSTGRES_URL="postgres://telemetry_user:telemetry_secret_2024@localhost:5432/farm_telemetry?sslmode=disable" \
		go run main.go

# Development setup
dev-setup: ## Set up complete development environment
	@echo "🌾 Setting up Farm Telemetry development environment..."
	@echo "============================================================="
	@echo ""
	@echo "📝 Configuring environment file..."
	@if [ ! -f ".env" ]; then \
		cp .env.example .env && echo "✅ .env file created"; \
	else \
		echo "⚠️  .env file already exists"; \
	fi
	@echo ""
	@echo "🔍 Checking Go installation..."
	@if command -v go >/dev/null 2>&1; then \
		echo "✅ Go found: $$(go version | cut -d ' ' -f 3)"; \
	else \
		echo "❌ Go not found. Please install Go 1.21+ and try again"; \
		exit 1; \
	fi
	@echo ""
	@echo "📦 Configuring Go modules..."
	@make go-tidy
	@echo ""
	@echo "🐳 Checking Docker..."
	@if command -v docker >/dev/null 2>&1; then \
		echo "✅ Docker found"; \
	else \
		echo "❌ Docker not found. Please install Docker and Docker Compose"; \
		exit 1; \
	fi
	@if command -v docker-compose >/dev/null 2>&1; then \
		echo "✅ Docker Compose found"; \
	elif docker compose version >/dev/null 2>&1; then \
		echo "✅ Docker Compose (plugin) found"; \
	else \
		echo "❌ Docker Compose not found"; \
		exit 1; \
	fi
	
	@echo ""
	@echo "🎉 Development environment setup complete!"
	@echo ""
	@echo "� Next steps:"
	@echo "   1. Start infrastructure:"
	@echo "      make start-infra"
	@echo ""
	@echo "   2. Run services individually:"
	@echo "      make go-run-api        # Terminal 1"
	@echo "      make go-run-processor  # Terminal 2"
	@echo "      make go-run-simulator  # Terminal 3"
	@echo ""
	@echo "   3. Or run everything with Docker:"
	@echo "      make start"
	@echo ""
	@echo "   4. Generate analytics reports:"
	@echo "      make analytics        # Database statistics"
	@echo ""
	@echo "📚 See docs/DEVELOPMENT.md for detailed instructions!"

start-infra: ## Start only infrastructure services (DB + RabbitMQ)
	@echo "🏗️ Starting infrastructure services..."
	@docker-compose up -d postgres rabbitmq
	@echo "✅ Infrastructure ready!"
	@echo "📊 RabbitMQ Management: http://localhost:15672"
	@echo "🗄️  PostgreSQL: localhost:5432"

check-env: ## Check if all required tools are installed
	@echo "🔍 Checking development environment..."
	@echo ""
	@echo "Go:"
	@if command -v go >/dev/null 2>&1; then \
		echo "  ✅ $$(go version)"; \
	else \
		echo "  ❌ Go not found"; \
	fi
	@echo ""
	@echo "Docker:"
	@if command -v docker >/dev/null 2>&1; then \
		echo "  ✅ $$(docker --version)"; \
	else \
		echo "  ❌ Docker not found"; \
	fi
	@echo ""
	@echo "Docker Compose:"
	@if command -v docker-compose >/dev/null 2>&1; then \
		echo "  ✅ $$(docker-compose --version)"; \
	elif docker compose version >/dev/null 2>&1; then \
		echo "  ✅ Docker Compose (plugin) $$(docker compose version)"; \
	else \
		echo "  ❌ Docker Compose not found"; \
	fi

# Development targets (legacy aliases)
dev-api: go-run-api ## Run API in development mode (alias)
dev-processor: go-run-processor ## Run processor in development mode (alias)
dev-simulator: go-run-simulator ## Run simulator in development mode (alias)
dev-analytics: go-run-analytics ## Run analytics in development mode (alias)
