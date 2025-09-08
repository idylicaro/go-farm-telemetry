# Farm Telemetry System - Technical Documentation

## System Architecture

### Overview

This system implements a modern telemetry pipeline specifically designed for agricultural monitoring. It follows microservices principles with clear separation between data generation, ingestion, processing, and storage.

### Data Flow

1. **Telemetry Simulator** generates realistic sensor data
2. **Ingestion API** receives data via HTTP POST requests
3. **RabbitMQ** queues messages for reliable processing
4. **Data Processor** validates and stores data in PostgreSQL
5. **PostgreSQL** provides persistent storage with indexing

### Service Dependencies

```mermaid
graph TD
    A[Telemetry Simulator] --> B[Ingestion API]
    B --> C[RabbitMQ]
    C --> D[Data Processor]
    D --> E[PostgreSQL]
    F[Management UI] --> C
```

## API Specifications

### Ingestion API

#### POST /telemetry

Accepts telemetry data from sensors.

**Request Headers:**

- `Content-Type: application/json`

**Request Body:**

```json
{
  "device_id": "string (required)",
  "timestamp": "ISO 8601 datetime (optional, defaults to current time)",
  "moisture": "float (required, 0-100)",
  "temperature": "float (required, -40 to 60)",
  "humidity": "float (optional, 0-100)",
  "ph_level": "float (optional, 0-14)",
  "latitude": "float (optional)",
  "longitude": "float (optional)",
  "battery_level": "float (optional, 0-100)"
}
```

**Response (200 OK):**

```json
{
  "status": "success",
  "message": "Telemetry data received and queued for processing",
  "data": {
    "device_id": "SENSOR_001",
    "processed_at": "2024-01-15T10:30:01Z",
    "queue_status": "queued"
  }
}
```

**Response (400 Bad Request):**

```json
{
  "status": "error",
  "message": "Invalid JSON data format"
}
```

#### GET /health

Returns service health status.

**Response (200 OK):**

```json
{
  "status": "success",
  "message": "Farm Telemetry Ingestion API is healthy",
  "data": {
    "timestamp": "2024-01-15T10:30:00Z",
    "version": "1.0.0",
    "service": "ingestion-api"
  }
}
```

## Database Schema

### telemetry_data Table

Primary table for storing processed sensor data.

```sql
CREATE TABLE telemetry_data (
    id SERIAL PRIMARY KEY,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    device_id VARCHAR(100) NOT NULL,
    moisture DECIMAL(5,2) NOT NULL,
    temperature DECIMAL(5,2) NOT NULL,
    humidity DECIMAL(5,2),
    ph_level DECIMAL(4,2),
    latitude DECIMAL(10,8),
    longitude DECIMAL(11,8),
    battery_level DECIMAL(5,2),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);
```

### Indexes

```sql
CREATE INDEX idx_telemetry_timestamp ON telemetry_data(timestamp);
CREATE INDEX idx_telemetry_device_id ON telemetry_data(device_id);
CREATE INDEX idx_telemetry_created_at ON telemetry_data(created_at);
```

## Message Queue Configuration

### RabbitMQ Setup

- **Queue Name**: `telemetry_data`
- **Durability**: Enabled (messages survive broker restart)
- **Auto-delete**: Disabled
- **Exclusive**: Disabled

### Message Format

Messages are JSON-serialized `TelemetryData` structures with the same format as the API request body.

### Processing Guarantees

- Messages are manually acknowledged after successful database storage
- Failed messages are requeued for retry
- QoS is set to 1 (process one message at a time per consumer)

## Configuration Management

### Environment Variables

#### Database Configuration

- `POSTGRES_DB`: Database name
- `POSTGRES_USER`: Database username
- `POSTGRES_PASSWORD`: Database password
- `POSTGRES_PORT`: Database port
- `POSTGRES_URL`: Full connection string

#### RabbitMQ Configuration

- `RABBITMQ_USER`: RabbitMQ username
- `RABBITMQ_PASSWORD`: RabbitMQ password
- `RABBITMQ_PORT`: AMQP port (5672)
- `RABBITMQ_MANAGEMENT_PORT`: Management UI port (15672)
- `RABBITMQ_URL`: Full connection string
- `RABBITMQ_QUEUE`: Queue name

#### Application Configuration

- `API_PORT`: HTTP server port
- `API_URL`: Full API URL for client connections
- `SIMULATION_INTERVAL`: Time between simulator data generation

## Docker Configuration

### Multi-stage Builds

All Go services use optimized multi-stage Docker builds:

1. Build stage: Full Go environment for compilation
2. Runtime stage: Minimal Alpine Linux with compiled binary

### Health Checks

- **Ingestion API**: HTTP health endpoint check
- **PostgreSQL**: `pg_isready` command
- **RabbitMQ**: `rabbitmq-diagnostics ping`

### Volume Management

- `postgres_data`: PostgreSQL data persistence
- `rabbitmq_data`: RabbitMQ data persistence

### Network Configuration

All services communicate via the `farm_telemetry_network` bridge network.

## Monitoring and Observability

### Logging Standards

All services implement structured logging with:

- ✅ Success operations with key metrics
- ❌ Error conditions with detailed context
- ⚠️ Warning conditions (validation failures, etc.)
- 📊 Performance metrics

### Key Metrics to Monitor

- API request rate and response times
- Message queue depth and processing rate
- Database connection pool status
- Service memory and CPU usage
- Error rates by service

### Health Check Endpoints

- **API**: `GET /health`
- **RabbitMQ Management**: `http://localhost:15672`
- **Database**: Connection health via application logs

## Security Considerations

### Current Implementation

- No authentication (development environment)
- CORS enabled for all origins
- Environment-based configuration
- No input sanitization beyond validation

### Production Recommendations

- Implement API authentication (JWT tokens)
- Add rate limiting and request throttling
- Enable HTTPS/TLS encryption
- Implement input sanitization
- Add audit logging
- Use secrets management for credentials

## Performance Characteristics

### Expected Throughput

- **API**: 1000+ requests/second (depending on hardware)
- **Message Processing**: 500+ messages/second per processor instance
- **Database Writes**: Limited by disk I/O and connection pool

### Scaling Strategies

- **Horizontal**: Multiple API and processor instances
- **Vertical**: Increased CPU/memory for database
- **Queue Clustering**: RabbitMQ cluster for high availability

### Resource Requirements

- **Minimum**: 2 CPU cores, 4GB RAM
- **Recommended**: 4 CPU cores, 8GB RAM
- **Storage**: 1GB per million records (estimated)

## Development Guidelines

### Code Standards

- Idiomatic Go code following community conventions
- Error handling with wrapped context
- Structured logging with consistent format
- Graceful shutdown handling
- Environment-based configuration

### Testing Approach

- Unit tests for business logic
- Integration tests for database operations
- API tests for endpoint validation
- Load tests for performance validation

### Deployment Pipeline

1. Code commit triggers CI/CD
2. Automated testing (unit, integration)
3. Docker image builds
4. Security scanning
5. Staging environment deployment
6. Production deployment with health checks

## Troubleshooting Guide

### Common Issues

#### Services Not Starting

```bash
# Check Docker Compose logs
docker-compose logs

# Verify network connectivity
docker network ls
docker network inspect go-farm-telemetry_farm_telemetry_network
```

#### Database Connection Issues

```bash
# Test database connectivity
docker-compose exec postgres pg_isready -U telemetry_user

# Check connection string format
echo $POSTGRES_URL
```

#### Message Queue Problems

```bash
# Check RabbitMQ status
docker-compose exec rabbitmq rabbitmq-diagnostics ping

# View queue statistics
docker-compose exec rabbitmq rabbitmqctl list_queues
```

#### API Not Responding

```bash
# Test API health
curl http://localhost:8080/health

# Check API logs
docker-compose logs ingestion-api
```

### Performance Issues

- Monitor database query performance
- Check message queue depth
- Verify adequate system resources
- Review service logs for bottlenecks

This documentation provides the foundation for understanding, deploying, and maintaining the Farm Telemetry System.
