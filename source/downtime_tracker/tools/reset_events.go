package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

func main() {
	var dbPathFlag string
	flag.StringVar(&dbPathFlag, "db", "", "override path to downtime_tracker.db")
	flag.Parse()

	// Determine database path
	dbPath := dbPathFlag
	if dbPath == "" {
		exePath, err := os.Executable()
		if err != nil {
			log.Fatal("Failed to get executable path:", err)
		}
		exeDir := filepath.Dir(exePath)
		dbPath = filepath.Join(exeDir, "..", "data", "downtime_tracker.db")

		// Try relative path for development
		if _, err := os.Stat(dbPath); os.IsNotExist(err) {
			dbPath = "../data/downtime_tracker.db"
		}
	}

	fmt.Printf("Opening database: %s\n", dbPath)

	// Open database
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatal("Failed to open database:", err)
	}
	defer db.Close()

	// Count existing events
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM downtime_events").Scan(&count)
	if err != nil {
		log.Fatal("Failed to count events:", err)
	}
	fmt.Printf("Found %d events in database\n", count)

	if count == 0 {
		fmt.Println("Database is already empty!")
		return
	}

	// Delete all events
	fmt.Println("Deleting all downtime events...")
	result, err := db.Exec("DELETE FROM downtime_events")
	if err != nil {
		log.Fatal("Failed to delete events:", err)
	}

	rowsAffected, _ := result.RowsAffected()
	fmt.Printf("✅ Successfully deleted %d events\n", rowsAffected)

	// Verify deletion
	err = db.QueryRow("SELECT COUNT(*) FROM downtime_events").Scan(&count)
	if err != nil {
		log.Fatal("Failed to verify deletion:", err)
	}
	fmt.Printf("Database now has %d events\n", count)

	// Show downtime_reasons are preserved
	var reasonCount int
	err = db.QueryRow("SELECT COUNT(*) FROM downtime_reasons").Scan(&reasonCount)
	if err != nil {
		log.Fatal("Failed to count reasons:", err)
	}
	fmt.Printf("✅ Downtime reasons preserved: %d categories/reasons remain\n", reasonCount)
}
