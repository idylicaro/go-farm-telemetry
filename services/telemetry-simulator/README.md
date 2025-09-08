# Telemetry Simulator

The Telemetry Simulator is the heart of our data generation system. Think of it as a digital farm that never sleeps - it continuously creates realistic sensor data that mimics what you'd expect from actual agricultural monitoring devices scattered across crop fields.

## What It Does

This service simulates five different sensor devices, each generating data every 30 seconds (configurable). Each "sensor" reports:

- **Soil Moisture**: Percentage readings that fluctuate based on realistic agricultural patterns
- **Temperature**: Values that change throughout the day, warmer during daylight hours
- **Air Humidity**: Atmospheric moisture levels that complement the soil data
- **pH Levels**: Soil acidity measurements crucial for crop health
- **GPS Coordinates**: Location data with small variations to simulate sensor placement
- **Battery Level**: Device power status that gradually decreases over time

## How It Works

The simulator doesn't just generate random numbers - it creates data that tells a story. Temperature readings follow daily cycles, moisture levels respond to seasonal patterns, and even the battery levels slowly drain as real devices would.

Every few seconds, the simulator packages this data into JSON messages and sends them to our Ingestion API. It's like having a tireless farm worker who never forgets to check the sensors and always reports back with precise measurements.

## Running the Service

### With Docker Compose (Recommended)

```bash
# From the project root
docker-compose up telemetry-simulator
```

### Standalone Development

```bash
# Navigate to the simulator directory
cd services/telemetry-simulator

# Install dependencies
go mod tidy

# Set environment variables
export API_URL=http://localhost:8080
export SIMULATION_INTERVAL=30s

# Run the simulator
go run main.go
```

## Configuration

The simulator reads its configuration from environment variables:

- `API_URL`: Where to send the telemetry data (default: http://localhost:8080)
- `SIMULATION_INTERVAL`: How often to generate data (default: 30s)

## Architecture Role

This service sits at the beginning of our data pipeline. It feeds the entire system with a constant stream of agricultural data, allowing you to test and develop the other components without needing physical sensors.

The beauty of this approach is that you can adjust the simulation patterns to test different scenarios - drought conditions, equipment failures, seasonal changes, or even equipment theft (when GPS coordinates suddenly change dramatically).

## Future Enhancements

The current version provides a solid foundation, but there's room for more sophisticated simulation:

- Weather event patterns (sudden temperature drops, moisture spikes during rain)
- Device malfunction scenarios (missing data, erratic readings)
- Seasonal variations (different baseline values for different times of year)
- Mobile sensor simulation (GPS coordinates that follow patterns like irrigation equipment)

This simulator gives you the power to test your entire telemetry system with realistic, varied data - no farm required.
