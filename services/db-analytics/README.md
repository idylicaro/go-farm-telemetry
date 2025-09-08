# Database Analytics Service

A powerful command-line tool for generating comprehensive statistical reports from farm telemetry data stored in PostgreSQL with TimescaleDB. This service provides on-demand analytics without requiring persistent execution.

## 🎯 Purpose

The Database Analytics Service is designed for point-in-time analysis of telemetry data. Unlike the CLI Visualizer that shows real-time data streams, this tool generates comprehensive statistical reports including:

- **Data Volume Statistics**: Total records, recent activity (last 30 minutes), daily summaries
- **Sensor Performance**: Temperature, humidity, moisture, and battery level statistics
- **Device Analytics**: Per-device performance metrics and activity patterns  
- **Location Intelligence**: Most active geographic locations and spatial distribution
- **Trend Analysis**: Daily averages, minimums, maximums for all sensor types

## 🚀 Key Features

- **On-Demand Execution**: Runs once and exits, perfect for scheduled reports or manual analysis
- **Comprehensive Statistics**: Covers all aspects of telemetry data with detailed breakdowns
- **Beautiful Reports**: Color-coded tables and formatted output for easy reading
- **Flexible Timeframes**: Analyzes data from last 30 minutes, today, and historical totals
- **Location Awareness**: Geographic analysis with coordinate clustering
- **Device Performance**: Individual device statistics including battery monitoring
- **Lightweight**: Native Go binary with minimal dependencies

## 📊 Sample Output

```
📊 Farm Telemetry Database Analytics
═══════════════════════════════════════════════════════════════
📈 Statistical analysis of telemetry data | Generated: 2025-09-08 20:15:30
═══════════════════════════════════════════════════════════════

📋 Overall Database Statistics
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
| METRIC                | VALUE                    |
|-----------------------|--------------------------|
| Total Records         | 2,847                    |
| Records (Last 30 min) | 45                       |
| Records Today         | 1,230                    |
| Unique Devices        | 5                        |
| Most Active Device    | SENSOR_001 (587 records)|
| Most Common Location  | -23.5505, -46.6333 (234)|

🌡️ Today's Sensor Statistics  
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
| SENSOR TYPE   | AVERAGE | MAXIMUM | MINIMUM | UNIT |
|---------------|---------|---------|---------|------|
| Temperature   | 22.45   | 26.80   | 18.10   | °C   |
| Humidity      | 74.23   | 89.50   | 65.20   | %    |
| Soil Moisture | 58.91   | 74.90   | 45.10   | %    |
| Battery Level | 84.67   | -       | 68.30   | %    |

📱 Device Performance Statistics
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
| DEVICE ID  | RECORDS | AVG TEMP | AVG MOISTURE | AVG BATTERY | LAST SEEN |
|------------|---------|----------|--------------|-------------|-----------|
| SENSOR_001 | 587     | 22.34    | 59.12        | 85.45       | 20:14:23  |
| SENSOR_002 | 583     | 22.67    | 58.89        | 84.12       | 20:14:21  |
| SENSOR_003 | 579     | 22.41    | 58.67        | 83.98       | 20:14:19  |

📍 Top Locations by Activity
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
| RANK | COORDINATES        | RECORD COUNT | ACTIVITY % |
|------|--------------------|--------------|------------|
| #1   | -23.5505, -46.6333 | 234         | 18.7%      |
| #2   | -23.5492, -46.6315 | 187         | 14.9%      |
| #3   | -23.5478, -46.6298 | 156         | 12.4%      |
```

## � Usage

### Quick Start with Make (Recommended)

From the project root directory:
```bash
# Generate comprehensive analytics report
make analytics
```

### Direct Execution

```bash
# Navigate to service directory
cd services/db-analytics

# Set environment variable and run
POSTGRES_URL="postgres://telemetry_user:telemetry_secret_2024@localhost:5432/farm_telemetry?sslmode=disable" go run main.go
```

### Alternative Make Commands

```bash
# Using the dedicated Go command
make go-run-analytics

# Using the development alias
make dev-analytics
```

## ⚙️ Configuration

### Required Environment Variables

| Variable | Description | Example |
|----------|-------------|---------|
| `POSTGRES_URL` | PostgreSQL connection string | `postgres://user:pass@host:5432/db?sslmode=disable` |

### Optional Configuration

The analytics tool currently uses hardcoded time windows (30 minutes, today) but can be easily extended to support configurable timeframes via environment variables.

## 📈 Analytics Categories

### 1. Volume Statistics
- **Total Records**: Complete dataset size
- **Recent Activity**: Records added in last 30 minutes  
- **Daily Volume**: Records created today
- **Device Count**: Number of unique sensors

### 2. Sensor Performance
- **Temperature**: Daily avg/min/max in Celsius
- **Humidity**: Air humidity percentages with statistics
- **Soil Moisture**: Ground moisture content analysis
- **Battery Levels**: Device power status monitoring

### 3. Device Analytics
- **Activity Ranking**: Most to least active sensors
- **Performance Metrics**: Per-device averages
- **Last Seen**: Most recent data timestamp per device
- **Health Monitoring**: Battery and connectivity status

### 4. Geographic Intelligence
- **Location Clustering**: Groups nearby coordinates
- **Activity Hotspots**: Most frequently used locations
- **Spatial Distribution**: Geographic spread analysis
- **Coverage Analysis**: Sensor deployment effectiveness

## 🔍 Use Cases

### Daily Operations
- **Morning Reports**: Run daily analytics to understand overnight activity
- **Performance Monitoring**: Check device health and sensor accuracy
- **Coverage Verification**: Ensure sensors are active across all locations

### Troubleshooting
- **Data Gaps**: Identify periods of low activity or missing devices
- **Battery Alerts**: Find devices with critically low battery levels
- **Location Issues**: Detect sensors that may have moved unexpectedly

### Planning & Optimization
- **Deployment Analysis**: Understand which locations generate most data
- **Resource Allocation**: Identify underperforming or over-active areas
- **Maintenance Scheduling**: Plan device maintenance based on usage patterns

## 🚀 Advanced Usage

### Scheduled Reports

Add to crontab for automated daily reports:
```bash
# Daily analytics at 7 AM
0 7 * * * cd /path/to/project && make analytics > /var/log/farm-analytics.log 2>&1
```

### CI/CD Integration

Include in deployment pipelines for data quality monitoring:
```yaml
- name: Database Health Check
  run: make analytics
  env:
    POSTGRES_URL: ${{ secrets.PRODUCTION_DB_URL }}
```

### Custom Time Windows

For future enhancements, the tool can be extended to support custom timeframes:
- Last hour, 6 hours, 24 hours analysis
- Week-over-week comparisons  
- Monthly trend reports
- Custom date range queries

## 🐛 Troubleshooting

### Common Issues

1. **Database Connection Failed**
   ```
   ❌ Failed to create database analytics: failed to ping database
   ```
   - Verify PostgreSQL is running: `make start-infra`
   - Check `POSTGRES_URL` environment variable matches your database configuration

2. **No Data Found**
   ```
   All statistics show 0 values
   ```
   - Ensure telemetry simulator is generating data: `make start`
   - Check database contains records: `make db-query`

3. **Location Data Missing**
   ```
   📍 No location data available
   ```
   - Normal if sensors don't have GPS coordinates
   - Check if `latitude`/`longitude` fields are populated in the database

### Debugging Commands

```bash
# Check database connectivity
make db-connect

# Verify data exists
make db-query

# Check recent activity directly with psql
psql "postgres://telemetry_user:telemetry_secret_2024@localhost:5432/farm_telemetry" -c "SELECT COUNT(*) FROM telemetry_data WHERE timestamp >= NOW() - INTERVAL '1 hour';"
```

## 🤝 Contributing

When extending this service:

1. **Maintain Performance**: Use efficient SQL queries with proper indexing
2. **Handle NULL Values**: Always use `COALESCE` for nullable database fields
3. **Error Handling**: Gracefully handle missing data scenarios
4. **Output Formatting**: Keep consistent table styling and color coding
5. **Documentation**: Update this README with new analytics features

## 📝 Future Enhancements

- **Export Formats**: JSON, CSV, PDF report generation
- **Alerting**: Email/webhook notifications for anomalies
- **Trending**: Historical comparisons and trend analysis
- **Filtering**: Device-specific or time-range specific reports
- **Visualization**: ASCII charts and graphs for trends
- **Configuration**: YAML-based configuration for custom reports
