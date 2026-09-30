package config

import (
	"encoding/json"
	"os"
)

// Config holds all configuration for the downtime tracker service
type Config struct {
	// NATS Configuration
	NATSUrl   string `json:"nats_url"`   // NATS server URL
	NATSTopic string `json:"nats_topic"` // PLC data topic

	// Database Configuration
	DatabasePath   string `json:"database_path"`   // SQLite database file path (used when DatabaseDriver is "sqlite")
	DatabaseDriver string `json:"database_driver"` // "sqlite" (default) or "postgres"
	DatabaseDSN    string `json:"database_dsn"`    // PostgreSQL DSN, e.g. "host=10.109.10.8 port=5432 user=hmps password=xxx dbname=hmps_production sslmode=disable"

	// API Configuration
	APIPort int    `json:"api_port"` // REST API port
	APIHost string `json:"api_host"` // REST API host

	// Monitoring Configuration
	MinStoppageDuration   int `json:"min_stoppage_duration"`  // Minimum seconds to record (default: 30)
	HMIThresholdDuration  int `json:"hmi_threshold_duration"` // Minimum seconds requiring HMI reason (default: 600 = 10 min)
	AcknowledgmentTimeout int `json:"acknowledgment_timeout"` // Minutes before marking unacknowledged (default: 5)
	TagFlutterWindow      int `json:"tag_flutter_window"`     // Seconds to merge rapid on/off (default: 10)

	// Report Generation
	ReportGenerationTime string `json:"report_generation_time"` // Daily report time (HH:MM format, default: "07:05")

	// Monitored Equipment
	MonitoredTags []string `json:"monitored_tags"` // PLC tags to monitor (e.g., ["VP1_Stopped", "VP2_Stopped"])

	// Machine-aware mode
	DowntimeMode    string `json:"downtime_mode"`     // "pch01_hmi_assisted" | "hmps_auto_reason"
	MachineID       string `json:"machine_id"`        // Identifies the machine this instance monitors (e.g. "PCH01", "HMPS")
	HMPSFaultConfig string `json:"hmps_fault_config"` // Path to HMPS_category_mapping.csv (used in hmps_auto_reason mode)

	// Testing
	SnapshotTestIntervalMinutes int `json:"snapshot_test_interval_minutes"` // When > 0 fires logHMPSShiftSnapshot on this interval (minutes) for testing; 0 = production (shift-boundary only)
}

// DefaultConfig returns sensible default configuration
func DefaultConfig() *Config {
	return &Config{
		NATSUrl:               "nats://10.109.10.8:4222",
		NATSTopic:             "plc.PCH01",
		DatabasePath:          "./data/downtime_tracker.db",
		APIPort:               8083,
		APIHost:               "localhost",
		MinStoppageDuration:   30,  // 30 seconds minimum
		HMIThresholdDuration:  600, // 10 minutes = 600 seconds (HMI acknowledgment required)
		AcknowledgmentTimeout: 5,   // 5 minutes
		TagFlutterWindow:      10,  // 10 seconds
		ReportGenerationTime:  "07:05",
		MonitoredTags:         []string{"VP1_Stopped", "VP2_Stopped"},
		DowntimeMode:          "pch01_hmi_assisted",
		MachineID:             "PCH01",
		HMPSFaultConfig:       "../docs/current/HMPS/HMPS_category_mapping.csv",
	}
}

// LoadConfig loads configuration from JSON file, falls back to defaults if not found
func LoadConfig(filepath string) (*Config, error) {
	// Try to load from file
	data, err := os.ReadFile(filepath)
	if err != nil {
		// If file doesn't exist, return default config
		if os.IsNotExist(err) {
			return DefaultConfig(), nil
		}
		return nil, err
	}

	// Parse JSON
	config := &Config{}
	if err := json.Unmarshal(data, config); err != nil {
		return nil, err
	}

	return config, nil
}

// SaveConfig saves configuration to JSON file
func SaveConfig(config *Config, filepath string) error {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filepath, data, 0644)
}
