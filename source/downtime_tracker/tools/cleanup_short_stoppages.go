package main

import (
	"fmt"
	"log"

	"downtime_tracker/database"
)

func main() {
	// Open database
	db, err := database.NewDatabase("./data/downtime_tracker.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// First, show count of short stoppages (< 30 seconds)
	var shortCount int
	err = db.DB.QueryRow("SELECT COUNT(*) FROM downtime_events WHERE duration_seconds > 0 AND duration_seconds < 30").Scan(&shortCount)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Found %d short stoppages (< 30 seconds)\n", shortCount)

	if shortCount > 0 {
		// Show details
		rows, err := db.DB.Query(`
			SELECT id, equipment_name, duration_seconds, status, acknowledged 
			FROM downtime_events 
			WHERE duration_seconds > 0 AND duration_seconds < 30
			ORDER BY id
		`)
		if err != nil {
			log.Fatal(err)
		}

		fmt.Println("\nShort stoppages to be deleted:")
		fmt.Println("ID\tEquipment\tDuration(s)\tStatus\t\tAcknowledged")
		fmt.Println("-------------------------------------------------------------------")

		var deleteIDs []int64
		for rows.Next() {
			var id int64
			var equipment, status string
			var duration, acknowledged int
			err = rows.Scan(&id, &equipment, &duration, &status, &acknowledged)
			if err != nil {
				log.Fatal(err)
			}
			fmt.Printf("%d\t%s\t\t%d\t\t%s\t\t%v\n", id, equipment, duration, status, acknowledged == 1)
			deleteIDs = append(deleteIDs, id)
		}
		rows.Close()

		// Delete short stoppages
		result, err := db.DB.Exec("DELETE FROM downtime_events WHERE duration_seconds > 0 AND duration_seconds < 30")
		if err != nil {
			log.Fatal(err)
		}

		rowsAffected, _ := result.RowsAffected()
		fmt.Printf("\n✅ Deleted %d short stoppages from database\n", rowsAffected)
	} else {
		fmt.Println("✅ No short stoppages found - database is clean!")
	}

	// Show remaining events count
	var totalCount int
	err = db.DB.QueryRow("SELECT COUNT(*) FROM downtime_events").Scan(&totalCount)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("\nRemaining events in database: %d\n", totalCount)
}
