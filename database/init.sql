-- Initialize Farm Telemetry Database
-- This script creates the necessary tables for storing telemetry data

-- Create the telemetry_data table
CREATE TABLE IF NOT EXISTS telemetry_data (
    id SERIAL PRIMARY KEY,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    device_id VARCHAR(100) NOT NULL,
    moisture DECIMAL(5,2) NOT NULL, -- Soil moisture percentage (0-100)
    temperature DECIMAL(5,2) NOT NULL, -- Temperature in Celsius
    humidity DECIMAL(5,2), -- Air humidity percentage (0-100)
    ph_level DECIMAL(4,2), -- Soil pH level (0-14)
    latitude DECIMAL(10,8), -- GPS latitude
    longitude DECIMAL(11,8), -- GPS longitude
    battery_level DECIMAL(5,2), -- Device battery level (0-100)
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for better query performance
CREATE INDEX IF NOT EXISTS idx_telemetry_timestamp ON telemetry_data(timestamp);
CREATE INDEX IF NOT EXISTS idx_telemetry_device_id ON telemetry_data(device_id);
CREATE INDEX IF NOT EXISTS idx_telemetry_created_at ON telemetry_data(created_at);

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

-- Display initialization completion message
DO $$
BEGIN
    RAISE NOTICE 'Farm Telemetry Database initialized successfully!';
    RAISE NOTICE 'Created table: telemetry_data';
    RAISE NOTICE 'Added sample data for testing';
END $$;
