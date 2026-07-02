package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "modernc.org/sqlite"
)

func main() {
	dbPath := "../data/downtime_tracker.db"

	fmt.Printf("Opening database: %s\n", dbPath)

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatal("Failed to open database:", err)
	}
	defer db.Close()

	// Find closed events without reasons and duration < 600 seconds (10 minutes)
	query := `
		SELECT id, equipment_name, stoppage_start_time, stoppage_end_time, duration_seconds
		FROM downtime_events
		WHERE status = 'closed'
		  AND duration_seconds < 600
		  AND (reason_category IS NULL OR reason_category = '' OR reason_category = '-')
		  AND acknowledged = 0
		ORDER BY id DESC
	`

	rows, err := db.Query(query)
	if err != nil {
		log.Fatal("Failed to query events:", err)
	}
	defer rows.Close()

	var eventsToUpdate []int64

	fmt.Println("\n=== Short Stoppages Without Reasons (< 10 minutes) ===")
	fmt.Println("ID | Equipment | Start Time | End Time | Duration (sec)")
	fmt.Println("---|-----------|------------|----------|---------------")

	for rows.Next() {
		var id int64
		var equipment, startTime string
		var endTime sql.NullString
		var duration sql.NullInt64

		err := rows.Scan(&id, &equipment, &startTime, &endTime, &duration)
		if err != nil {
			log.Fatal("Failed to scan row:", err)
		}

		endTimeStr := "NULL"
		if endTime.Valid {
			endTimeStr = endTime.String
		}

		durationSec := int64(0)
		if duration.Valid {
			durationSec = duration.Int64
		}

		fmt.Printf("%d | %s | %s | %s | %d\n",
			id, equipment, startTime, endTimeStr, durationSec)

		eventsToUpdate = append(eventsToUpdate, id)
	}

	if len(eventsToUpdate) == 0 {
		fmt.Println("\n✅ No events to update - all short stoppages already have reasons!")
		return
	}

	fmt.Printf("\n\nFound %d events to auto-close\n", len(eventsToUpdate))
	fmt.Println("\nUpdating events with auto-close reason...")

	// Update each event
	updateQuery := `
		UPDATE downtime_events
		SET reason_category = 'Short Stoppage',
		    reason_detail = 'Auto-closed (< 10 minutes)',
		    operator_name = 'System',
		    acknowledged = 1,
		    reason_entry_time = CURRENT_TIMESTAMP,
		    acknowledgment_source = 'auto',
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`

	successCount := 0
	for _, eventID := range eventsToUpdate {
		result, err := db.Exec(updateQuery, eventID)
		if err != nil {
			fmt.Printf("❌ Failed to update event %d: %v\n", eventID, err)
			continue
		}

		rowsAffected, _ := result.RowsAffected()
		if rowsAffected > 0 {
			successCount++
		}
	}

	fmt.Printf("\n✅ Successfully updated %d events\n", successCount)
	fmt.Println("\nThese events will no longer show as 'NEEDS REASON' on the dashboard.")
}
