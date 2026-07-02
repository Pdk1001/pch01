package main

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

func main() {
	dbPath := "./data/downtime_tracker.db"

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	log.Println("Querying downtime events...")
	log.Println()

	// Query all events with HMI acknowledgment
	query := `
		SELECT id, equipment_name, stoppage_start_time, stoppage_end_time,
		       duration_seconds, reason_category, reason_detail, 
		       operator_name, acknowledgment_source, status
		FROM downtime_events
		WHERE acknowledgment_source = 'hmi'
		ORDER BY id DESC
		LIMIT 5
	`

	rows, err := db.Query(query)
	if err != nil {
		log.Fatalf("Query failed: %v", err)
	}
	defer rows.Close()

	count := 0
	log.Println("═══════════════════════════════════════════════════════════")
	log.Println("HMI-ACKNOWLEDGED EVENTS:")
	log.Println("═══════════════════════════════════════════════════════════")

	for rows.Next() {
		var id int64
		var equipment, startTime, category, reason, operator, source, status string
		var endTime sql.NullString
		var duration sql.NullInt64

		err := rows.Scan(&id, &equipment, &startTime, &endTime, &duration,
			&category, &reason, &operator, &source, &status)
		if err != nil {
			log.Printf("Error scanning row: %v", err)
			continue
		}

		count++
		log.Println()
		log.Printf("Event ID: %d", id)
		log.Printf("  Equipment: %s", equipment)
		log.Printf("  Start: %s", startTime)
		if endTime.Valid {
			log.Printf("  End: %s", endTime.String)
		} else {
			log.Printf("  End: (still open)")
		}
		if duration.Valid {
			log.Printf("  Duration: %d seconds", duration.Int64)
		}
		log.Printf("  Category: %s", category)
		log.Printf("  Reason: %s", reason)
		log.Printf("  Operator: %s", operator)
		log.Printf("  Source: %s ← HMI!", source)
		log.Printf("  Status: %s", status)
	}

	log.Println()
	log.Println("═══════════════════════════════════════════════════════════")
	if count == 0 {
		log.Println("❌ NO HMI-ACKNOWLEDGED EVENTS FOUND")
		log.Println()
		log.Println("Possible reasons:")
		log.Println("  1. Test stoppage duration was < 30 seconds (minimum threshold)")
		log.Println("  2. Backend didn't detect acknowledgment flag")
		log.Println("  3. Category/reason codes not mapped correctly")
	} else {
		log.Printf("✅ FOUND %d HMI-acknowledged events", count)
	}
	log.Println("═══════════════════════════════════════════════════════════")
}
