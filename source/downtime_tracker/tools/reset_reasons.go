package main

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

func main() {
	dbPath := "./data/downtime_tracker.db"

	log.Println("Opening database:", dbPath)
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	// Delete all old reasons
	log.Println("Deleting old downtime reasons...")
	result, err := db.Exec("DELETE FROM downtime_reasons")
	if err != nil {
		log.Fatalf("Failed to delete old reasons: %v", err)
	}

	rowsDeleted, _ := result.RowsAffected()
	log.Printf("Deleted %d old reason records", rowsDeleted)

	// Verify deletion
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM downtime_reasons").Scan(&count)
	if err != nil {
		log.Fatalf("Failed to verify deletion: %v", err)
	}

	log.Printf("Remaining reasons in database: %d (should be 0)", count)
	log.Println("Database reset complete! Restart downtime_tracker to reload reasons from CSV.")
}
