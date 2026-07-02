package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"downtime_tracker/api"
	"downtime_tracker/config"
	"downtime_tracker/database"
	"downtime_tracker/monitor"
)

const version = "1.0.0"

func main() {
	log.Printf("Starting Downtime Tracker Service v%s", version)

	configPath := flag.String("config", "./config.json", "Path to configuration file")
	flag.Parse()

	// Load configuration
	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		log.Printf("Warning: Failed to load config, using defaults: %v", err)
		cfg = config.DefaultConfig()
	}

	log.Printf("Configuration loaded from %s: NATS=%s, Topic=%s, DB=%s, API Port=%d, Mode=%s, Machine=%s",
		*configPath, cfg.NATSUrl, cfg.NATSTopic, cfg.DatabasePath, cfg.APIPort, cfg.DowntimeMode, cfg.MachineID)

	// Initialize database
	driver := cfg.DatabaseDriver
	dsn := cfg.DatabaseDSN
	if driver == "" || driver == "sqlite" {
		driver = "sqlite"
		dsn = cfg.DatabasePath
	}
	log.Printf("Database driver: %s", driver)
	db, err := database.NewDatabase(driver, dsn)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Pre-populate downtime reasons if table is empty
	if err := populateDowntimeReasons(db); err != nil {
		log.Printf("Warning: Failed to populate downtime reasons: %v", err)
	}

	// Verify reasons loaded
	reasons, err := db.GetAllReasons()
	if err != nil {
		log.Printf("Warning: Failed to retrieve reasons: %v", err)
	} else {
		totalReasons := 0
		for category, rs := range reasons {
			totalReasons += len(rs)
			log.Printf("  Category '%s': %d reasons", category, len(rs))
		}
		log.Printf("Loaded %d downtime reasons across %d categories", totalReasons, len(reasons))
	}

	log.Println("Downtime Tracker Service initialized successfully")

	// Start REST API server (Phase 3)
	log.Println("Starting REST API server...")
	apiServer := api.NewAPIServer(db, cfg.APIPort)

	go func() {
		if err := apiServer.Start(); err != nil {
			log.Printf("API server error: %v", err)
		}
	}()

	log.Printf("✅ Phase 3 (REST API) Active - API available on port %d", cfg.APIPort)

	// Start stoppage monitoring (Phase 2)
	log.Println("Starting stoppage monitor...")
	stoppageMonitor, err := monitor.NewStoppageMonitor(cfg, db)
	if err != nil {
		log.Fatalf("Failed to create stoppage monitor: %v", err)
	}

	if err := stoppageMonitor.Start(); err != nil {
		log.Fatalf("Failed to start stoppage monitor: %v", err)
	}

	log.Println("✅ Phase 2 (Tag Monitoring) Active - Watching VP1_Stopped and VP2_Stopped")
	log.Println("Press Ctrl+C to stop")

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down Downtime Tracker Service...")
	apiServer.Stop()
	stoppageMonitor.Stop()
}

// populateDowntimeReasons loads reasons from CSV file into database
func populateDowntimeReasons(db *database.Database) error {
	// Check if reasons already exist
	reasons, err := db.GetAllReasons()
	if err != nil {
		return fmt.Errorf("failed to check existing reasons: %w", err)
	}

	if len(reasons) > 0 {
		log.Println("Downtime reasons already populated, skipping")
		return nil
	}

	log.Println("Populating downtime reasons from CSV...")

	// Open CSV file
	file, err := os.Open("./data/downtime_reasons.csv")
	if err != nil {
		return fmt.Errorf("failed to open reasons CSV: %w", err)
	}
	defer file.Close()

	// Parse CSV
	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return fmt.Errorf("failed to read CSV: %w", err)
	}

	// Skip header row, insert data
	count := 0
	for i, record := range records {
		if i == 0 {
			continue // Skip header
		}

		if len(record) < 5 {
			log.Printf("Warning: Skipping invalid CSV row %d (expected 5 columns, got %d)", i, len(record))
			continue
		}

		category := record[0]
		reason := record[1]
		description := record[2]
		displayOrder, _ := strconv.Atoi(record[3])
		reasonCode, _ := strconv.Atoi(record[4])

		if err := db.InsertReason(category, reason, description, displayOrder, reasonCode); err != nil {
			log.Printf("Warning: Failed to insert reason '%s - %s': %v", category, reason, err)
			continue
		}

		count++
	}

	log.Printf("Successfully populated %d downtime reasons", count)
	return nil
}
