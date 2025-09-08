-- Initialize Farm Telemetry Database with TimescaleDB
-- This script creates the necessary tables for storing telemetry data with time-series optimization

-- Enable TimescaleDB extension
CREATE EXTENSION IF NOT EXISTS timescaledb;

-- Create the telemetry_data table
CREATE TABLE IF NOT EXISTS telemetry_data (
    id SERIAL NOT NULL,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    device_id TEXT NOT NULL, -- Changed from VARCHAR to TEXT
    moisture DECIMAL(5,2) NOT NULL, -- Soil moisture percentage (0-100)
    temperature DECIMAL(5,2) NOT NULL, -- Temperature in Celsius
    humidity DECIMAL(5,2), -- Air humidity percentage (0-100)
    ph_level DECIMAL(4,2), -- Soil pH level (0-14)
    latitude DECIMAL(10,8), -- GPS latitude
    longitude DECIMAL(11,8), -- GPS longitude
    battery_level DECIMAL(5,2), -- Device battery level (0-100)
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- Composite primary key including timestamp for TimescaleDB compatibility
    PRIMARY KEY (id, timestamp)
);

-- Convert to TimescaleDB hypertable (partitioned by time)
SELECT create_hypertable('telemetry_data', 'timestamp', if_not_exists => TRUE);

-- Create indexes for better query performance
CREATE INDEX IF NOT EXISTS idx_telemetry_timestamp ON telemetry_data(timestamp);
CREATE INDEX IF NOT EXISTS idx_telemetry_device_id ON telemetry_data(device_id);
CREATE INDEX IF NOT EXISTS idx_telemetry_created_at ON telemetry_data(created_at);

-- Create composite index for device_id and timestamp (common query pattern)
CREATE INDEX IF NOT EXISTS idx_telemetry_device_timestamp ON telemetry_data(device_id, timestamp DESC);

-- Create a function to update the updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Create trigger to automatically update the updated_at column
CREATE TRIGGER update_telemetry_data_updated_at 
    BEFORE UPDATE ON telemetry_data 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();

-- Insert some sample data for testing (optional)
INSERT INTO telemetry_data (device_id, moisture, temperature, humidity, ph_level, latitude, longitude, battery_level) VALUES
    ('SENSOR_001', 65.5, 23.2, 78.3, 6.8, -23.5505199, -46.6333094, 85.2),
    ('SENSOR_002', 72.1, 24.8, 82.1, 7.2, -23.5489270, -46.6388767, 92.7),
    ('SENSOR_003', 58.9, 22.1, 75.6, 6.5, -23.5517440, -46.6342115, 78.9);

-- Create continuous aggregates for real-time analytics
-- Hourly averages
CREATE MATERIALIZED VIEW IF NOT EXISTS telemetry_hourly_avg
WITH (timescaledb.continuous) AS
SELECT 
    time_bucket('1 hour', timestamp) AS bucket,
    device_id,
    AVG(moisture) AS avg_moisture,
    AVG(temperature) AS avg_temperature,
    AVG(humidity) AS avg_humidity,
    AVG(ph_level) AS avg_ph_level,
    AVG(battery_level) AS avg_battery_level,
    COUNT(*) AS readings_count
FROM telemetry_data
GROUP BY bucket, device_id
WITH NO DATA;

-- Daily aggregates
CREATE MATERIALIZED VIEW IF NOT EXISTS telemetry_daily_avg
WITH (timescaledb.continuous) AS
SELECT 
    time_bucket('1 day', timestamp) AS bucket,
    device_id,
    AVG(moisture) AS avg_moisture,
    MIN(moisture) AS min_moisture,
    MAX(moisture) AS max_moisture,
    AVG(temperature) AS avg_temperature,
    MIN(temperature) AS min_temperature,
    MAX(temperature) AS max_temperature,
    AVG(humidity) AS avg_humidity,
    AVG(ph_level) AS avg_ph_level,
    AVG(battery_level) AS avg_battery_level,
    COUNT(*) AS readings_count
FROM telemetry_data
GROUP BY bucket, device_id
WITH NO DATA;

-- Enable continuous aggregate refresh policies
SELECT add_continuous_aggregate_policy('telemetry_hourly_avg',
    start_offset => INTERVAL '3 hours',
    end_offset => INTERVAL '1 hour',
    schedule_interval => INTERVAL '1 hour');

SELECT add_continuous_aggregate_policy('telemetry_daily_avg',
    start_offset => INTERVAL '3 days',
    end_offset => INTERVAL '1 day',
    schedule_interval => INTERVAL '1 day');

-- Add data retention policy (keep data for 1 year, drop older)
SELECT add_retention_policy('telemetry_data', INTERVAL '1 year');

-- Create compression policy for older data (compress data older than 7 days)
SELECT add_compression_policy('telemetry_data', INTERVAL '7 days');

-- Display initialization completion message
DO $$
BEGIN
    RAISE NOTICE 'Farm Telemetry Database with TimescaleDB initialized successfully!';
    RAISE NOTICE 'Created hypertable: telemetry_data';
    RAISE NOTICE 'Created continuous aggregates: telemetry_hourly_avg, telemetry_daily_avg';
    RAISE NOTICE 'Added retention policy: 1 year';
    RAISE NOTICE 'Added compression policy: 7 days';
    RAISE NOTICE 'Added sample data for testing';
END $$;