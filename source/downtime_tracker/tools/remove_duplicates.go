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

	// Find duplicate events (same equipment, start time within same second)
	query := `
		SELECT 
			equipment_name,
			MIN(stoppage_start_time) as start_time,
			COUNT(*) as count,
			GROUP_CONCAT(id ORDER BY id) as ids
		FROM downtime_events
		GROUP BY equipment_name, SUBSTR(stoppage_start_time, 1, 19)
		HAVING COUNT(*) > 1
		ORDER BY start_time DESC
		LIMIT 100
	`

	rows, err := db.Query(query)
	if err != nil {
		log.Fatal("Failed to query duplicates:", err)
	}
	defer rows.Close()

	type DuplicateGroup struct {
		Equipment string
		StartTime string
		Count     int
		IDs       string
	}

	var duplicates []DuplicateGroup

	fmt.Println("\n=== Duplicate Events Found (Same Equipment + Start Time) ===")
	fmt.Println("Equipment | Start Time | Count | IDs")
	fmt.Println("----------|------------|-------|-----")

	for rows.Next() {
		var dup DuplicateGroup
		err := rows.Scan(&dup.Equipment, &dup.StartTime, &dup.Count, &dup.IDs)
		if err != nil {
			log.Fatal("Failed to scan row:", err)
		}

		fmt.Printf("%s | %s | %d | %s\n",
			dup.Equipment, dup.StartTime, dup.Count, dup.IDs)

		duplicates = append(duplicates, dup)
	}

	if len(duplicates) == 0 {
		fmt.Println("\n✅ No duplicates found!")
		return
	}

	fmt.Printf("\n\nFound %d groups of duplicates\n", len(duplicates))
	fmt.Println("\nDeleting duplicate entries (keeping the first ID from each group)...")

	deleteCount := 0

	// For each duplicate group, delete all but the first (lowest) ID
	for _, dup := range duplicates {
		// Get all IDs for this group (same equipment and same second)
		idsQuery := `
			SELECT id 
			FROM downtime_events
			WHERE equipment_name = ? 
			  AND SUBSTR(stoppage_start_time, 1, 19) = SUBSTR(?, 1, 19)
			ORDER BY id ASC
		`

		idRows, err := db.Query(idsQuery, dup.Equipment, dup.StartTime)
		if err != nil {
			fmt.Printf("❌ Failed to get IDs for %s at %s: %v\n", dup.Equipment, dup.StartTime, err)
			continue
		}

		var ids []int64
		for idRows.Next() {
			var id int64
			if err := idRows.Scan(&id); err != nil {
				fmt.Printf("❌ Failed to scan ID: %v\n", err)
				continue
			}
			ids = append(ids, id)
		}
		idRows.Close()

		// Keep first ID, delete the rest
		if len(ids) > 1 {
			for _, idToDelete := range ids[1:] {
				_, err := db.Exec("DELETE FROM downtime_events WHERE id = ?", idToDelete)
				if err != nil {
					fmt.Printf("❌ Failed to delete event %d: %v\n", idToDelete, err)
				} else {
					fmt.Printf("✅ Deleted duplicate event ID %d (%s at %s)\n", 
						idToDelete, dup.Equipment, dup.StartTime)
					deleteCount++
				}
			}
		}
	}

	fmt.Printf("\n✅ Successfully deleted %d duplicate events\n", deleteCount)
	fmt.Println("\nRefresh your dashboard to see the cleaned data!")
}
