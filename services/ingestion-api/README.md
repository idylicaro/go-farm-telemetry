# Ingestion API

The Ingestion API serves as the front door for all telemetry data entering our system. It's a RESTful service built with Gin that receives sensor data and immediately queues it for processing - think of it as a sophisticated mail sorter that never loses a package.

## What It Does

This service provides a simple but robust HTTP endpoint that agricultural sensors can call to submit their data. When data arrives, the API performs basic validation, adds timestamps if needed, and then forwards everything to our message queue system for processing.

The API is designed to be fast and reliable. It doesn't try to process or store the data itself - instead, it focuses on doing one thing well: getting data safely into the system as quickly as possible.

## Key Features

- **High-speed data ingestion**: Built with Gin for minimal latency
- **Automatic queuing**: All validated data goes straight to RabbitMQ
- **Input validation**: Ensures data integrity before processing
- **Health monitoring**: Built-in health check endpoint
- **CORS support**: Ready for web-based sensor clients
- **Error handling**: Graceful failure handling with detailed error messages

## API Endpoints

### POST /telemetry

Submit telemetry data from sensors.

**Request body:**

```json
{
  "device_id": "SENSOR_001",
  "timestamp": "2024-01-15T10:30:00Z",
  "moisture": 65.5,
  "temperature": 23.2,
  "humidity": 78.3,
  "ph_level": 6.8,
  "latitude": -23.5505199,
  "longitude": -46.6333094,
  "battery_level": 85.2
}
```

**Response:**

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

### GET /health

Check if the service is running properly.

### GET /

Get API information and available endpoints.

## Running the Service

### With Docker Compose (Recommended)

```bash
# From the project root
docker-compose up ingestion-api
```

### Standalone Development

```bash
# Navigate to the API directory
cd services/ingestion-api

# Install dependencies
go mod tidy

# Set environment variables
export RABBITMQ_URL=amqp://guest:guest@localhost:5672/
export RABBITMQ_QUEUE=telemetry_data
export API_PORT=8080

# Run the API
go run main.go
```

## Testing the API

Once running, you can test the API with curl:

```bash
# Submit test telemetry data
curl -X POST http://localhost:8080/telemetry \
  -H "Content-Type: application/json" \
  -d '{
    "device_id": "TEST_SENSOR",
    "moisture": 67.3,
    "temperature": 24.1,
    "humidity": 72.5,
    "ph_level": 6.9,
    "latitude": -23.550520,
    "longitude": -46.633309,
    "battery_level": 88.7
  }'

# Check service health
curl http://localhost:8080/health
```

## Configuration

The service reads configuration from environment variables:

- `RABBITMQ_URL`: Connection string for RabbitMQ (default: amqp://guest:guest@localhost:5672/)
- `RABBITMQ_QUEUE`: Queue name for telemetry data (default: telemetry_data)
- `API_PORT`: Port to run the HTTP server (default: 8080)

## Architecture Role

This API sits between the sensors (or simulator) and our message queue. It's designed to handle high volumes of incoming data while maintaining data integrity. The service is stateless, which means you can run multiple instances behind a load balancer for increased capacity.

The API doesn't try to be clever about the data - it validates the structure, ensures required fields are present, and then gets the data into the queue as fast as possible. This separation of concerns means the API can focus on ingestion speed while other services handle the complex processing logic.

## Production Considerations

While this implementation provides a solid foundation, production deployments would benefit from:

- Rate limiting to prevent sensor spam
- Authentication tokens for device security
- Input sanitization for enhanced security
- Batch endpoints for multiple readings
- Metrics collection for monitoring
- Circuit breakers for external dependencies

The current design prioritizes clarity and functionality over advanced features, making it perfect for development and testing scenarios.
