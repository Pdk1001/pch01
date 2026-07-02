package main

import (
	"database/sql"
	"log"
	"math/rand"
	"time"

	_ "modernc.org/sqlite"
)

func main() {
	log.Println("Populating downtime tracker database with test data...")

	// Connect to database
	db, err := sql.Open("sqlite", "../data/downtime_tracker.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Clear existing downtime events (keep reasons)
	log.Println("Clearing existing downtime events...")
	_, err = db.Exec("DELETE FROM downtime_events")
	if err != nil {
		log.Printf("Warning: Failed to clear existing events: %v", err)
	}

	// Get available reasons
	reasons := getReasons(db)
	if len(reasons) == 0 {
		log.Fatal("No downtime reasons found in database. Run the main service first to populate reasons.")
	}

	log.Printf("Found %d downtime reasons in database", len(reasons))

	// Generate test data
	now := time.Now()
	eventsCreated := 0

	// Scenario 1: Current shift - 2 open stoppages (not acknowledged)
	log.Println("\n--- Creating current shift data ---")

	// VP1 stopped 15 minutes ago (still stopped)
	vp1StopTime := now.Add(-15 * time.Minute)
	createOpenStoppage(db, "VP1", vp1StopTime, getCurrentShiftInfo(vp1StopTime))
	eventsCreated++
	log.Printf("✓ Created open stoppage: VP1 stopped %d minutes ago", 15)

	// VP2 stopped 5 minutes ago (still stopped)
	vp2StopTime := now.Add(-5 * time.Minute)
	createOpenStoppage(db, "VP2", vp2StopTime, getCurrentShiftInfo(vp2StopTime))
	eventsCreated++
	log.Printf("✓ Created open stoppage: VP2 stopped %d minutes ago", 5)

	// Scenario 2: Earlier today - completed stoppages with reasons
	log.Println("\n--- Creating earlier today stoppages (with reasons) ---")

	// VP1 mechanical issue (acknowledged)
	startTime := now.Add(-4 * time.Hour)
	endTime := startTime.Add(8 * time.Minute)
	createCompletedStoppage(db, "VP1", startTime, endTime, reasons["Mechanical"][0], "John Smith", getCurrentShiftInfo(startTime))
	eventsCreated++
	log.Printf("✓ Created acknowledged stoppage: VP1 (Mechanical) 4 hours ago, 8 min duration")

	// VP2 material shortage (acknowledged)
	startTime = now.Add(-3 * time.Hour)
	endTime = startTime.Add(12 * time.Minute)
	createCompletedStoppage(db, "VP2", startTime, endTime, reasons["Material"][0], "Jane Doe", getCurrentShiftInfo(startTime))
	eventsCreated++
	log.Printf("✓ Created acknowledged stoppage: VP2 (Material) 3 hours ago, 12 min duration")

	// VP1 quality issue (acknowledged)
	startTime = now.Add(-2 * time.Hour)
	endTime = startTime.Add(5 * time.Minute)
	createCompletedStoppage(db, "VP1", startTime, endTime, reasons["Quality"][0], "John Smith", getCurrentShiftInfo(startTime))
	eventsCreated++
	log.Printf("✓ Created acknowledged stoppage: VP1 (Quality) 2 hours ago, 5 min duration")

	// Scenario 3: Earlier today - completed but NOT acknowledged
	log.Println("\n--- Creating unacknowledged completed stoppages ---")

	// VP2 stopped and restarted but no reason given
	startTime = now.Add(-1 * time.Hour)
	endTime = startTime.Add(3 * time.Minute)
	createUnacknowledgedStoppage(db, "VP2", startTime, endTime, getCurrentShiftInfo(startTime))
	eventsCreated++
	log.Printf("✓ Created unacknowledged stoppage: VP2 1 hour ago, 3 min duration (needs reason!)")

	// Scenario 4: Previous shift - multiple events
	log.Println("\n--- Creating previous shift data ---")

	// Generate 5-10 random events for previous shift
	numEvents := 5 + rand.Intn(6)

	for i := 0; i < numEvents; i++ {
		// Random time during previous shift
		hoursAgo := 12 + rand.Intn(12)
		startTime = now.Add(-time.Duration(hoursAgo) * time.Hour).Add(-time.Duration(rand.Intn(60)) * time.Minute)

		// Random duration (2-20 minutes)
		duration := 2 + rand.Intn(19)
		endTime = startTime.Add(time.Duration(duration) * time.Minute)

		// Random equipment
		equipment := "VP1"
		if rand.Intn(2) == 1 {
			equipment = "VP2"
		}

		// Random reason category
		categories := []string{"Mechanical", "Material", "Operational", "Quality", "External"}
		category := categories[rand.Intn(len(categories))]

		// 80% chance of being acknowledged
		if rand.Float64() < 0.8 {
			if len(reasons[category]) > 0 {
				reason := reasons[category][rand.Intn(len(reasons[category]))]
				operators := []string{"John Smith", "Jane Doe", "Bob Wilson", "Alice Johnson"}
				operator := operators[rand.Intn(len(operators))]
				createCompletedStoppage(db, equipment, startTime, endTime, reason, operator, getCurrentShiftInfo(startTime))
			}
		} else {
			createUnacknowledgedStoppage(db, equipment, startTime, endTime, getCurrentShiftInfo(startTime))
		}
		eventsCreated++
	}
	log.Printf("✓ Created %d previous shift stoppages", numEvents)

	// Scenario 5: Some very old data (last 7 days)
	log.Println("\n--- Creating historical data (last 7 days) ---")

	for day := 1; day <= 7; day++ {
		numDailyEvents := 3 + rand.Intn(5)

		for i := 0; i < numDailyEvents; i++ {
			// Random time during that day
			startTime = now.Add(-time.Duration(day*24) * time.Hour).Add(time.Duration(rand.Intn(12)) * time.Hour)

			// Random duration (1-30 minutes)
			duration := 1 + rand.Intn(30)
			endTime = startTime.Add(time.Duration(duration) * time.Minute)

			// Random equipment
			equipment := "VP1"
			if rand.Intn(2) == 1 {
				equipment = "VP2"
			}

			// Random reason category
			categories := []string{"Mechanical", "Material", "Operational", "Quality", "External", "Other"}
			category := categories[rand.Intn(len(categories))]

			// 90% chance of being acknowledged for old data
			if rand.Float64() < 0.9 {
				if len(reasons[category]) > 0 {
					reason := reasons[category][rand.Intn(len(reasons[category]))]
					operators := []string{"John Smith", "Jane Doe", "Bob Wilson", "Alice Johnson", "Mike Brown"}
					operator := operators[rand.Intn(len(operators))]
					createCompletedStoppage(db, equipment, startTime, endTime, reason, operator, getCurrentShiftInfo(startTime))
				}
			} else {
				createUnacknowledgedStoppage(db, equipment, startTime, endTime, getCurrentShiftInfo(startTime))
			}
			eventsCreated++
		}
	}
	log.Printf("✓ Created %d historical events over 7 days", 7*3)

	// Print summary
	log.Println("\n=== DATABASE POPULATION COMPLETE ===")
	log.Printf("Total events created: %d", eventsCreated)

	// Query and display summary
	displaySummary(db)
}

// getReasons retrieves all reasons organized by category
func getReasons(db *sql.DB) map[string][]Reason {
	query := `SELECT id, category, reason FROM downtime_reasons WHERE enabled = 1`
	rows, err := db.Query(query)
	if err != nil {
		log.Printf("Error querying reasons: %v", err)
		return make(map[string][]Reason)
	}
	defer rows.Close()

	reasons := make(map[string][]Reason)
	for rows.Next() {
		var r Reason
		err := rows.Scan(&r.ID, &r.Category, &r.ReasonText)
		if err != nil {
			log.Printf("Error scanning reason: %v", err)
			continue
		}
		reasons[r.Category] = append(reasons[r.Category], r)
	}

	return reasons
}

// createOpenStoppage creates an open (ongoing) stoppage event
func createOpenStoppage(db *sql.DB, equipment string, startTime time.Time, shift ShiftInfo) {
	query := `
		INSERT INTO downtime_events (
			equipment_name, stoppage_start_time, shift_day, shift_type, shift_date,
			status, acknowledged, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, 'open', 0, ?, ?)
	`

	_, err := db.Exec(query,
		equipment,
		startTime,
		shift.ShiftDay,
		shift.ShiftType,
		shift.ShiftDate,
		time.Now(),
		time.Now(),
	)

	if err != nil {
		log.Printf("Error creating open stoppage: %v", err)
	}
}

// createCompletedStoppage creates a completed and acknowledged stoppage event
func createCompletedStoppage(db *sql.DB, equipment string, startTime, endTime time.Time, reason Reason, operator string, shift ShiftInfo) {
	duration := int(endTime.Sub(startTime).Seconds())

	query := `
		INSERT INTO downtime_events (
			equipment_name, stoppage_start_time, stoppage_end_time, duration_seconds,
			shift_day, shift_type, shift_date,
			reason_category, reason_detail, operator_name, reason_entry_time,
			status, acknowledged, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'closed', 1, ?, ?)
	`

	_, err := db.Exec(query,
		equipment,
		startTime,
		endTime,
		duration,
		shift.ShiftDay,
		shift.ShiftType,
		shift.ShiftDate,
		reason.Category,
		reason.ReasonText,
		operator,
		endTime.Add(2*time.Minute), // Acknowledged 2 minutes after stoppage ended
		time.Now(),
		time.Now(),
	)

	if err != nil {
		log.Printf("Error creating completed stoppage: %v", err)
	}
}

// createUnacknowledgedStoppage creates a completed but unacknowledged stoppage event
func createUnacknowledgedStoppage(db *sql.DB, equipment string, startTime, endTime time.Time, shift ShiftInfo) {
	duration := int(endTime.Sub(startTime).Seconds())

	query := `
		INSERT INTO downtime_events (
			equipment_name, stoppage_start_time, stoppage_end_time, duration_seconds,
			shift_day, shift_type, shift_date,
			status, acknowledged, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, 'closed', 0, ?, ?)
	`

	_, err := db.Exec(query,
		equipment,
		startTime,
		endTime,
		duration,
		shift.ShiftDay,
		shift.ShiftType,
		shift.ShiftDate,
		time.Now(),
		time.Now(),
	)

	if err != nil {
		log.Printf("Error creating unacknowledged stoppage: %v", err)
	}
}

// getCurrentShiftInfo returns shift information for a given time
func getCurrentShiftInfo(t time.Time) ShiftInfo {
	hour := t.Hour()

	// Calculate shift day (0-6, Monday=0)
	shiftDay := int(t.Weekday())
	if shiftDay == 0 {
		shiftDay = 6 // Sunday = 6
	} else {
		shiftDay-- // Monday=0, Tuesday=1, etc.
	}

	// Calculate shift type
	shiftType := "Night Shift"
	if hour >= 7 && hour < 19 {
		shiftType = "Day Shift"
	}

	// Calculate shift date (if before 7 AM, belongs to previous day)
	shiftDate := t
	if hour < 7 {
		shiftDate = t.AddDate(0, 0, -1)
	}

	return ShiftInfo{
		ShiftDay:  shiftDay,
		ShiftType: shiftType,
		ShiftDate: shiftDate.Format("2006-01-02"),
	}
}

// displaySummary shows a summary of the populated data
func displaySummary(db *sql.DB) {
	log.Println("\n--- DATABASE SUMMARY ---")

	// Total events
	var total int
	db.QueryRow("SELECT COUNT(*) FROM downtime_events").Scan(&total)
	log.Printf("Total events: %d", total)

	// Open events
	var open int
	db.QueryRow("SELECT COUNT(*) FROM downtime_events WHERE status = 'open'").Scan(&open)
	log.Printf("Open events: %d", open)

	// Closed acknowledged
	var acknowledged int
	db.QueryRow("SELECT COUNT(*) FROM downtime_events WHERE status = 'closed' AND acknowledged = 1").Scan(&acknowledged)
	log.Printf("Acknowledged: %d", acknowledged)

	// Closed unacknowledged
	var unacknowledged int
	db.QueryRow("SELECT COUNT(*) FROM downtime_events WHERE status = 'closed' AND acknowledged = 0").Scan(&unacknowledged)
	log.Printf("Unacknowledged: %d", unacknowledged)

	// By equipment
	log.Println("\nBy Equipment:")
	rows, _ := db.Query("SELECT equipment_name, COUNT(*) FROM downtime_events GROUP BY equipment_name")
	defer rows.Close()
	for rows.Next() {
		var equipment string
		var count int
		rows.Scan(&equipment, &count)
		log.Printf("  %s: %d events", equipment, count)
	}

	// Recent events
	log.Println("\nMost Recent Events:")
	rows2, _ := db.Query(`
		SELECT equipment_name, stoppage_start_time, status, acknowledged 
		FROM downtime_events 
		ORDER BY stoppage_start_time DESC 
		LIMIT 5
	`)
	defer rows2.Close()
	for rows2.Next() {
		var equipment, startTime, status string
		var ack bool
		rows2.Scan(&equipment, &startTime, &status, &ack)
		ackStr := "not acknowledged"
		if ack {
			ackStr = "acknowledged"
		}
		log.Printf("  %s at %s (%s, %s)", equipment, startTime, status, ackStr)
	}
}

// Helper structs
type Reason struct {
	ID         int
	Category   string
	ReasonText string
}

type ShiftInfo struct {
	ShiftDay  int
	ShiftType string
	ShiftDate string
}
