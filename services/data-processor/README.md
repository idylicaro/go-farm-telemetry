# Data Processor

The Data Processor is the analytical brain of our telemetry system. It sits quietly in the background, consuming messages from the queue and transforming raw sensor data into meaningful, stored information that drives agricultural decisions.

## What It Does

This service continuously monitors the RabbitMQ queue for incoming telemetry data. When messages arrive, it validates the sensor readings, processes them according to agricultural standards, and stores everything in our PostgreSQL database.

But it's more than just a data mover. The processor performs intelligent validation - checking that temperature readings make sense, ensuring moisture levels are within realistic ranges, and flagging any anomalies that might indicate sensor malfunctions or extraordinary conditions.

## Key Features

- **Continuous message processing**: Always listening for new telemetry data
- **Smart validation**: Rejects impossible readings and sanitizes data
- **Reliable storage**: Ensures data integrity with transactional database operations
- **Graceful error handling**: Failed messages are requeued for retry
- **Performance optimization**: Processes one message at a time to ensure data consistency
- **Automatic reconnection**: Handles database and queue connection failures

## Data Validation Rules

The processor applies agricultural-specific validation:

- **Temperature**: Must be between -40°C and 60°C (extreme but possible agricultural conditions)
- **Moisture**: 0-100% (standard percentage range)
- **Humidity**: 0-100% (standard percentage range)
- **pH Level**: 0-14 (standard pH scale)
- **Battery Level**: 0-100% (standard percentage range)
- **Device ID**: Must be present and non-empty
- **Timestamp**: Auto-generated if missing

Any data outside these ranges is logged as an error and the message is requeued for later processing, allowing for temporary sensor malfunctions or calibration issues.

## Processing Flow

1. **Message Consumption**: Listens to the RabbitMQ queue
2. **JSON Parsing**: Converts message body to structured data
3. **Validation**: Applies agricultural sensor validation rules
4. **Storage**: Inserts valid data into PostgreSQL
5. **Acknowledgment**: Confirms successful processing to the queue
6. **Error Handling**: Requeues failed messages for retry

## Running the Service

### With Docker Compose (Recommended)

```bash
# From the project root
docker-compose up data-processor
```

### Standalone Development

```bash
# Navigate to the processor directory
cd services/data-processor

# Install dependencies
go mod tidy

# Set environment variables
export POSTGRES_URL=postgres://telemetry_user:telemetry_secret_2024@localhost:5432/farm_telemetry?sslmode=disable
export RABBITMQ_URL=amqp://guest:guest@localhost:5672/
export RABBITMQ_QUEUE=telemetry_data

# Run the processor
go run main.go
```

## Configuration

The service reads configuration from environment variables:

- `POSTGRES_URL`: Database connection string
- `RABBITMQ_URL`: Message queue connection string
- `RABBITMQ_QUEUE`: Queue name to consume from (default: telemetry_data)

## Architecture Role

This service bridges the gap between raw sensor data and actionable agricultural insights. It's designed to be the single source of truth for data validation and the primary gateway to our data storage layer.

The processor is stateless and can be scaled horizontally - you can run multiple instances to handle higher data volumes. Each instance will consume messages from the same queue, naturally distributing the workload.

## Database Schema

The processor stores data in the `telemetry_data` table with these columns:

- `id`: Auto-incrementing primary key
- `device_id`: Sensor identifier
- `timestamp`: When the reading was taken
- `moisture`: Soil moisture percentage
- `temperature`: Temperature in Celsius
- `humidity`: Air humidity percentage
- `ph_level`: Soil pH level
- `latitude`: GPS latitude
- `longitude`: GPS longitude
- `battery_level`: Device battery percentage
- `created_at`: When the record was stored
- `updated_at`: When the record was last modified

## Monitoring and Observability

The processor logs all significant events:

- ✅ Successful data processing with key metrics
- ❌ Validation failures with detailed error messages
- ⚠️ Connection issues and recovery attempts
- 📊 Processing statistics and performance metrics

## Future Enhancements

The current implementation provides solid data processing, but could be extended with:

- Anomaly detection algorithms for unusual sensor patterns
- Automated alert generation for critical thresholds
- Data aggregation for trend analysis
- Integration with weather APIs for context
- Predictive maintenance notifications for low battery devices
- Historical trend analysis and reporting

This processor ensures that every piece of sensor data is validated, processed, and stored with care - providing the foundation for all agricultural insights and decisions.
