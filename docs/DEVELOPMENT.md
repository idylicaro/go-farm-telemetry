# Development Guide - Multi-Service Go

This guide explains how to efficiently develop in a multi-service environment with Go using independent module structure. You can use any editor or IDE (VS Code, Neovim, JetBrains, etc). VS Code workspace is optional and not required for development.

## 🏗️ Module Structure

Each service has its own independent Go module:

```
go-farm-telemetry/
├── services/
│   ├── telemetry-simulator/
│   │   ├── go.mod → github.com/idylicaro/go-farm-telemetry/services/telemetry-simulator
│   │   ├── go.sum
│   │   └── main.go
│   ├── ingestion-api/
│   │   ├── go.mod → github.com/idylicaro/go-farm-telemetry/services/ingestion-api
│   │   ├── go.sum
│   │   └── main.go
│   └── data-processor/
│       ├── go.mod → github.com/idylicaro/go-farm-telemetry/services/data-processor
│       ├── go.sum
│       └── main.go
```

## 🚀 Initial Setup

### 1. Clone and Initial Setup

```bash
git clone https://github.com/idylicaro/go-farm-telemetry.git
cd go-farm-telemetry
make dev-setup
```

### 2. Editor/IDE Setup (Optional)

You can use any editor or IDE for development. If you use VS Code, you may create your own workspace or open individual service folders. The provided VS Code workspace file is not required and can be ignored or deleted.

## 💻 Development Workflow

### Option 1: Full Local Development

1. **Start infrastructure only:**

   ```bash
   make start-infra  # Starts PostgreSQL + RabbitMQ only
   ```

2. **Run each service individually:**

   ```bash
   # Terminal 1 - API
   make go-run-api

   # Terminal 2 - Processor
   make go-run-processor

   # Terminal 3 - Simulator
   make go-run-simulator
   ```

### Option 2: Hybrid Development

```bash
# Start some services in Docker
docker-compose up -d postgres rabbitmq data-processor

# Run only the API locally for development
make go-run-api
```

### Option 3: Per-Module Development

Enter the specific service folder:

```bash
cd services/ingestion-api

# Download dependencies
go mod download

# Run the service
go run main.go

# Or with hot reload (using air)
air
```

## 🔧 Useful Commands

### Dependency Management

```bash
# For all services
make go-tidy

# For a specific service
cd services/ingestion-api
go mod tidy
go mod download
```

### Development

```bash
# See all available commands
make help

# Start infrastructure only
make start-infra

# Run services individually
make go-run-api
make go-run-processor
make go-run-simulator

# Check system health
make health
```

### Debugging

You can debug each service using your preferred editor or IDE. For VS Code, you may create a `.vscode/launch.json` in each service folder. For other editors, refer to their documentation for Go debugging support.

Example for VS Code (`services/ingestion-api/.vscode/launch.json`):

```json
{
  "version": "0.2.0",
  "configurations": [
    {
      "name": "Debug API",
      "type": "go",
      "request": "launch",
      "mode": "auto",
      "program": "${workspaceFolder}/main.go",
      "env": {
        "RABBITMQ_URL": "amqp://farm_admin:rabbit_secret_2024@localhost:5672/",
        "API_PORT": "8080"
      }
    }
  ]
}
```

## 🔄 Typical Development Workflow

### 1. New Feature Development

```bash
# 1. Ensure infrastructure is running
make start-infra

# 2. Enter the service you want to modify
cd services/ingestion-api

# 3. Make your code changes

# 4. Test locally
go run main.go

# 5. Run tests (when implemented)
go test ./...

# 6. Commit changes
git add .
git commit -m "feat: add new data validation"
```

### 2. Integration Testing

```bash
# 1. Stop all services
make stop

# 2. Rebuild and restart
make build && make start

# 3. Test the complete system
make test-api
make health
```

### 3. Adding New Dependencies

```bash
# Enter the specific service
cd services/ingestion-api

# Add the dependency
go get github.com/new-lib/awesome

# Update the module
go mod tidy

# Test if everything works
go run main.go
```

## 🌐 Development URLs and Ports

When running locally:

- **API**: http://localhost:8080
- **RabbitMQ Management**: http://localhost:15672
- **PostgreSQL**: localhost:5432

When running in Docker:

- **API**: http://localhost:8080
- **RabbitMQ Management**: http://localhost:15672
- **PostgreSQL**: localhost:5432

## 🔍 Troubleshooting

### Problem: "Module not found"

```bash
cd services/service-name
go mod tidy
go mod download
```

### Problem: "Connection refused"

```bash
# Check if infrastructure is running
make start-infra
make health
```

### Problem: Go modules not recognized by your editor

- Reload your editor window or session
- Ensure you are in the correct service folder
- For VS Code: `Ctrl+Shift+P` → "Go: Restart Language Server"
- For Neovim: Restart LSP or use `:LspRestart` if using nvim-lspconfig

## 🎯 Advantages of This Structure

✅ **Independent modules** - Each service can have different dependency versions
✅ **Independent deployment** - Each service can be versioned and deployed separately
✅ **Isolated development** - Changes in one service don't affect others
✅ **Scalability** - Easy to add new services
✅ **Editor agnostic** - Use any editor or IDE

This structure is ideal for microservices that need to evolve independently!
