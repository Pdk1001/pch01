package services

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "modernc.org/sqlite"
)

type ProductionService struct {
	db *sql.DB
}

type ProductionSnapshot struct {
	ID                    int       `json:"id"`
	Timestamp             time.Time `json:"timestamp"`
	ShiftDayIndex         int       `json:"shift_day_index"`
	VP1DayShiftRuntime    int       `json:"vp1_day_shift_runtime"`
	VP1DayShiftDowntime   int       `json:"vp1_day_shift_downtime"`
	VP1DayShiftPouches    int       `json:"vp1_day_shift_pouches"`
	VP1NightShiftRuntime  int       `json:"vp1_night_shift_runtime"`
	VP1NightShiftDowntime int       `json:"vp1_night_shift_downtime"`
	VP1NightShiftPouches  int       `json:"vp1_night_shift_pouches"`
	VP2DayShiftRuntime    int       `json:"vp2_day_shift_runtime"`
	VP2DayShiftDowntime   int       `json:"vp2_day_shift_downtime"`
	VP2DayShiftPouches    int       `json:"vp2_day_shift_pouches"`
	VP2NightShiftRuntime  int       `json:"vp2_night_shift_runtime"`
	VP2NightShiftDowntime int       `json:"vp2_night_shift_downtime"`
	VP2NightShiftPouches  int       `json:"vp2_night_shift_pouches"`
	VP1Running            bool      `json:"vp1_running"`
	VP1Stopped            bool      `json:"vp1_stopped"`
	VP2Running            bool      `json:"vp2_running"`
	VP2Stopped            bool      `json:"vp2_stopped"`
}

type ProductionDay struct {
	ID                    int       `json:"id"`
	Date                  string    `json:"date"`
	ShiftDayIndex         int       `json:"shift_day_index"`
	VP1DayShiftRuntime    int       `json:"vp1_day_shift_runtime"`
	VP1DayShiftDowntime   int       `json:"vp1_day_shift_downtime"`
	VP1DayShiftPouches    int       `json:"vp1_day_shift_pouches"`
	VP1NightShiftRuntime  int       `json:"vp1_night_shift_runtime"`
	VP1NightShiftDowntime int       `json:"vp1_night_shift_downtime"`
	VP1NightShiftPouches  int       `json:"vp1_night_shift_pouches"`
	VP2DayShiftRuntime    int       `json:"vp2_day_shift_runtime"`
	VP2DayShiftDowntime   int       `json:"vp2_day_shift_downtime"`
	VP2DayShiftPouches    int       `json:"vp2_day_shift_pouches"`
	VP2NightShiftRuntime  int       `json:"vp2_night_shift_runtime"`
	VP2NightShiftDowntime int       `json:"vp2_night_shift_downtime"`
	VP2NightShiftPouches  int       `json:"vp2_night_shift_pouches"`
	TotalRuntime          int       `json:"total_runtime"`
	TotalDowntime         int       `json:"total_downtime"`
	TotalPouches          int       `json:"total_pouches"`
	EfficiencyPercent     float64   `json:"efficiency_percent"`
	PouchesPerHour        float64   `json:"pouches_per_hour"`
	CreatedAt             time.Time `json:"created_at"`
}

type ProductionSummary struct {
	CurrentShiftDay   int                 `json:"current_shift_day"`
	VP1Status         string              `json:"vp1_status"`
	VP2Status         string              `json:"vp2_status"`
	LastSnapshot      *ProductionSnapshot `json:"last_snapshot"`
	DayShiftPouches   int                 `json:"day_shift_pouches"`
	NightShiftPouches int                 `json:"night_shift_pouches"`
	TotalPouches      int                 `json:"total_pouches"`
	CurrentEfficiency float64             `json:"current_efficiency"`
	PouchesPerHour    float64             `json:"pouches_per_hour"`
	LastUpdate        time.Time           `json:"last_update"`
}

func NewProductionService(dbPath string) (*ProductionService, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open production database: %v", err)
	}

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping production database: %v", err)
	}

	log.Printf("Connected to production database: %s", dbPath)

	return &ProductionService{
		db: db,
	}, nil
}

func (ps *ProductionService) Close() error {
	return ps.db.Close()
}

// GetLatestSnapshot returns the most recent production snapshot
func (ps *ProductionService) GetLatestSnapshot() (*ProductionSnapshot, error) {
	query := `
		SELECT id, timestamp, shift_day_index, vp1_day_shift_runtime, vp1_day_shift_downtime,
		       vp1_day_shift_pouches, vp1_night_shift_runtime, vp1_night_shift_downtime,
		       vp1_night_shift_pouches, vp2_day_shift_runtime, vp2_day_shift_downtime,
		       vp2_day_shift_pouches, vp2_night_shift_runtime, vp2_night_shift_downtime,
		       vp2_night_shift_pouches, vp1_running, vp1_stopped, vp2_running, vp2_stopped
		FROM current_production 
		ORDER BY timestamp DESC 
		LIMIT 1
	`

	var snapshot ProductionSnapshot
	var timestampStr string

	err := ps.db.QueryRow(query).Scan(
		&snapshot.ID, &timestampStr, &snapshot.ShiftDayIndex,
		&snapshot.VP1DayShiftRuntime, &snapshot.VP1DayShiftDowntime, &snapshot.VP1DayShiftPouches,
		&snapshot.VP1NightShiftRuntime, &snapshot.VP1NightShiftDowntime, &snapshot.VP1NightShiftPouches,
		&snapshot.VP2DayShiftRuntime, &snapshot.VP2DayShiftDowntime, &snapshot.VP2DayShiftPouches,
		&snapshot.VP2NightShiftRuntime, &snapshot.VP2NightShiftDowntime, &snapshot.VP2NightShiftPouches,
		&snapshot.VP1Running, &snapshot.VP1Stopped, &snapshot.VP2Running, &snapshot.VP2Stopped,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no production data available")
		}
		return nil, fmt.Errorf("failed to get latest snapshot: %v", err)
	}

	// Parse timestamp
	snapshot.Timestamp, err = time.Parse("2006-01-02 15:04:05.999999999 -0700 MST", timestampStr)
	if err != nil {
		log.Printf("Warning: failed to parse timestamp %s: %v", timestampStr, err)
		snapshot.Timestamp = time.Now()
	}

	return &snapshot, nil
}

// GetRecentSnapshots returns the last N production snapshots
func (ps *ProductionService) GetRecentSnapshots(limit int) ([]ProductionSnapshot, error) {
	query := `
		SELECT id, timestamp, shift_day_index, vp1_day_shift_runtime, vp1_day_shift_downtime,
		       vp1_day_shift_pouches, vp1_night_shift_runtime, vp1_night_shift_downtime,
		       vp1_night_shift_pouches, vp2_day_shift_runtime, vp2_day_shift_downtime,
		       vp2_day_shift_pouches, vp2_night_shift_runtime, vp2_night_shift_downtime,
		       vp2_night_shift_pouches, vp1_running, vp1_stopped, vp2_running, vp2_stopped
		FROM current_production 
		ORDER BY timestamp DESC 
		LIMIT ?
	`

	rows, err := ps.db.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query recent snapshots: %v", err)
	}
	defer rows.Close()

	var snapshots []ProductionSnapshot

	for rows.Next() {
		var snapshot ProductionSnapshot
		var timestampStr string

		err := rows.Scan(
			&snapshot.ID, &timestampStr, &snapshot.ShiftDayIndex,
			&snapshot.VP1DayShiftRuntime, &snapshot.VP1DayShiftDowntime, &snapshot.VP1DayShiftPouches,
			&snapshot.VP1NightShiftRuntime, &snapshot.VP1NightShiftDowntime, &snapshot.VP1NightShiftPouches,
			&snapshot.VP2DayShiftRuntime, &snapshot.VP2DayShiftDowntime, &snapshot.VP2DayShiftPouches,
			&snapshot.VP2NightShiftRuntime, &snapshot.VP2NightShiftDowntime, &snapshot.VP2NightShiftPouches,
			&snapshot.VP1Running, &snapshot.VP1Stopped, &snapshot.VP2Running, &snapshot.VP2Stopped,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan snapshot row: %v", err)
		}

		// Parse timestamp
		snapshot.Timestamp, err = time.Parse("2006-01-02 15:04:05.999999999 -0700 MST", timestampStr)
		if err != nil {
			log.Printf("Warning: failed to parse timestamp %s: %v", timestampStr, err)
			snapshot.Timestamp = time.Now()
		}

		snapshots = append(snapshots, snapshot)
	}

	return snapshots, nil
}

// GetProductionSummary returns a summary of current production status
func (ps *ProductionService) GetProductionSummary() (*ProductionSummary, error) {
	snapshot, err := ps.GetLatestSnapshot()
	if err != nil {
		return nil, fmt.Errorf("failed to get latest snapshot: %v", err)
	}

	// Calculate status strings
	vp1Status := "UNKNOWN"
	if snapshot.VP1Running {
		vp1Status = "RUNNING"
	} else if snapshot.VP1Stopped {
		vp1Status = "STOPPED"
	}

	vp2Status := "UNKNOWN"
	if snapshot.VP2Running {
		vp2Status = "RUNNING"
	} else if snapshot.VP2Stopped {
		vp2Status = "STOPPED"
	}

	// Calculate totals
	totalDayPouches := snapshot.VP1DayShiftPouches + snapshot.VP2DayShiftPouches
	totalNightPouches := snapshot.VP1NightShiftPouches + snapshot.VP2NightShiftPouches
	totalPouches := totalDayPouches + totalNightPouches

	// Calculate efficiency (runtime / (runtime + downtime))
	totalRuntime := snapshot.VP1DayShiftRuntime + snapshot.VP1NightShiftRuntime
	totalDowntime := snapshot.VP1DayShiftDowntime + snapshot.VP1NightShiftDowntime
	efficiency := 0.0
	if totalRuntime+totalDowntime > 0 {
		efficiency = float64(totalRuntime) / float64(totalRuntime+totalDowntime) * 100
	}

	// Calculate pouches per hour (rough estimate)
	pouchesPerHour := 0.0
	if totalRuntime > 0 {
		pouchesPerHour = float64(totalPouches) / (float64(totalRuntime) / 3600) // Convert seconds to hours
	}

	return &ProductionSummary{
		CurrentShiftDay:   snapshot.ShiftDayIndex,
		VP1Status:         vp1Status,
		VP2Status:         vp2Status,
		LastSnapshot:      snapshot,
		DayShiftPouches:   totalDayPouches,
		NightShiftPouches: totalNightPouches,
		TotalPouches:      totalPouches,
		CurrentEfficiency: efficiency,
		PouchesPerHour:    pouchesPerHour,
		LastUpdate:        snapshot.Timestamp,
	}, nil
}

// GetProductionDays returns production day records
func (ps *ProductionService) GetProductionDays(limit int) ([]ProductionDay, error) {
	query := `
		SELECT id, date, shift_day_index, vp1_day_shift_runtime, vp1_day_shift_downtime,
		       vp1_day_shift_pouches, vp1_night_shift_runtime, vp1_night_shift_downtime,
		       vp1_night_shift_pouches, vp2_day_shift_runtime, vp2_day_shift_downtime,
		       vp2_day_shift_pouches, vp2_night_shift_runtime, vp2_night_shift_downtime,
		       vp2_night_shift_pouches, total_runtime, total_downtime, total_pouches,
		       efficiency_percent, pouches_per_hour, created_at
		FROM production_days 
		ORDER BY created_at DESC 
		LIMIT ?
	`

	rows, err := ps.db.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query production days: %v", err)
	}
	defer rows.Close()

	var days []ProductionDay

	for rows.Next() {
		var day ProductionDay
		var createdAtStr string

		err := rows.Scan(
			&day.ID, &day.Date, &day.ShiftDayIndex,
			&day.VP1DayShiftRuntime, &day.VP1DayShiftDowntime, &day.VP1DayShiftPouches,
			&day.VP1NightShiftRuntime, &day.VP1NightShiftDowntime, &day.VP1NightShiftPouches,
			&day.VP2DayShiftRuntime, &day.VP2DayShiftDowntime, &day.VP2DayShiftPouches,
			&day.VP2NightShiftRuntime, &day.VP2NightShiftDowntime, &day.VP2NightShiftPouches,
			&day.TotalRuntime, &day.TotalDowntime, &day.TotalPouches,
			&day.EfficiencyPercent, &day.PouchesPerHour, &createdAtStr,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan production day row: %v", err)
		}

		// Parse timestamp
		day.CreatedAt, err = time.Parse("2006-01-02 15:04:05", createdAtStr)
		if err != nil {
			log.Printf("Warning: failed to parse created_at %s: %v", createdAtStr, err)
			day.CreatedAt = time.Now()
		}

		days = append(days, day)
	}

	return days, nil
}
