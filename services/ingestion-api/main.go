package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/streadway/amqp"
)

// TelemetryData represents the structure of incoming sensor data
type TelemetryData struct {
	DeviceID     string    `json:"device_id" binding:"required"`
	Timestamp    time.Time `json:"timestamp" binding:"required"`
	Moisture     float64   `json:"moisture" binding:"required"`
	Temperature  float64   `json:"temperature" binding:"required"`
	Humidity     float64   `json:"humidity"`
	PHLevel      float64   `json:"ph_level"`
	Latitude     float64   `json:"latitude"`
	Longitude    float64   `json:"longitude"`
	BatteryLevel float64   `json:"battery_level"`
}

// APIResponse represents a standard API response
type APIResponse struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// RabbitMQConnection manages the RabbitMQ connection with auto-reconnection
type RabbitMQConnection struct {
	url         string
	queueName   string
	conn        *amqp.Connection
	channel     *amqp.Channel
	queue       amqp.Queue
	connected   bool
	mutex       sync.RWMutex
	closeChan   chan *amqp.Error
	reconnectCh chan bool
}

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Initialize RabbitMQ connection
	rabbitmqURL := os.Getenv("RABBITMQ_URL")
	if rabbitmqURL == "" {
		rabbitmqURL = "amqp://guest:guest@localhost:5672/"
	}

	queueName := os.Getenv("RABBITMQ_QUEUE")
	if queueName == "" {
		queueName = "telemetry_data"
	}

	rabbitMQ := &RabbitMQConnection{
		url:         rabbitmqURL,
		queueName:   queueName,
		reconnectCh: make(chan bool),
	}

	// Start connection with retry logic
	go rabbitMQ.startWithRetry()

	// Wait a moment for initial connection
	time.Sleep(2 * time.Second)

	// Initialize Gin router
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	// Add CORS middleware for development
	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, APIResponse{
			Status:  "success",
			Message: "Farm Telemetry Ingestion API is healthy",
			Data: map[string]interface{}{
				"timestamp":          time.Now(),
				"version":            "1.0.0",
				"service":            "ingestion-api",
				"rabbitmq_connected": rabbitMQ.isConnected(),
			},
		})
	})

	// Main telemetry endpoint
	router.POST("/telemetry", func(c *gin.Context) {
		handleTelemetryData(c, rabbitMQ)
	})

	// API information endpoint
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, APIResponse{
			Status:  "success",
			Message: "Farm Telemetry Ingestion API",
			Data: map[string]interface{}{
				"endpoints": map[string]string{
					"POST /telemetry": "Submit telemetry data",
					"GET /health":     "Health check",
				},
				"version": "1.0.0",
			},
		})
	})

	// Start server
	port := os.Getenv("API_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("🚀 Farm Telemetry Ingestion API starting on port %s", port)
	log.Printf("📡 Connecting to RabbitMQ queue: %s", queueName)
	log.Printf("🌐 Endpoints available:")
	log.Printf("   POST /telemetry - Submit telemetry data")
	log.Printf("   GET  /health    - Health check")

	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// startWithRetry initializes the RabbitMQ connection with retry logic
func (r *RabbitMQConnection) startWithRetry() {
	for {
		err := r.connect()
		if err != nil {
			log.Printf("❌ Failed to connect to RabbitMQ: %v. Retrying in 5 seconds...", err)
			time.Sleep(5 * time.Second)
			continue
		}

		log.Printf("✅ Successfully connected to RabbitMQ queue: %s", r.queueName)

		// Monitor connection
		r.monitorConnection()

		// If we reach here, connection was lost
		log.Printf("⚠️  RabbitMQ connection lost. Attempting to reconnect...")
		time.Sleep(2 * time.Second)
	}
}

// connect establishes a connection to RabbitMQ
func (r *RabbitMQConnection) connect() error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	// Close existing connections if any
	r.disconnect()

	// Connect to RabbitMQ
	conn, err := amqp.Dial(r.url)
	if err != nil {
		return err
	}

	// Create a channel
	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return err
	}

	// Declare the queue
	queue, err := ch.QueueDeclare(
		r.queueName, // name
		true,        // durable
		false,       // delete when unused
		false,       // exclusive
		false,       // no-wait
		nil,         // arguments
	)
	if err != nil {
		ch.Close()
		conn.Close()
		return err
	}

	r.conn = conn
	r.channel = ch
	r.queue = queue
	r.connected = true

	// Set up close notification
	r.closeChan = make(chan *amqp.Error)
	r.conn.NotifyClose(r.closeChan)

	return nil
}

// disconnect closes the current connection
func (r *RabbitMQConnection) disconnect() {
	r.connected = false
	if r.channel != nil {
		r.channel.Close()
		r.channel = nil
	}
	if r.conn != nil {
		r.conn.Close()
		r.conn = nil
	}
}

// monitorConnection monitors the connection and triggers reconnection if needed
func (r *RabbitMQConnection) monitorConnection() {
	err := <-r.closeChan
	if err != nil {
		log.Printf("⚠️  RabbitMQ connection closed: %v", err)
	}
	r.mutex.Lock()
	r.connected = false
	r.mutex.Unlock()
}

// isConnected returns the current connection status
func (r *RabbitMQConnection) isConnected() bool {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	return r.connected && r.conn != nil && !r.conn.IsClosed()
}

// publishMessage publishes a message to the RabbitMQ queue with retry logic
func (r *RabbitMQConnection) publishMessage(data []byte) error {
	maxRetries := 3
	retryDelay := 1 * time.Second

	for attempt := 0; attempt < maxRetries; attempt++ {
		if !r.isConnected() {
			if attempt < maxRetries-1 {
				log.Printf("⚠️  RabbitMQ not connected, waiting for reconnection... (attempt %d/%d)", attempt+1, maxRetries)
				time.Sleep(retryDelay)
				continue
			}
			return fmt.Errorf("RabbitMQ not connected after %d attempts", maxRetries)
		}

		r.mutex.RLock()
		channel := r.channel
		queueName := r.queue.Name
		r.mutex.RUnlock()

		if channel == nil {
			r.mutex.RUnlock()
			if attempt < maxRetries-1 {
				time.Sleep(retryDelay)
				continue
			}
			return fmt.Errorf("channel is nil")
		}

		err := channel.Publish(
			"",        // exchange
			queueName, // routing key (queue name)
			false,     // mandatory
			false,     // immediate
			amqp.Publishing{
				ContentType:  "application/json",
				Body:         data,
				DeliveryMode: amqp.Persistent, // Make message persistent
				Timestamp:    time.Now(),
			},
		)

		if err == nil {
			return nil // Success
		}

		log.Printf("⚠️  Failed to publish message (attempt %d/%d): %v", attempt+1, maxRetries, err)

		// Mark as disconnected if we get a connection error
		if amqpErr, ok := err.(*amqp.Error); ok && (amqpErr.Code == 504 || amqpErr.Code == 503) {
			r.mutex.Lock()
			r.connected = false
			r.mutex.Unlock()
		}

		if attempt < maxRetries-1 {
			time.Sleep(retryDelay)
			retryDelay *= 2 // Exponential backoff
		}
	}

	return fmt.Errorf("failed to publish message after %d attempts", maxRetries)
}

// handleTelemetryData processes incoming telemetry data
func handleTelemetryData(c *gin.Context, rabbitMQ *RabbitMQConnection) {
	var telemetryData TelemetryData

	// Bind JSON data to struct
	if err := c.ShouldBindJSON(&telemetryData); err != nil {
		log.Printf("❌ Invalid JSON data: %v", err)
		c.JSON(http.StatusBadRequest, APIResponse{
			Status:  "error",
			Message: "Invalid JSON data format",
		})
		return
	}

	// Basic validation
	if telemetryData.DeviceID == "" {
		c.JSON(http.StatusBadRequest, APIResponse{
			Status:  "error",
			Message: "device_id is required",
		})
		return
	}

	// Set timestamp if not provided
	if telemetryData.Timestamp.IsZero() {
		telemetryData.Timestamp = time.Now()
	}

	// Convert to JSON for queue message
	messageData, err := json.Marshal(telemetryData)
	if err != nil {
		log.Printf("❌ Failed to marshal telemetry data: %v", err)
		c.JSON(http.StatusInternalServerError, APIResponse{
			Status:  "error",
			Message: "Failed to process telemetry data",
		})
		return
	}

	// Check if RabbitMQ is connected
	if !rabbitMQ.isConnected() {
		log.Printf("⚠️  RabbitMQ is not connected for device: %s", telemetryData.DeviceID)
		c.JSON(http.StatusServiceUnavailable, APIResponse{
			Status:  "error",
			Message: "Message queue temporarily unavailable, please try again",
		})
		return
	}

	// Publish to RabbitMQ queue
	if err := rabbitMQ.publishMessage(messageData); err != nil {
		log.Printf("❌ Failed to publish message to queue: %v", err)
		c.JSON(http.StatusInternalServerError, APIResponse{
			Status:  "error",
			Message: "Failed to queue telemetry data",
		})
		return
	}

	log.Printf("✅ Telemetry data received and queued from device: %s (Temp: %.1f°C, Moisture: %.1f%%)",
		telemetryData.DeviceID, telemetryData.Temperature, telemetryData.Moisture)

	// Return success response
	c.JSON(http.StatusOK, APIResponse{
		Status:  "success",
		Message: "Telemetry data received and queued for processing",
		Data: map[string]interface{}{
			"device_id":    telemetryData.DeviceID,
			"processed_at": time.Now(),
			"queue_status": "queued",
		},
	})
}

// TODO: Implement additional features:
// - API rate limiting to prevent abuse
// - Data validation rules (temperature ranges, moisture limits, etc.)
// - API authentication and authorization
// - Batch processing endpoint for multiple readings
// - WebSocket support for real-time data streaming
// - Metrics collection and monitoring endpoints
