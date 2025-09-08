package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/fatih/color"
	_ "github.com/lib/pq" // PostgreSQL driver
	"github.com/olekukonko/tablewriter"
)

// DatabaseStats holds various statistics about the telemetry data
type DatabaseStats struct {
	TotalRecords         int     `json:"total_records"`
	RecordsLast30Min     int     `json:"records_last_30min"`
	RecordsToday         int     `json:"records_today"`
	AvgTempToday         float64 `json:"avg_temp_today"`
	MaxTempToday         float64 `json:"max_temp_today"`
	MinTempToday         float64 `json:"min_temp_today"`
	AvgHumidityToday     float64 `json:"avg_humidity_today"`
	MaxHumidityToday     float64 `json:"max_humidity_today"`
	MinHumidityToday     float64 `json:"min_humidity_today"`
	AvgMoistureToday     float64 `json:"avg_moisture_today"`
	MaxMoistureToday     float64 `json:"max_moisture_today"`
	MinMoistureToday     float64 `json:"min_moisture_today"`
	AvgBatteryToday      float64 `json:"avg_battery_today"`
	MinBatteryToday      float64 `json:"min_battery_today"`
	UniqueDevicesCount   int     `json:"unique_devices_count"`
	MostActiveDevice     string  `json:"most_active_device"`
	MostActiveDeviceCount int    `json:"most_active_device_count"`
	MostCommonLocation   string  `json:"most_common_location"`
	LocationFrequency    int     `json:"location_frequency"`
}

// LocationStats represents location-based statistics
type LocationStats struct {
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	RecordCount int     `json:"record_count"`
	LocationStr string  `json:"location_str"`
}

// DeviceStats represents device-based statistics
type DeviceStats struct {
	DeviceID     string    `json:"device_id"`
	RecordCount  int       `json:"record_count"`
	AvgTemp      float64   `json:"avg_temp"`
	AvgMoisture  float64   `json:"avg_moisture"`
	AvgBattery   float64   `json:"avg_battery"`
	LastSeen     time.Time `json:"last_seen"`
}

// DatabaseAnalytics handles database connection and analytics queries
type DatabaseAnalytics struct {
	db *sql.DB
}

// NewDatabaseAnalytics creates a new analytics instance
func NewDatabaseAnalytics(connectionString string) (*DatabaseAnalytics, error) {
	db, err := sql.Open("postgres", connectionString)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Println("✅ Successfully connected to PostgreSQL database")
	return &DatabaseAnalytics{db: db}, nil
}

// Close closes the database connection
func (da *DatabaseAnalytics) Close() error {
	if da.db != nil {
		return da.db.Close()
	}
	return nil
}

// GetDatabaseStats retrieves comprehensive statistics from the database
func (da *DatabaseAnalytics) GetDatabaseStats() (*DatabaseStats, error) {
	stats := &DatabaseStats{}

	// Get total records
	err := da.db.QueryRow("SELECT COUNT(*) FROM telemetry_data").Scan(&stats.TotalRecords)
	if err != nil {
		return nil, fmt.Errorf("failed to get total records: %w", err)
	}

	// Get records from last 30 minutes
	err = da.db.QueryRow(`
		SELECT COUNT(*) FROM telemetry_data 
		WHERE timestamp >= NOW() - INTERVAL '30 minutes'
	`).Scan(&stats.RecordsLast30Min)
	if err != nil {
		return nil, fmt.Errorf("failed to get records from last 30 minutes: %w", err)
	}

	// Get records from today
	err = da.db.QueryRow(`
		SELECT COUNT(*) FROM telemetry_data 
		WHERE DATE(timestamp) = CURRENT_DATE
	`).Scan(&stats.RecordsToday)
	if err != nil {
		return nil, fmt.Errorf("failed to get today's records: %w", err)
	}

	// Get temperature statistics for today
	err = da.db.QueryRow(`
		SELECT 
			COALESCE(AVG(temperature), 0) as avg_temp,
			COALESCE(MAX(temperature), 0) as max_temp,
			COALESCE(MIN(temperature), 0) as min_temp
		FROM telemetry_data 
		WHERE DATE(timestamp) = CURRENT_DATE
	`).Scan(&stats.AvgTempToday, &stats.MaxTempToday, &stats.MinTempToday)
	if err != nil {
		return nil, fmt.Errorf("failed to get temperature stats: %w", err)
	}

	// Get humidity statistics for today (handling NULL values)
	err = da.db.QueryRow(`
		SELECT 
			COALESCE(AVG(humidity), 0) as avg_humidity,
			COALESCE(MAX(humidity), 0) as max_humidity,
			COALESCE(MIN(humidity), 0) as min_humidity
		FROM telemetry_data 
		WHERE DATE(timestamp) = CURRENT_DATE AND humidity IS NOT NULL
	`).Scan(&stats.AvgHumidityToday, &stats.MaxHumidityToday, &stats.MinHumidityToday)
	if err != nil {
		return nil, fmt.Errorf("failed to get humidity stats: %w", err)
	}

	// Get moisture statistics for today
	err = da.db.QueryRow(`
		SELECT 
			COALESCE(AVG(moisture), 0) as avg_moisture,
			COALESCE(MAX(moisture), 0) as max_moisture,
			COALESCE(MIN(moisture), 0) as min_moisture
		FROM telemetry_data 
		WHERE DATE(timestamp) = CURRENT_DATE
	`).Scan(&stats.AvgMoistureToday, &stats.MaxMoistureToday, &stats.MinMoistureToday)
	if err != nil {
		return nil, fmt.Errorf("failed to get moisture stats: %w", err)
	}

	// Get battery statistics for today (handling NULL values)
	err = da.db.QueryRow(`
		SELECT 
			COALESCE(AVG(battery_level), 0) as avg_battery,
			COALESCE(MIN(battery_level), 0) as min_battery
		FROM telemetry_data 
		WHERE DATE(timestamp) = CURRENT_DATE AND battery_level IS NOT NULL
	`).Scan(&stats.AvgBatteryToday, &stats.MinBatteryToday)
	if err != nil {
		return nil, fmt.Errorf("failed to get battery stats: %w", err)
	}

	// Get unique devices count
	err = da.db.QueryRow("SELECT COUNT(DISTINCT device_id) FROM telemetry_data").Scan(&stats.UniqueDevicesCount)
	if err != nil {
		return nil, fmt.Errorf("failed to get unique devices count: %w", err)
	}

	// Get most active device
	err = da.db.QueryRow(`
		SELECT device_id, COUNT(*) as record_count 
		FROM telemetry_data 
		GROUP BY device_id 
		ORDER BY record_count DESC 
		LIMIT 1
	`).Scan(&stats.MostActiveDevice, &stats.MostActiveDeviceCount)
	if err != nil {
		return nil, fmt.Errorf("failed to get most active device: %w", err)
	}

	// Get most common location (handling NULL coordinates)
	var lat, lng float64
	err = da.db.QueryRow(`
		SELECT 
			ROUND(latitude::numeric, 4) as lat, 
			ROUND(longitude::numeric, 4) as lng, 
			COUNT(*) as freq 
		FROM telemetry_data 
		WHERE latitude IS NOT NULL AND longitude IS NOT NULL 
		GROUP BY ROUND(latitude::numeric, 4), ROUND(longitude::numeric, 4) 
		ORDER BY freq DESC 
		LIMIT 1
	`).Scan(&lat, &lng, &stats.LocationFrequency)
	if err != nil {
		// If no location data exists, set default values
		stats.MostCommonLocation = "No location data"
		stats.LocationFrequency = 0
	} else {
		stats.MostCommonLocation = fmt.Sprintf("%.4f, %.4f", lat, lng)
	}

	return stats, nil
}

// GetDeviceStats retrieves per-device statistics
func (da *DatabaseAnalytics) GetDeviceStats() ([]DeviceStats, error) {
	query := `
		SELECT 
			device_id,
			COUNT(*) as record_count,
			ROUND(AVG(temperature)::numeric, 2) as avg_temp,
			ROUND(AVG(moisture)::numeric, 2) as avg_moisture,
			ROUND(AVG(COALESCE(battery_level, 0))::numeric, 2) as avg_battery,
			MAX(timestamp) as last_seen
		FROM telemetry_data 
		GROUP BY device_id 
		ORDER BY record_count DESC
	`

	rows, err := da.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query device stats: %w", err)
	}
	defer rows.Close()

	var deviceStats []DeviceStats
	for rows.Next() {
		var stat DeviceStats
		err := rows.Scan(
			&stat.DeviceID,
			&stat.RecordCount,
			&stat.AvgTemp,
			&stat.AvgMoisture,
			&stat.AvgBattery,
			&stat.LastSeen,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan device stats: %w", err)
		}
		deviceStats = append(deviceStats, stat)
	}

	return deviceStats, nil
}

// GetLocationStats retrieves location-based statistics
func (da *DatabaseAnalytics) GetLocationStats() ([]LocationStats, error) {
	query := `
		SELECT 
			ROUND(latitude::numeric, 4) as lat,
			ROUND(longitude::numeric, 4) as lng,
			COUNT(*) as record_count
		FROM telemetry_data 
		WHERE latitude IS NOT NULL AND longitude IS NOT NULL 
		GROUP BY ROUND(latitude::numeric, 4), ROUND(longitude::numeric, 4) 
		ORDER BY record_count DESC
		LIMIT 10
	`

	rows, err := da.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query location stats: %w", err)
	}
	defer rows.Close()

	var locationStats []LocationStats
	for rows.Next() {
		var stat LocationStats
		err := rows.Scan(
			&stat.Latitude,
			&stat.Longitude,
			&stat.RecordCount,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan location stats: %w", err)
		}
		stat.LocationStr = fmt.Sprintf("%.4f, %.4f", stat.Latitude, stat.Longitude)
		locationStats = append(locationStats, stat)
	}

	return locationStats, nil
}

// displayHeader prints a colorful header
func displayHeader() {
	green := color.New(color.FgGreen, color.Bold)
	blue := color.New(color.FgBlue, color.Bold)
	yellow := color.New(color.FgYellow)

	green.Println("📊 Farm Telemetry Database Analytics")
	blue.Println("═══════════════════════════════════════════════════════════════")
	yellow.Printf("📈 Statistical analysis of telemetry data | Generated: %s\n", 
		time.Now().Format("2006-01-02 15:04:05"))
	blue.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println()
}

// displayOverallStats shows general database statistics
func displayOverallStats(stats *DatabaseStats) {
	color.New(color.FgCyan, color.Bold).Println("📋 Overall Database Statistics")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	
	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"Metric", "Value"})
	table.SetBorder(true)
	table.SetRowSeparator("-")
	table.SetHeaderColor(
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgCyanColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgCyanColor},
	)

	table.Append([]string{"Total Records", fmt.Sprintf("%d", stats.TotalRecords)})
	table.Append([]string{"Records (Last 30 min)", fmt.Sprintf("%d", stats.RecordsLast30Min)})
	table.Append([]string{"Records Today", fmt.Sprintf("%d", stats.RecordsToday)})
	table.Append([]string{"Unique Devices", fmt.Sprintf("%d", stats.UniqueDevicesCount)})
	table.Append([]string{"Most Active Device", fmt.Sprintf("%s (%d records)", stats.MostActiveDevice, stats.MostActiveDeviceCount)})
	table.Append([]string{"Most Common Location", fmt.Sprintf("%s (%d records)", stats.MostCommonLocation, stats.LocationFrequency)})

	table.Render()
	fmt.Println()
}

// displaySensorStats shows sensor measurement statistics
func displaySensorStats(stats *DatabaseStats) {
	color.New(color.FgCyan, color.Bold).Println("🌡️ Today's Sensor Statistics")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	
	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"Sensor Type", "Average", "Maximum", "Minimum", "Unit"})
	table.SetBorder(true)
	table.SetRowSeparator("-")
	table.SetHeaderColor(
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgCyanColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgCyanColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgCyanColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgCyanColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgCyanColor},
	)

	table.Append([]string{"Temperature", fmt.Sprintf("%.2f", stats.AvgTempToday), 
		fmt.Sprintf("%.2f", stats.MaxTempToday), fmt.Sprintf("%.2f", stats.MinTempToday), "°C"})
	table.Append([]string{"Humidity", fmt.Sprintf("%.2f", stats.AvgHumidityToday), 
		fmt.Sprintf("%.2f", stats.MaxHumidityToday), fmt.Sprintf("%.2f", stats.MinHumidityToday), "%"})
	table.Append([]string{"Soil Moisture", fmt.Sprintf("%.2f", stats.AvgMoistureToday), 
		fmt.Sprintf("%.2f", stats.MaxMoistureToday), fmt.Sprintf("%.2f", stats.MinMoistureToday), "%"})
	table.Append([]string{"Battery Level", fmt.Sprintf("%.2f", stats.AvgBatteryToday), 
		"-", fmt.Sprintf("%.2f", stats.MinBatteryToday), "%"})

	table.Render()
	fmt.Println()
}

// displayDeviceStats shows per-device statistics
func displayDeviceStats(deviceStats []DeviceStats) {
	color.New(color.FgCyan, color.Bold).Println("📱 Device Performance Statistics")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	
	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"Device ID", "Records", "Avg Temp (°C)", "Avg Moisture (%)", "Avg Battery (%)", "Last Seen"})
	table.SetBorder(true)
	table.SetRowSeparator("-")
	table.SetHeaderColor(
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgCyanColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgCyanColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgCyanColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgCyanColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgCyanColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgCyanColor},
	)

	for _, device := range deviceStats {
		table.Append([]string{
			device.DeviceID,
			fmt.Sprintf("%d", device.RecordCount),
			fmt.Sprintf("%.2f", device.AvgTemp),
			fmt.Sprintf("%.2f", device.AvgMoisture),
			fmt.Sprintf("%.2f", device.AvgBattery),
			device.LastSeen.Format("15:04:05"),
		})
	}

	table.Render()
	fmt.Println()
}

// displayLocationStats shows location-based statistics
func displayLocationStats(locationStats []LocationStats) {
	if len(locationStats) == 0 {
		color.Yellow("📍 No location data available\n\n")
		return
	}

	color.New(color.FgCyan, color.Bold).Println("📍 Top Locations by Activity")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	
	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"Rank", "Coordinates", "Record Count", "Activity %"})
	table.SetBorder(true)
	table.SetRowSeparator("-")
	table.SetHeaderColor(
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgCyanColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgCyanColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgCyanColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgCyanColor},
	)

	totalRecords := 0
	for _, loc := range locationStats {
		totalRecords += loc.RecordCount
	}

	for i, location := range locationStats {
		percentage := float64(location.RecordCount) / float64(totalRecords) * 100
		table.Append([]string{
			fmt.Sprintf("#%d", i+1),
			location.LocationStr,
			fmt.Sprintf("%d", location.RecordCount),
			fmt.Sprintf("%.1f%%", percentage),
		})
	}

	table.Render()
	fmt.Println()
}

func main() {
	// Get database connection string from environment variable
	connectionString := os.Getenv("POSTGRES_URL")
	if connectionString == "" {
		log.Fatal("❌ POSTGRES_URL environment variable is required")
	}

	// Create analytics instance
	analytics, err := NewDatabaseAnalytics(connectionString)
	if err != nil {
		log.Fatalf("❌ Failed to create database analytics: %v", err)
	}
	defer analytics.Close()

	// Display header
	displayHeader()

	// Get and display overall statistics
	color.Yellow("🔍 Analyzing database statistics...")
	stats, err := analytics.GetDatabaseStats()
	if err != nil {
		log.Fatalf("❌ Failed to get database statistics: %v", err)
	}
	displayOverallStats(stats)

	// Get and display sensor statistics
	displaySensorStats(stats)

	// Get and display device statistics
	deviceStats, err := analytics.GetDeviceStats()
	if err != nil {
		log.Fatalf("❌ Failed to get device statistics: %v", err)
	}
	displayDeviceStats(deviceStats)

	// Get and display location statistics
	locationStats, err := analytics.GetLocationStats()
	if err != nil {
		log.Printf("⚠️ Warning: Failed to get location statistics: %v", err)
	} else {
		displayLocationStats(locationStats)
	}

	color.Green("✅ Database analysis complete!")
}
