package main

import (
	"encoding/json"
	"flag"
	"log"
	"os"
	"time"
)

// Config holds the global application configuration
var Config AppConfig

// LoadConfig loads the configuration from a JSON file
func LoadConfig(configPath string) error {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(data, &Config); err != nil {
		return err
	}

	// Validate configuration
	if Config.Server.Port == 0 {
		Config.Server.Port = 9000
	}
	if Config.Server.RefreshIntervalMs == 0 {
		Config.Server.RefreshIntervalMs = 5000
	}
	if Config.Server.Timezone == "" {
		Config.Server.Timezone = "UTC"
	}

	// Validate timezone
	if _, err := time.LoadLocation(Config.Server.Timezone); err != nil {
		log.Printf("Warning: Invalid timezone %s, using UTC: %v", Config.Server.Timezone, err)
		Config.Server.Timezone = "UTC"
	}

	return nil
}

// GetMachine returns a machine by ID
func GetMachine(machineID string) *Machine {
	for i := range Config.Machines {
		if Config.Machines[i].ID == machineID {
			return &Config.Machines[i]
		}
	}
	return nil
}

// ParseFlags parses command-line flags and loads configuration
func ParseFlags() string {
	configPath := flag.String("config", "config/machines.json", "Path to configuration file")
	flag.Parse()

	if err := LoadConfig(*configPath); err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	log.Printf("Configuration loaded from %s", *configPath)
	log.Printf("Server port: %d", Config.Server.Port)
	log.Printf("Refresh interval: %dms", Config.Server.RefreshIntervalMs)
	log.Printf("Timezone: %s", Config.Server.Timezone)
	log.Printf("Machines configured: %d", len(Config.Machines))

	return *configPath
}
