package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
)

// TelemetryData represents the structure of sensor data
type TelemetryData struct {
	DeviceID     string    `json:"device_id"`
	Timestamp    time.Time `json:"timestamp"`
	Moisture     float64   `json:"moisture"`
	Temperature  float64   `json:"temperature"`
	Humidity     float64   `json:"humidity"`
	PHLevel      float64   `json:"ph_level"`
	Latitude     float64   `json:"latitude"`
	Longitude    float64   `json:"longitude"`
	BatteryLevel float64   `json:"battery_level"`
}

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	apiURL := os.Getenv("API_URL")
	if apiURL == "" {
		apiURL = "http://localhost:8080"
	}

	intervalStr := os.Getenv("SIMULATION_INTERVAL")
	if intervalStr == "" {
		intervalStr = "30s"
	}

	interval, err := time.ParseDuration(intervalStr)
	if err != nil {
		log.Fatalf("Invalid simulation interval: %v", err)
	}

	log.Printf("🌾 Farm Telemetry Simulator starting...")
	log.Printf("📡 Target API: %s", apiURL)
	log.Printf("⏱️  Simulation interval: %s", interval)

	// Start simulation loop
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Generate initial data immediately
	generateAndSendTelemetry(apiURL)

	for range ticker.C {
		generateAndSendTelemetry(apiURL)
	}
}

// generateAndSendTelemetry creates simulated sensor data and sends it to the API
func generateAndSendTelemetry(apiURL string) {
	// Simulate multiple sensors
	sensors := []string{"SENSOR_001", "SENSOR_002", "SENSOR_003", "SENSOR_004", "SENSOR_005"}

	for _, sensorID := range sensors {
		data := generateSensorData(sensorID)

		// Retry logic for sending data
		maxRetries := 3
		var err error

		for attempt := 0; attempt < maxRetries; attempt++ {
			err = sendTelemetryData(apiURL, data)
			if err == nil {
				log.Printf("✅ Data sent successfully from %s (Moisture: %.1f%%, Temp: %.1f°C)",
					sensorID, data.Moisture, data.Temperature)
				break
			}

			if attempt < maxRetries-1 {
				log.Printf("⚠️  Retry %d/%d for %s: %v", attempt+1, maxRetries, sensorID, err)
				time.Sleep(time.Duration(attempt+1) * time.Second) // Exponential backoff
			}
		}

		if err != nil {
			log.Printf("❌ Failed to send data from %s after %d attempts: %v", sensorID, maxRetries, err)
		}

		// Small delay between sensors to avoid overwhelming the API
		time.Sleep(100 * time.Millisecond)
	}
}

// generateSensorData creates realistic simulated sensor readings
func generateSensorData(deviceID string) TelemetryData {
	// Base coordinates for São Paulo, Brazil (agricultural region nearby)
	baseLat := -23.5505199
	baseLon := -46.6333094

	// Generate realistic variations
	data := TelemetryData{
		DeviceID:     deviceID,
		Timestamp:    time.Now(),
		Moisture:     generateMoisture(),
		Temperature:  generateTemperature(),
		Humidity:     generateHumidity(),
		PHLevel:      generatePHLevel(),
		Latitude:     baseLat + (rand.Float64()-0.5)*0.01, // Small area variation
		Longitude:    baseLon + (rand.Float64()-0.5)*0.01,
		BatteryLevel: generateBatteryLevel(),
	}

	return data
}

// generateMoisture simulates soil moisture percentage (30-90%)
func generateMoisture() float64 {
	// Normal distribution around 60% with some variation
	base := 60.0
	variation := rand.Float64()*30.0 - 15.0 // ±15%
	moisture := base + variation

	// Keep within realistic bounds
	if moisture < 20 {
		moisture = 20
	}
	if moisture > 95 {
		moisture = 95
	}

	return round(moisture, 1)
}

// generateTemperature simulates temperature in Celsius (15-35°C)
func generateTemperature() float64 {
	// Vary temperature based on time of day
	hour := time.Now().Hour()
	var baseTemp float64

	if hour >= 6 && hour <= 18 { // Daytime
		baseTemp = 25.0 + rand.Float64()*8.0 // 25-33°C
	} else { // Nighttime
		baseTemp = 18.0 + rand.Float64()*7.0 // 18-25°C
	}

	return round(baseTemp, 1)
}

// generateHumidity simulates air humidity percentage (50-95%)
func generateHumidity() float64 {
	base := 75.0
	variation := rand.Float64()*20.0 - 10.0 // ±10%
	humidity := base + variation

	if humidity < 40 {
		humidity = 40
	}
	if humidity > 95 {
		humidity = 95
	}

	return round(humidity, 1)
}

// generatePHLevel simulates soil pH level (5.5-8.0)
func generatePHLevel() float64 {
	// Normal agricultural soil pH
	base := 6.8
	variation := rand.Float64()*1.0 - 0.5 // ±0.5
	ph := base + variation

	if ph < 5.5 {
		ph = 5.5
	}
	if ph > 8.0 {
		ph = 8.0
	}

	return round(ph, 2)
}

// generateBatteryLevel simulates device battery level (20-100%)
func generateBatteryLevel() float64 {
	// Slowly decreasing battery with some randomness
	base := 85.0
	variation := rand.Float64()*30.0 - 15.0
	battery := base + variation

	if battery < 15 {
		battery = 15
	}
	if battery > 100 {
		battery = 100
	}

	return round(battery, 1)
}

// sendTelemetryData sends the generated data to the ingestion API
func sendTelemetryData(apiURL string, data TelemetryData) error {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	url := apiURL + "/telemetry"

	// Create HTTP client with timeout
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to send HTTP request: %w", err)
	}
	defer resp.Body.Close()

	// Handle different status codes
	switch resp.StatusCode {
	case http.StatusOK, http.StatusAccepted:
		return nil
	case http.StatusServiceUnavailable:
		return fmt.Errorf("service temporarily unavailable (503) - message queue down")
	case http.StatusInternalServerError:
		return fmt.Errorf("server error (500) - check API logs")
	case http.StatusBadRequest:
		return fmt.Errorf("bad request (400) - invalid data format")
	default:
		return fmt.Errorf("unexpected response status: %d", resp.StatusCode)
	}
}

// round rounds a float64 to the specified number of decimal places
func round(val float64, precision int) float64 {
	ratio := math.Pow10(precision)
	return math.Round(val*ratio) / ratio
}

// TODO: Add more sophisticated simulation patterns:
// - Seasonal variations in temperature and moisture
// - Weather event simulation (rain, drought)
// - Device malfunction simulation
// - GPS movement patterns for mobile sensors
