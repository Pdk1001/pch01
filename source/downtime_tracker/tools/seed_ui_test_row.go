package main

import (
    "database/sql"
    "fmt"
    "time"

    _ "modernc.org/sqlite"
)

func main() {
    db, err := sql.Open("sqlite", "../data/downtime_tracker_localtest.db")
    if err != nil {
        panic(err)
    }
    defer db.Close()

    if _, err = db.Exec("DELETE FROM downtime_events"); err != nil {
        panic(err)
    }

    now := time.Now()
    start := now.Add(-15 * time.Minute)

    // Insert a synthetic actionable row for legacy UI:
    // open by end_time NULL, but non-open status so the page shows Enter Reason.
    _, err = db.Exec(`
        INSERT INTO downtime_events (
            equipment_name, stoppage_start_time, stoppage_end_time, duration_seconds,
            shift_day, shift_type, shift_date,
            status, acknowledged, created_at, updated_at, machine_id
        ) VALUES (?, ?, NULL, ?, ?, ?, ?, 'closed', 0, ?, ?, ?)
    `,
        "VP1",
        start,
        int(now.Sub(start).Seconds()),
        2,
        "Day Shift",
        now.Format("2006-01-02"),
        now,
        now,
        "PCH01",
    )
    if err != nil {
        panic(err)
    }

    // Insert one history row (already acknowledged) for visibility.
    histStart := now.Add(-3 * time.Hour)
    histEnd := histStart.Add(12 * time.Minute)
    _, err = db.Exec(`
        INSERT INTO downtime_events (
            equipment_name, stoppage_start_time, stoppage_end_time, duration_seconds,
            shift_day, shift_type, shift_date,
            reason_category, reason_detail, operator_name, reason_entry_time,
            status, acknowledged, created_at, updated_at, machine_id
        ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'closed', 1, ?, ?, ?)
    `,
        "VP2",
        histStart,
        histEnd,
        int(histEnd.Sub(histStart).Seconds()),
        2,
        "Day Shift",
        now.Format("2006-01-02"),
        "Pouch Machine",
        "Electrical/Control Fault",
        "Test Operator",
        histEnd.Add(2*time.Minute),
        now,
        now,
        "PCH01",
    )
    if err != nil {
        panic(err)
    }

    var c int
    _ = db.QueryRow("SELECT COUNT(*) FROM downtime_events").Scan(&c)
    fmt.Printf("seeded_rows=%d\n", c)
}
