package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "modernc.org/sqlite"
)

func main() {
	db, err := sql.Open("sqlite", "production.db")
	if err != nil {
		log.Fatal("Failed to open database:", err)
	}
	defer db.Close()

	fmt.Println("🔍 Latest Production Data:")
	fmt.Println("====================================================")

	// Check current_production table
	rows, err := db.Query(`
		SELECT id, timestamp, shift_day, vp1_running, vp2_running, 
		       vp1_total_pouches, vp2_total_pouches, vp1_running_time, vp2_running_time,
		       vp1_stopped_time, vp2_stopped_time 
		FROM current_production 
		ORDER BY id DESC LIMIT 5
	`)
	if err != nil {
		log.Fatal("Failed to query current_production:", err)
	}
	defer rows.Close()

	fmt.Println("📊 Current Production Records:")
	for rows.Next() {
		var id int
		var timestamp string
		var shiftDay int
		var vp1Running, vp2Running bool
		var vp1Pouches, vp2Pouches int
		var vp1RunTime, vp2RunTime, vp1StopTime, vp2StopTime float64

		err := rows.Scan(&id, &timestamp, &shiftDay, &vp1Running, &vp2Running,
			&vp1Pouches, &vp2Pouches, &vp1RunTime, &vp2RunTime, &vp1StopTime, &vp2StopTime)
		if err != nil {
			log.Fatal("Failed to scan row:", err)
		}

		fmt.Printf("ID %d: %s | Shift %d | VP1: %v (%d pouches, %.0fs run/%.0fs stop) | VP2: %v (%d pouches, %.0fs run/%.0fs stop)\n",
			id, timestamp, shiftDay, vp1Running, vp1Pouches, vp1RunTime, vp1StopTime,
			vp2Running, vp2Pouches, vp2RunTime, vp2StopTime)
	}

	// Check production_days table
	fmt.Println("\n📅 Production Days:")
	rows2, err := db.Query(`
		SELECT id, date, shift_day, total_pouches_vp1, total_pouches_vp2,
		       total_running_time_vp1, total_running_time_vp2,
		       total_stopped_time_vp1, total_stopped_time_vp2
		FROM production_days 
		ORDER BY id DESC LIMIT 3
	`)
	if err != nil {
		log.Fatal("Failed to query production_days:", err)
	}
	defer rows2.Close()

	for rows2.Next() {
		var id int
		var date string
		var shiftDay int
		var pouches1, pouches2 int
		var runTime1, runTime2, stopTime1, stopTime2 float64

		err := rows2.Scan(&id, &date, &shiftDay, &pouches1, &pouches2,
			&runTime1, &runTime2, &stopTime1, &stopTime2)
		if err != nil {
			log.Fatal("Failed to scan production_days row:", err)
		}

		fmt.Printf("Day ID %d: %s | Shift %d | VP1: %d pouches (%.0fs run/%.0fs stop) | VP2: %d pouches (%.0fs run/%.0fs stop)\n",
			id, date, shiftDay, pouches1, runTime1, stopTime1, pouches2, runTime2, stopTime2)
	}

	// Count total records
	var currentCount, dayCount int
	db.QueryRow("SELECT COUNT(*) FROM current_production").Scan(&currentCount)
	db.QueryRow("SELECT COUNT(*) FROM production_days").Scan(&dayCount)

	fmt.Printf("\n📈 Database Summary: %d current records, %d daily records\n", currentCount, dayCount)
}
