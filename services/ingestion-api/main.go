package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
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

// RabbitMQConnection manages the RabbitMQ connection
type RabbitMQConnection struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	queue   amqp.Queue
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

	rabbitMQ, err := initRabbitMQ(rabbitmqURL, queueName)
	if err != nil {
		log.Fatalf("Failed to initialize RabbitMQ: %v", err)
	}
	defer rabbitMQ.close()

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
				"timestamp": time.Now(),
				"version":   "1.0.0",
				"service":   "ingestion-api",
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
	log.Printf("📡 Connected to RabbitMQ queue: %s", queueName)
	log.Printf("🌐 Endpoints available:")
	log.Printf("   POST /telemetry - Submit telemetry data")
	log.Printf("   GET  /health    - Health check")

	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// initRabbitMQ initializes the RabbitMQ connection and declares the queue
func initRabbitMQ(url, queueName string) (*RabbitMQConnection, error) {
	// Connect to RabbitMQ
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}

	// Create a channel
	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, err
	}

	// Declare the queue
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
		return nil, err
	}

	return &RabbitMQConnection{
		conn:    conn,
		channel: ch,
		queue:   queue,
	}, nil
}

// close closes the RabbitMQ connection
func (r *RabbitMQConnection) close() {
	if r.channel != nil {
		r.channel.Close()
	}
	if r.conn != nil {
		r.conn.Close()
	}
}

// publishMessage publishes a message to the RabbitMQ queue
func (r *RabbitMQConnection) publishMessage(data []byte) error {
	return r.channel.Publish(
		"",           // exchange
		r.queue.Name, // routing key (queue name)
		false,        // mandatory
		false,        // immediate
		amqp.Publishing{
			ContentType:  "application/json",
			Body:         data,
			DeliveryMode: amqp.Persistent, // Make message persistent
			Timestamp:    time.Now(),
		},
	)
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
