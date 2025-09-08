# Farm Telemetry System

A comprehensive, production-ready telemetry system designed specifically for smart agriculture applications. This system provides a complete data pipeline from sensor simulation to storage, built with Go microservices and modern infrastructure tools.

## 🌾 Overview

This project simulates a real-world agricultural monitoring system where sensors scattered across farm fields continuously collect environmental data. The system processes this information in real-time, storing it for analysis and providing the foundation for automated farming decisions.

## 🏗️ Architecture

The system follows a microservices architecture with clear separation of concerns:

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│  Telemetry      │───▶│  Ingestion      │───▶│  Message Queue  │
│  Simulator      │    │  API            │    │  (RabbitMQ)     │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                                                       │
                                                       ▼
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│  PostgreSQL     │◀───│  Data           │◀───│  Queue          │
│  Database       │    │  Processor      │    │  Consumer       │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

### Components

1. **Telemetry Simulator**: Generates realistic sensor data for testing and development
2. **Ingestion API**: RESTful service that receives and validates incoming sensor data
3. **Data Processor**: Background service that processes and stores telemetry data
4. **Message Queue**: RabbitMQ handles asynchronous communication between services
5. **Database**: PostgreSQL stores all processed telemetry data

## 🚀 Quick Start

### Prerequisites

- Docker and Docker Compose
- Go 1.21+ (for local development)
- Git

### Quick Start (Docker Only)

1. **Clone the repository**

   ```bash
   git clone https://github.com/idylicaro/go-farm-telemetry.git
   cd go-farm-telemetry
   ```

2. **Copy environment configuration**

   ```bash
   cp .env.example .env
   ```

3. **Start all services**

   ```bash
   docker-compose up -d
   ```

4. **Verify the system is running**

   ```bash
   # Check API health
   curl http://localhost:8080/health

   # View logs
   docker-compose logs -f
   ```

### Development Setup

For active development with Go:

1. **Run the development setup**

   ```bash
   make dev-setup
   ```

2. **Open VS Code workspace**

   ```bash
   code .vscode/farm-telemetry.code-workspace
   ```

3. **Start infrastructure only**

   ```bash
   make start-infra  # PostgreSQL + RabbitMQ only
   ```

4. **Run services individually**
   ```bash
   # In separate terminals
   make go-run-api        # Ingestion API
   make go-run-processor  # Data Processor
   make go-run-simulator  # Telemetry Simulator
   ```

**📖 For detailed development instructions, see [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md)**

````

### What Happens Next

Once started, you'll see:

- The telemetry simulator generating sensor data every 30 seconds
- The ingestion API receiving and queuing this data
- The data processor consuming messages and storing them in PostgreSQL
- RabbitMQ managing message flow between services

## 📊 Monitoring and Testing

### RabbitMQ Management UI

Access the queue management interface at: http://localhost:15672

- Username: `farm_admin`
- Password: `rabbit_secret_2024`

### Testing the API

```bash
# Submit custom telemetry data
curl -X POST http://localhost:8080/telemetry \
-H "Content-Type: application/json" \
-d '{
 "device_id": "MANUAL_TEST",
 "moisture": 75.5,
 "temperature": 22.8,
 "humidity": 68.2,
 "ph_level": 6.7,
 "latitude": -23.550520,
 "longitude": -46.633309,
 "battery_level": 94.3
}'
````

### Database Access

Connect to PostgreSQL to view stored data:

```bash
# Using Docker
docker-compose exec postgres psql -U telemetry_user -d farm_telemetry

# Query recent data
SELECT * FROM telemetry_data ORDER BY timestamp DESC LIMIT 10;
```

## 🛠️ Development

### Project Structure

```
go-farm-telemetry/
├── services/
│   ├── telemetry-simulator/    # Sensor data simulation
│   ├── ingestion-api/          # Data ingestion REST API
│   └── data-processor/         # Message processing service
├── database/
│   └── init.sql               # Database initialization
├── docs/                      # Additional documentation
├── docker-compose.yml         # Multi-service orchestration
└── .env.example              # Environment configuration template
```

### Running Individual Services

Each service can be run independently for development:

```bash
# Telemetry Simulator
cd services/telemetry-simulator
go mod tidy && go run main.go

# Ingestion API
cd services/ingestion-api
go mod tidy && go run main.go

# Data Processor
cd services/data-processor
go mod tidy && go run main.go
```

### Environment Variables

Key configuration options (see `.env.example` for full list):

- `POSTGRES_URL`: Database connection string
- `RABBITMQ_URL`: Message queue connection
- `API_PORT`: HTTP server port
- `SIMULATION_INTERVAL`: How often to generate sensor data

## 📈 Data Schema

The system stores telemetry data with this structure:

```sql
CREATE TABLE telemetry_data (
    id SERIAL PRIMARY KEY,
    device_id VARCHAR(100) NOT NULL,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
    moisture DECIMAL(5,2) NOT NULL,      -- Soil moisture %
    temperature DECIMAL(5,2) NOT NULL,   -- Temperature °C
    humidity DECIMAL(5,2),               -- Air humidity %
    ph_level DECIMAL(4,2),               -- Soil pH level
    latitude DECIMAL(10,8),              -- GPS coordinates
    longitude DECIMAL(11,8),
    battery_level DECIMAL(5,2),          -- Device battery %
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
```

## 🔧 Customization

### Adding New Sensor Types

1. Update the `TelemetryData` struct in all services
2. Modify the database schema in `database/init.sql`
3. Add validation rules in the data processor
4. Update the simulator to generate new sensor data

### Scaling Considerations

- Multiple API instances can run behind a load balancer
- Data processor instances can be scaled horizontally
- RabbitMQ can be clustered for high availability
- PostgreSQL can be configured with read replicas

## 🚦 Production Readiness

This implementation provides a solid foundation with several production considerations:

### ✅ Included

- Multi-stage Docker builds for optimized images
- Health checks and graceful shutdown handling
- Structured logging with detailed error messages
- Message acknowledgment and retry mechanisms
- Database connection pooling and error handling
- Environment-based configuration management

### 🔄 Future Enhancements

- API authentication and rate limiting
- Metrics collection and monitoring dashboards
- Automated alerting for critical thresholds
- Data backup and disaster recovery procedures
- Circuit breakers and retry policies
- Advanced anomaly detection algorithms

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## 📝 License

This project is provided as a foundational template for agricultural telemetry systems. Use and modify as needed for your specific requirements.

---

_Built with ❤️ for sustainable agriculture and modern farming practices._
