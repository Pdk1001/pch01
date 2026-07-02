package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"

	_ "modernc.org/sqlite"
)

func main() {
	var dbPath string
	flag.StringVar(&dbPath, "db", "../data/downtime_tracker.db", "path to downtime_tracker.db")
	flag.Parse()

	fmt.Printf("Opening database: %s\n", dbPath)

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatal("Failed to open database:", err)
	}
	defer db.Close()

	// Check all events
	rows, err := db.Query(`
		SELECT id, equipment_name, stoppage_start_time, stoppage_end_time, duration_seconds, 
		       reason_category, reason_detail, operator_name, acknowledgment_source, status
		FROM downtime_events 
		ORDER BY id DESC 
		LIMIT 10
	`)
	if err != nil {
		log.Fatal("Failed to query events:", err)
	}
	defer rows.Close()

	fmt.Println("\n=== Last 10 Downtime Events ===")
	fmt.Println("ID | Equipment | Start Time | End Time | Duration | Category | Reason | Operator | Source | Status")
	fmt.Println("---|-----------|------------|----------|----------|----------|--------|----------|--------|-------")

	count := 0
	for rows.Next() {
		var id int
		var equipment, startTime string
		var endTime, category, reason, operator, source, status sql.NullString
		var duration sql.NullInt64

		err := rows.Scan(&id, &equipment, &startTime, &endTime, &duration,
			&category, &reason, &operator, &source, &status)
		if err != nil {
			log.Fatal("Failed to scan row:", err)
		}

		endTimeStr := "NULL"
		if endTime.Valid {
			endTimeStr = endTime.String
		}

		durationStr := "NULL"
		if duration.Valid {
			durationStr = fmt.Sprintf("%d", duration.Int64)
		}

		categoryStr := "-"
		if category.Valid {
			categoryStr = category.String
		}

		reasonStr := "-"
		if reason.Valid {
			reasonStr = reason.String
		}

		operatorStr := "-"
		if operator.Valid {
			operatorStr = operator.String
		}

		sourceStr := "-"
		if source.Valid {
			sourceStr = source.String
		}

		statusStr := "-"
		if status.Valid {
			statusStr = status.String
		}

		fmt.Printf("%d | %s | %s | %s | %s | %s | %s | %s | %s | %s\n",
			id, equipment, startTime, endTimeStr, durationStr,
			categoryStr, reasonStr, operatorStr, sourceStr, statusStr)
		count++
	}

	if count == 0 {
		fmt.Println("No events found in database")
	} else {
		fmt.Printf("\nTotal events found: %d\n", count)
	}

	// Check reasons table
	var reasonCount int
	err = db.QueryRow("SELECT COUNT(*) FROM downtime_reasons").Scan(&reasonCount)
	if err != nil {
		log.Fatal("Failed to count reasons:", err)
	}
	fmt.Printf("\nDowntime reasons in database: %d\n", reasonCount)
}
