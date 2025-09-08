package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/streadway/amqp"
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

// DataProcessor manages the processing of telemetry data
type DataProcessor struct {
	db         *sql.DB
	rabbitConn *amqp.Connection
	channel    *amqp.Channel
	queue      amqp.Queue
}

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Initialize processor
	processor, err := NewDataProcessor()
	if err != nil {
		log.Fatalf("Failed to initialize data processor: %v", err)
	}
	defer processor.Close()

	log.Printf("🔄 Farm Telemetry Data Processor starting...")
	log.Printf("📊 Connected to PostgreSQL database")
	log.Printf("📨 Connected to RabbitMQ queue: %s", processor.queue.Name)

	// Set up graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start processing messages
	go processor.StartProcessing()

	// Wait for shutdown signal
	<-sigChan
	log.Println("🛑 Shutdown signal received, stopping data processor...")
}

// NewDataProcessor creates a new instance of the data processor
func NewDataProcessor() (*DataProcessor, error) {
	// Initialize database connection
	postgresURL := os.Getenv("POSTGRES_URL")
	if postgresURL == "" {
		postgresURL = "postgres://telemetry_user:telemetry_secret_2024@localhost:5432/farm_telemetry?sslmode=disable"
	}

	db, err := sql.Open("postgres", postgresURL)
	if err != nil {
		return nil, err
	}

	// Test database connection
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	// Initialize RabbitMQ connection
	rabbitmqURL := os.Getenv("RABBITMQ_URL")
	if rabbitmqURL == "" {
		rabbitmqURL = "amqp://guest:guest@localhost:5672/"
	}

	conn, err := amqp.Dial(rabbitmqURL)
	if err != nil {
		db.Close()
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		db.Close()
		return nil, err
	}

	// Declare the queue (ensure it exists)
	queueName := os.Getenv("RABBITMQ_QUEUE")
	if queueName == "" {
		queueName = "telemetry_data"
	}

	queue, err := ch.QueueDeclare(
		queueName, // name
		true,      // durable
		false,     // delete when unused
		false,     // exclusive
		false,     // no-wait
		nil,       // arguments
	)
	if err != nil {
		ch.Close()
		conn.Close()
		db.Close()
		return nil, err
	}

	// Set QoS to process one message at a time
	if err := ch.Qos(1, 0, false); err != nil {
		ch.Close()
		conn.Close()
		db.Close()
		return nil, err
	}

	return &DataProcessor{
		db:         db,
		rabbitConn: conn,
		channel:    ch,
		queue:      queue,
	}, nil
}

// Close closes all connections
func (dp *DataProcessor) Close() {
	if dp.channel != nil {
		dp.channel.Close()
	}
	if dp.rabbitConn != nil {
		dp.rabbitConn.Close()
	}
	if dp.db != nil {
		dp.db.Close()
	}
}

// StartProcessing begins consuming messages from the queue
func (dp *DataProcessor) StartProcessing() {
	// Start consuming messages
	msgs, err := dp.channel.Consume(
		dp.queue.Name, // queue
		"",            // consumer
		false,         // auto-ack (we'll manually ack after processing)
		false,         // exclusive
		false,         // no-local
		false,         // no-wait
		nil,           // args
	)
	if err != nil {
		log.Fatalf("Failed to start consuming messages: %v", err)
	}

	log.Printf("📨 Waiting for telemetry messages. To exit press CTRL+C")

	// Process messages
	for msg := range msgs {
		if err := dp.processMessage(msg); err != nil {
			log.Printf("❌ Failed to process message: %v", err)
			// Reject message and requeue it
			msg.Nack(false, true)
		} else {
			// Acknowledge successful processing
			msg.Ack(false)
		}
	}
}

// processMessage processes a single telemetry message
func (dp *DataProcessor) processMessage(msg amqp.Delivery) error {
	// Parse the telemetry data
	var data TelemetryData
	if err := json.Unmarshal(msg.Body, &data); err != nil {
		return err
	}

	// Validate data
	if err := dp.validateTelemetryData(&data); err != nil {
		log.Printf("⚠️  Invalid telemetry data from %s: %v", data.DeviceID, err)
		return err
	}

	// Process and store the data
	if err := dp.storeTelemetryData(&data); err != nil {
		return err
	}

	log.Printf("✅ Processed telemetry data from %s (Temp: %.1f°C, Moisture: %.1f%%, Battery: %.1f%%)",
		data.DeviceID, data.Temperature, data.Moisture, data.BatteryLevel)

	// TODO: Add additional processing logic here:
	// - Check for anomalies or alerts
	// - Calculate trends and statistics
	// - Trigger notifications for critical values
	// - Update device status tracking
	// - Generate aggregated reports

	return nil
}

// validateTelemetryData performs basic validation on telemetry data
func (dp *DataProcessor) validateTelemetryData(data *TelemetryData) error {
	// Basic field validation
	if data.DeviceID == "" {
		return fmt.Errorf("device_id is required")
	}

	if data.Timestamp.IsZero() {
		data.Timestamp = time.Now()
	}

	// Validate sensor ranges (basic sanity checks)
	if data.Moisture < 0 || data.Moisture > 100 {
		return fmt.Errorf("moisture value out of range: %.2f", data.Moisture)
	}

	if data.Temperature < -40 || data.Temperature > 60 {
		return fmt.Errorf("temperature value out of range: %.2f", data.Temperature)
	}

	if data.Humidity < 0 || data.Humidity > 100 {
		return fmt.Errorf("humidity value out of range: %.2f", data.Humidity)
	}

	if data.PHLevel < 0 || data.PHLevel > 14 {
		return fmt.Errorf("pH level out of range: %.2f", data.PHLevel)
	}

	if data.BatteryLevel < 0 || data.BatteryLevel > 100 {
		return fmt.Errorf("battery level out of range: %.2f", data.BatteryLevel)
	}

	return nil
}

// storeTelemetryData stores the processed data in the database
func (dp *DataProcessor) storeTelemetryData(data *TelemetryData) error {
	query := `
		INSERT INTO telemetry_data 
		(device_id, timestamp, moisture, temperature, humidity, ph_level, latitude, longitude, battery_level)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	_, err := dp.db.Exec(query,
		data.DeviceID,
		data.Timestamp,
		data.Moisture,
		data.Temperature,
		data.Humidity,
		data.PHLevel,
		data.Latitude,
		data.Longitude,
		data.BatteryLevel,
	)

	if err != nil {
		return fmt.Errorf("failed to insert telemetry data: %w", err)
	}

	return nil
}

// TODO: Implement additional processing features:
// - Data aggregation and statistics calculation
// - Anomaly detection algorithms
// - Alert generation for critical thresholds
// - Data enrichment (weather data correlation, etc.)
// - Historical trend analysis
// - Device health monitoring and predictive maintenance
// - Automated irrigation recommendations
// - Integration with external agricultural APIs
