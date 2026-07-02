package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "modernc.org/sqlite"
)

func main() {
	db, err := sql.Open("sqlite", "../data/downtime_tracker.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Check downtime events count
	var eventCount int
	err = db.QueryRow("SELECT COUNT(*) FROM downtime_events").Scan(&eventCount)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Total downtime events: %d\n", eventCount)

	// Check for any open events
	var openCount int
	err = db.QueryRow("SELECT COUNT(*) FROM downtime_events WHERE status = 'open'").Scan(&openCount)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Open events: %d\n", openCount)

	// Show recent events if any
	if eventCount > 0 {
		fmt.Println("\nRecent Events:")
		rows, err := db.Query(`
			SELECT id, equipment_name, stoppage_start_time, 
			       COALESCE(duration_seconds, 0) as duration, status 
			FROM downtime_events 
			ORDER BY id DESC 
			LIMIT 5
		`)
		if err != nil {
			log.Fatal(err)
		}
		defer rows.Close()

		for rows.Next() {
			var id int
			var equipment, startTime, status string
			var duration int
			err = rows.Scan(&id, &equipment, &startTime, &duration, &status)
			if err != nil {
				log.Fatal(err)
			}
			fmt.Printf("  #%d: %s at %s (duration: %ds, status: %s)\n",
				id, equipment, startTime, duration, status)
		}
	}
}
