//go:build ignore

// fix_orphaned_events.go — backfill/close downtime events safely.
//
// Why this exists:
// - If the tracker is restarted/killed while equipment is stopped, events can be left open.
// - If an operator misses the HMI submit window, a long stoppage can be closed without a reason.
//
// This tool is intended as an engineering-only last resort for database repair.
// Normal recovery should happen via the dashboard using /api/downtime/pending + /acknowledge.
//
// Usage examples:
//
//	# Backfill a reason for a closed event (no timing limit)
//	go run tools/fix_orphaned_events.go -db "d:\...\downtime_tracker.db" -id 1820 \
//	  -category "Support Systems" -reason "Utilities Failure" -operator "Supervisor" -source "manual"
//
//	# Close an orphaned open event and tag it as a tracker restart
//	go run tools/fix_orphaned_events.go -db "d:\...\downtime_tracker.db" -id 1790 -close \
//	  -category "Tracker Restart" -reason "Orphaned — tracker was killed while stopped" -operator "System" -source "system"
package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

func main() {
	dbPath := flag.String("db", "./data/downtime_tracker.db", "path to downtime_tracker.db")
	eventID := flag.Int64("id", 0, "downtime event id to update")

	category := flag.String("category", "", "reason category to set")
	reason := flag.String("reason", "", "reason detail to set")
	comment := flag.String("comment", "", "optional reason comment")
	operator := flag.String("operator", "", "operator/supervisor/system name")
	source := flag.String("source", "manual", "acknowledgment_source (manual|hmi|auto|system)")

	closeEvent := flag.Bool("close", false, "close the event (set stoppage_end_time and duration)")
	endTimeStr := flag.String("end-time", "", "optional end time (RFC3339 or 'YYYY-MM-DD HH:MM:SS'); default is now")
	reasonEntryTimeStr := flag.String("reason-entry-time", "", "optional reason entry time (RFC3339 or 'YYYY-MM-DD HH:MM:SS'); default is now")

	dryRun := flag.Bool("dry-run", false, "print what would change but do not update")
	flag.Parse()

	if *eventID == 0 {
		log.Fatal("-id is required")
	}

	gmt2 := time.FixedZone("GMT+2", 2*60*60)
	now := time.Now().In(gmt2)

	endTime := now
	if strings.TrimSpace(*endTimeStr) != "" {
		parsed, err := parseTimeInGMT2(*endTimeStr, gmt2)
		if err != nil {
			log.Fatalf("invalid -end-time: %v", err)
		}
		endTime = parsed
	}

	reasonEntryTime := now
	if strings.TrimSpace(*reasonEntryTimeStr) != "" {
		parsed, err := parseTimeInGMT2(*reasonEntryTimeStr, gmt2)
		if err != nil {
			log.Fatalf("invalid -reason-entry-time: %v", err)
		}
		reasonEntryTime = parsed
	}

	db, err := sql.Open("sqlite", *dbPath)
	if err != nil {
		log.Fatal("failed to open database:", err)
	}
	defer db.Close()

	fmt.Printf("DB: %s\n", *dbPath)
	fmt.Printf("Event ID: %d\n", *eventID)

	if *dryRun {
		fmt.Println("DRY RUN: no changes will be written")
	}

	if *closeEvent {
		if err := closeDowntimeEvent(db, *eventID, endTime, now, *dryRun); err != nil {
			log.Fatal(err)
		}
	}

	// Backfill reason only when provided (category+reason+operator are the minimum).
	if strings.TrimSpace(*category) != "" || strings.TrimSpace(*reason) != "" || strings.TrimSpace(*operator) != "" || strings.TrimSpace(*comment) != "" {
		if strings.TrimSpace(*category) == "" || strings.TrimSpace(*reason) == "" || strings.TrimSpace(*operator) == "" {
			log.Fatal("to set a reason, -category, -reason, and -operator are required")
		}
		if err := acknowledgeDowntimeEvent(db, *eventID, *category, *reason, *comment, *operator, *source, reasonEntryTime, now, *dryRun); err != nil {
			log.Fatal(err)
		}
	}

	if err := printEventSummary(db, *eventID); err != nil {
		log.Fatal(err)
	}
}

func closeDowntimeEvent(db *sql.DB, eventID int64, endTime time.Time, updatedAt time.Time, dryRun bool) error {
	query := `
		UPDATE downtime_events
		SET stoppage_end_time = ?,
		    duration_seconds = CAST((julianday(?) - julianday(stoppage_start_time)) * 86400 AS INTEGER),
		    status = 'closed',
		    updated_at = ?
		WHERE id = ?
	`

	if dryRun {
		fmt.Printf("Would close event %d at %s\n", eventID, endTime.Format(time.RFC3339))
		return nil
	}

	res, err := db.Exec(query, endTime.Format(time.RFC3339), endTime.Format(time.RFC3339), updatedAt.Format(time.RFC3339), eventID)
	if err != nil {
		return fmt.Errorf("failed to close event %d: %w", eventID, err)
	}
	return printRowsAffected("close", eventID, res)
}

func acknowledgeDowntimeEvent(db *sql.DB, eventID int64, category, reason, comment, operator, source string, entryTime time.Time, updatedAt time.Time, dryRun bool) error {
	query := `
		UPDATE downtime_events
		SET reason_category = ?,
		    reason_detail = ?,
		    reason_comment = ?,
		    operator_name = ?,
		    reason_entry_time = ?,
		    acknowledged = 1,
		    acknowledgment_source = ?,
		    updated_at = ?
		WHERE id = ?
	`

	if dryRun {
		fmt.Printf("Would acknowledge event %d as '%s > %s' by %s (source=%s)\n", eventID, category, reason, operator, source)
		return nil
	}

	res, err := db.Exec(
		query,
		category,
		reason,
		comment,
		operator,
		entryTime.Format(time.RFC3339),
		source,
		updatedAt.Format(time.RFC3339),
		eventID,
	)
	if err != nil {
		return fmt.Errorf("failed to acknowledge event %d: %w", eventID, err)
	}
	return printRowsAffected("ack", eventID, res)
}

func printRowsAffected(op string, eventID int64, res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s event %d: failed to get rows affected: %w", op, eventID, err)
	}
	if n == 0 {
		return fmt.Errorf("%s event %d: no rows updated (event not found?)", op, eventID)
	}
	fmt.Printf("✅ %s updated %d row(s) for event %d\n", op, n, eventID)
	return nil
}

func printEventSummary(db *sql.DB, eventID int64) error {
	row := db.QueryRow(`
		SELECT id, equipment_name, status, acknowledged, acknowledgment_source,
		       reason_category, reason_detail, operator_name,
		       stoppage_start_time, stoppage_end_time, duration_seconds
		FROM downtime_events
		WHERE id = ?
	`, eventID)

	var (
		id     int64
		equip  string
		status sql.NullString
		ack    int
		source sql.NullString
		cat    sql.NullString
		detail sql.NullString
		op     sql.NullString
		start  string
		end    sql.NullString
		dur    sql.NullInt64
	)

	if err := row.Scan(&id, &equip, &status, &ack, &source, &cat, &detail, &op, &start, &end, &dur); err != nil {
		return fmt.Errorf("failed to read back event %d: %w", eventID, err)
	}

	endStr := "NULL"
	if end.Valid {
		endStr = end.String
	}
	durStr := "NULL"
	if dur.Valid {
		durStr = fmt.Sprintf("%d", dur.Int64)
	}

	fmt.Println("\n=== Event Summary ===")
	fmt.Printf("ID: %d | Equip: %s | status=%s | ack=%d | source=%s\n", id, equip, nullStr(status), ack, nullStr(source))
	fmt.Printf("Reason: %s > %s | operator=%s\n", nullStr(cat), nullStr(detail), nullStr(op))
	fmt.Printf("Start: %s\nEnd:   %s\nDur:   %s seconds\n", start, endStr, durStr)
	return nil
}

func nullStr(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return "-"
}

func parseTimeInGMT2(input string, tz *time.Location) (time.Time, error) {
	s := strings.TrimSpace(input)
	// Accept RFC3339.
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.In(tz), nil
	}
	// Accept "YYYY-MM-DD HH:MM:SS".
	layout := "2006-01-02 15:04:05"
	if t, err := time.ParseInLocation(layout, s, tz); err == nil {
		return t, nil
	}
	return time.Time{}, fmt.Errorf("expected RFC3339 or '%s'", layout)
}
