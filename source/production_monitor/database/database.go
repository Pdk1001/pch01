package database

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

// DB represents the database connection
type DB struct {
	conn *sql.DB
}

// ProductionDay represents a complete 24-hour production cycle (07:00 to 07:00)
type ProductionDay struct {
	ID                     int       `json:"id"`
	Date                   string    `json:"date"`                     // Production date (e.g., "2025-10-27")
	ShiftDayIndex          int       `json:"shift_day_index"`          // PLC Shift_Day value (0-6)
	VP1_DayShiftRuntime    int       `json:"vp1_day_shift_runtime"`    // Seconds
	VP1_DayShiftDowntime   int       `json:"vp1_day_shift_downtime"`   // Seconds
	VP1_DayShiftPouches    int       `json:"vp1_day_shift_pouches"`    // Count
	VP1_NightShiftRuntime  int       `json:"vp1_night_shift_runtime"`  // Seconds
	VP1_NightShiftDowntime int       `json:"vp1_night_shift_downtime"` // Seconds
	VP1_NightShiftPouches  int       `json:"vp1_night_shift_pouches"`  // Count
	VP2_DayShiftRuntime    int       `json:"vp2_day_shift_runtime"`    // Seconds
	VP2_DayShiftDowntime   int       `json:"vp2_day_shift_downtime"`   // Seconds
	VP2_DayShiftPouches    int       `json:"vp2_day_shift_pouches"`    // Count
	VP2_NightShiftRuntime  int       `json:"vp2_night_shift_runtime"`  // Seconds
	VP2_NightShiftDowntime int       `json:"vp2_night_shift_downtime"` // Seconds
	VP2_NightShiftPouches  int       `json:"vp2_night_shift_pouches"`  // Count
	TotalRuntime           int       `json:"total_runtime"`            // VP1 + VP2 total seconds
	TotalDowntime          int       `json:"total_downtime"`           // VP1 + VP2 total seconds
	TotalPouches           int       `json:"total_pouches"`            // VP1 + VP2 total
	EfficiencyPercent      float64   `json:"efficiency_percent"`       // Runtime / (runtime + downtime)
	PouchesPerHour         float64   `json:"pouches_per_hour"`         // Production rate
	CreatedAt              time.Time `json:"created_at"`
}

// CurrentProduction represents real-time production tracking
type CurrentProduction struct {
	ID                     int       `json:"id"`
	Timestamp              time.Time `json:"timestamp"`
	ShiftDayIndex          int       `json:"shift_day_index"`          // Current Shift_Day value
	VP1_DayShiftRuntime    int       `json:"vp1_day_shift_runtime"`    // Current accumulation
	VP1_DayShiftDowntime   int       `json:"vp1_day_shift_downtime"`   // Current accumulation
	VP1_DayShiftPouches    int       `json:"vp1_day_shift_pouches"`    // Current count
	VP1_NightShiftRuntime  int       `json:"vp1_night_shift_runtime"`  // Current accumulation
	VP1_NightShiftDowntime int       `json:"vp1_night_shift_downtime"` // Current accumulation
	VP1_NightShiftPouches  int       `json:"vp1_night_shift_pouches"`  // Current count
	VP2_DayShiftRuntime    int       `json:"vp2_day_shift_runtime"`    // Current accumulation
	VP2_DayShiftDowntime   int       `json:"vp2_day_shift_downtime"`   // Current accumulation
	VP2_DayShiftPouches    int       `json:"vp2_day_shift_pouches"`    // Current count
	VP2_NightShiftRuntime  int       `json:"vp2_night_shift_runtime"`  // Current accumulation
	VP2_NightShiftDowntime int       `json:"vp2_night_shift_downtime"` // Current accumulation
	VP2_NightShiftPouches  int       `json:"vp2_night_shift_pouches"`  // Current count
	VP1_Running            bool      `json:"vp1_running"`              // Current state
	VP1_Stopped            bool      `json:"vp1_stopped"`              // Current state
	VP2_Running            bool      `json:"vp2_running"`              // Current state
	VP2_Stopped            bool      `json:"vp2_stopped"`              // Current state
}

// DowntimeEvent represents individual equipment downtime periods
type DowntimeEvent struct {
	ID               int        `json:"id"`
	ProductionDayID  int        `json:"production_day_id"` // FK to ProductionDay
	Equipment        string     `json:"equipment"`         // "VP1", "VP2", "BOTH"
	StartTime        time.Time  `json:"start_time"`
	EndTime          *time.Time `json:"end_time,omitempty"` // Null if ongoing
	DurationSeconds  int        `json:"duration_seconds"`
	CauseAlarmID     *int       `json:"cause_alarm_id,omitempty"` // FK to Alarm
	CauseDescription string     `json:"cause_description"`
	Category         string     `json:"category"`          // "breakdown", "process", "maintenance", "material", "unknown"
	ProductionImpact int        `json:"production_impact"` // Estimated pouches lost
	ShiftType        string     `json:"shift_type"`        // "day", "night"
	CreatedAt        time.Time  `json:"created_at"`
}

// New creates a new database connection and initializes tables
func New(dbPath string) (*DB, error) {
	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test connection
	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	db := &DB{conn: conn}

	// Initialize tables
	if err := db.initTables(); err != nil {
		return nil, fmt.Errorf("failed to initialize tables: %w", err)
	}

	return db, nil
}

// Close closes the database connection
func (db *DB) Close() error {
	return db.conn.Close()
}

// initTables creates all necessary production tables
func (db *DB) initTables() error {
	// Create production_days table
	productionDaysSQL := `
	CREATE TABLE IF NOT EXISTS production_days (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		date TEXT NOT NULL UNIQUE,
		shift_day_index INTEGER NOT NULL,
		vp1_day_shift_runtime INTEGER DEFAULT 0,
		vp1_day_shift_downtime INTEGER DEFAULT 0,
		vp1_day_shift_pouches INTEGER DEFAULT 0,
		vp1_night_shift_runtime INTEGER DEFAULT 0,
		vp1_night_shift_downtime INTEGER DEFAULT 0,
		vp1_night_shift_pouches INTEGER DEFAULT 0,
		vp2_day_shift_runtime INTEGER DEFAULT 0,
		vp2_day_shift_downtime INTEGER DEFAULT 0,
		vp2_day_shift_pouches INTEGER DEFAULT 0,
		vp2_night_shift_runtime INTEGER DEFAULT 0,
		vp2_night_shift_downtime INTEGER DEFAULT 0,
		vp2_night_shift_pouches INTEGER DEFAULT 0,
		total_runtime INTEGER DEFAULT 0,
		total_downtime INTEGER DEFAULT 0,
		total_pouches INTEGER DEFAULT 0,
		efficiency_percent REAL DEFAULT 0.0,
		pouches_per_hour REAL DEFAULT 0.0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`

	if _, err := db.conn.Exec(productionDaysSQL); err != nil {
		return fmt.Errorf("failed to create production_days table: %w", err)
	}

	// Create current_production table
	currentProductionSQL := `
	CREATE TABLE IF NOT EXISTS current_production (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		timestamp DATETIME NOT NULL,
		shift_day_index INTEGER NOT NULL,
		vp1_day_shift_runtime INTEGER DEFAULT 0,
		vp1_day_shift_downtime INTEGER DEFAULT 0,
		vp1_day_shift_pouches INTEGER DEFAULT 0,
		vp1_night_shift_runtime INTEGER DEFAULT 0,
		vp1_night_shift_downtime INTEGER DEFAULT 0,
		vp1_night_shift_pouches INTEGER DEFAULT 0,
		vp2_day_shift_runtime INTEGER DEFAULT 0,
		vp2_day_shift_downtime INTEGER DEFAULT 0,
		vp2_day_shift_pouches INTEGER DEFAULT 0,
		vp2_night_shift_runtime INTEGER DEFAULT 0,
		vp2_night_shift_downtime INTEGER DEFAULT 0,
		vp2_night_shift_pouches INTEGER DEFAULT 0,
		vp1_running BOOLEAN DEFAULT FALSE,
		vp1_stopped BOOLEAN DEFAULT FALSE,
		vp2_running BOOLEAN DEFAULT FALSE,
		vp2_stopped BOOLEAN DEFAULT FALSE
	)`

	if _, err := db.conn.Exec(currentProductionSQL); err != nil {
		return fmt.Errorf("failed to create current_production table: %w", err)
	}

	// Create downtime_events table
	downtimeEventsSQL := `
	CREATE TABLE IF NOT EXISTS downtime_events (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		production_day_id INTEGER,
		equipment TEXT NOT NULL,
		start_time DATETIME NOT NULL,
		end_time DATETIME,
		duration_seconds INTEGER DEFAULT 0,
		cause_alarm_id INTEGER,
		cause_description TEXT,
		category TEXT DEFAULT 'unknown',
		production_impact INTEGER DEFAULT 0,
		shift_type TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (production_day_id) REFERENCES production_days(id)
	)`

	if _, err := db.conn.Exec(downtimeEventsSQL); err != nil {
		return fmt.Errorf("failed to create downtime_events table: %w", err)
	}

	// Create indexes for performance
	indexes := []string{
		"CREATE INDEX IF NOT EXISTS idx_production_days_date ON production_days(date)",
		"CREATE INDEX IF NOT EXISTS idx_production_days_shift_day ON production_days(shift_day_index)",
		"CREATE INDEX IF NOT EXISTS idx_current_production_timestamp ON current_production(timestamp)",
		"CREATE INDEX IF NOT EXISTS idx_current_production_shift_day ON current_production(shift_day_index)",
		"CREATE INDEX IF NOT EXISTS idx_downtime_events_production_day ON downtime_events(production_day_id)",
		"CREATE INDEX IF NOT EXISTS idx_downtime_events_start_time ON downtime_events(start_time)",
	}

	for _, indexSQL := range indexes {
		if _, err := db.conn.Exec(indexSQL); err != nil {
			return fmt.Errorf("failed to create index: %w", err)
		}
	}

	return nil
}

// InsertCurrentProduction inserts a current production snapshot
func (db *DB) InsertCurrentProduction(cp *CurrentProduction) error {
	query := `
	INSERT INTO current_production (
		timestamp, shift_day_index, vp1_day_shift_runtime, vp1_day_shift_downtime,
		vp1_day_shift_pouches, vp1_night_shift_runtime, vp1_night_shift_downtime,
		vp1_night_shift_pouches, vp2_day_shift_runtime, vp2_day_shift_downtime,
		vp2_day_shift_pouches, vp2_night_shift_runtime, vp2_night_shift_downtime,
		vp2_night_shift_pouches, vp1_running, vp1_stopped, vp2_running, vp2_stopped
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := db.conn.Exec(query, cp.Timestamp, cp.ShiftDayIndex,
		cp.VP1_DayShiftRuntime, cp.VP1_DayShiftDowntime, cp.VP1_DayShiftPouches,
		cp.VP1_NightShiftRuntime, cp.VP1_NightShiftDowntime, cp.VP1_NightShiftPouches,
		cp.VP2_DayShiftRuntime, cp.VP2_DayShiftDowntime, cp.VP2_DayShiftPouches,
		cp.VP2_NightShiftRuntime, cp.VP2_NightShiftDowntime, cp.VP2_NightShiftPouches,
		cp.VP1_Running, cp.VP1_Stopped, cp.VP2_Running, cp.VP2_Stopped)

	return err
}

// InsertProductionDay inserts a completed production day record
func (db *DB) InsertProductionDay(pd *ProductionDay) error {
	query := `
	INSERT INTO production_days (
		date, shift_day_index, vp1_day_shift_runtime, vp1_day_shift_downtime,
		vp1_day_shift_pouches, vp1_night_shift_runtime, vp1_night_shift_downtime,
		vp1_night_shift_pouches, vp2_day_shift_runtime, vp2_day_shift_downtime,
		vp2_day_shift_pouches, vp2_night_shift_runtime, vp2_night_shift_downtime,
		vp2_night_shift_pouches, total_runtime, total_downtime, total_pouches, 
		efficiency_percent, pouches_per_hour
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := db.conn.Exec(query, pd.Date, pd.ShiftDayIndex,
		pd.VP1_DayShiftRuntime, pd.VP1_DayShiftDowntime, pd.VP1_DayShiftPouches,
		pd.VP1_NightShiftRuntime, pd.VP1_NightShiftDowntime, pd.VP1_NightShiftPouches,
		pd.VP2_DayShiftRuntime, pd.VP2_DayShiftDowntime, pd.VP2_DayShiftPouches,
		pd.VP2_NightShiftRuntime, pd.VP2_NightShiftDowntime, pd.VP2_NightShiftPouches,
		pd.TotalRuntime, pd.TotalDowntime, pd.TotalPouches,
		pd.EfficiencyPercent, pd.PouchesPerHour)

	return err
}

// GetCurrentProduction retrieves the most recent production snapshot
func (db *DB) GetCurrentProduction() (*CurrentProduction, error) {
	query := `
	SELECT id, timestamp, shift_day_index, vp1_day_shift_runtime, vp1_day_shift_downtime,
		   vp1_day_shift_pouches, vp1_night_shift_runtime, vp1_night_shift_downtime,
		   vp1_night_shift_pouches, vp2_day_shift_runtime, vp2_day_shift_downtime,
		   vp2_day_shift_pouches, vp2_night_shift_runtime, vp2_night_shift_downtime,
		   vp2_night_shift_pouches, vp1_running, vp1_stopped, vp2_running, vp2_stopped
	FROM current_production 
	ORDER BY timestamp DESC 
	LIMIT 1`

	cp := &CurrentProduction{}
	err := db.conn.QueryRow(query).Scan(
		&cp.ID, &cp.Timestamp, &cp.ShiftDayIndex,
		&cp.VP1_DayShiftRuntime, &cp.VP1_DayShiftDowntime, &cp.VP1_DayShiftPouches,
		&cp.VP1_NightShiftRuntime, &cp.VP1_NightShiftDowntime, &cp.VP1_NightShiftPouches,
		&cp.VP2_DayShiftRuntime, &cp.VP2_DayShiftDowntime, &cp.VP2_DayShiftPouches,
		&cp.VP2_NightShiftRuntime, &cp.VP2_NightShiftDowntime, &cp.VP2_NightShiftPouches,
		&cp.VP1_Running, &cp.VP1_Stopped, &cp.VP2_Running, &cp.VP2_Stopped)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return cp, nil
}

// GetProductionDays retrieves production days within a date range
func (db *DB) GetProductionDays(startDate, endDate string) ([]*ProductionDay, error) {
	query := `
	SELECT id, date, shift_day_index, vp1_day_shift_runtime, vp1_day_shift_downtime,
		   vp1_day_shift_pouches, vp1_night_shift_runtime, vp1_night_shift_downtime,
		   vp1_night_shift_pouches, vp2_day_shift_runtime, vp2_day_shift_downtime,
		   vp2_day_shift_pouches, vp2_night_shift_runtime, vp2_night_shift_downtime,
		   vp2_night_shift_pouches, total_runtime, total_downtime, total_pouches, 
		   efficiency_percent, pouches_per_hour, created_at
	FROM production_days 
	WHERE date >= ? AND date <= ?
	ORDER BY date DESC`

	rows, err := db.conn.Query(query, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var days []*ProductionDay
	for rows.Next() {
		pd := &ProductionDay{}
		err := rows.Scan(&pd.ID, &pd.Date, &pd.ShiftDayIndex,
			&pd.VP1_DayShiftRuntime, &pd.VP1_DayShiftDowntime, &pd.VP1_DayShiftPouches,
			&pd.VP1_NightShiftRuntime, &pd.VP1_NightShiftDowntime, &pd.VP1_NightShiftPouches,
			&pd.VP2_DayShiftRuntime, &pd.VP2_DayShiftDowntime, &pd.VP2_DayShiftPouches,
			&pd.VP2_NightShiftRuntime, &pd.VP2_NightShiftDowntime, &pd.VP2_NightShiftPouches,
			&pd.TotalRuntime, &pd.TotalDowntime, &pd.TotalPouches,
			&pd.EfficiencyPercent, &pd.PouchesPerHour, &pd.CreatedAt)
		if err != nil {
			return nil, err
		}
		days = append(days, pd)
	}

	return days, rows.Err()
}

// CleanupCurrentProduction removes old current production snapshots (keep last 24 hours)
func (db *DB) CleanupCurrentProduction() error {
	query := `
	DELETE FROM current_production 
	WHERE timestamp < datetime('now', '-1 day')`

	_, err := db.conn.Exec(query)
	return err
}

// GetLatestShiftDayIndex gets the most recent Shift_Day value from current_production
func (db *DB) GetLatestShiftDayIndex() (int, error) {
	query := `
	SELECT shift_day_index 
	FROM current_production 
	ORDER BY timestamp DESC 
	LIMIT 1`

	var shiftDay int
	err := db.conn.QueryRow(query).Scan(&shiftDay)
	if err == sql.ErrNoRows {
		return -1, nil // No data yet
	}
	return shiftDay, err
}

// GetRecentSnapshots retrieves snapshots within the specified number of hours
func (db *DB) GetRecentSnapshots(hours int) ([]*CurrentProduction, error) {
	query := `
	SELECT id, timestamp, shift_day_index, vp1_day_shift_runtime, vp1_day_shift_downtime,
		   vp1_day_shift_pouches, vp1_night_shift_runtime, vp1_night_shift_downtime,
		   vp1_night_shift_pouches, vp2_day_shift_runtime, vp2_day_shift_downtime,
		   vp2_day_shift_pouches, vp2_night_shift_runtime, vp2_night_shift_downtime,
		   vp2_night_shift_pouches, vp1_running, vp1_stopped, vp2_running, vp2_stopped
	FROM current_production 
	WHERE timestamp >= datetime('now', '-' || ? || ' hours')
	ORDER BY timestamp DESC`

	rows, err := db.conn.Query(query, hours)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var snapshots []*CurrentProduction
	for rows.Next() {
		cp := &CurrentProduction{}
		err := rows.Scan(&cp.ID, &cp.Timestamp, &cp.ShiftDayIndex,
			&cp.VP1_DayShiftRuntime, &cp.VP1_DayShiftDowntime, &cp.VP1_DayShiftPouches,
			&cp.VP1_NightShiftRuntime, &cp.VP1_NightShiftDowntime, &cp.VP1_NightShiftPouches,
			&cp.VP2_DayShiftRuntime, &cp.VP2_DayShiftDowntime, &cp.VP2_DayShiftPouches,
			&cp.VP2_NightShiftRuntime, &cp.VP2_NightShiftDowntime, &cp.VP2_NightShiftPouches,
			&cp.VP1_Running, &cp.VP1_Stopped, &cp.VP2_Running, &cp.VP2_Stopped)
		if err != nil {
			return nil, err
		}
		snapshots = append(snapshots, cp)
	}

	return snapshots, rows.Err()
}

// GetRecentProductionDays retrieves the most recent N production days
func (db *DB) GetRecentProductionDays(limit int) ([]*ProductionDay, error) {
	query := `
	SELECT id, date, shift_day_index, vp1_day_shift_runtime, vp1_day_shift_downtime,
		   vp1_day_shift_pouches, vp1_night_shift_runtime, vp1_night_shift_downtime,
		   vp1_night_shift_pouches, vp2_day_shift_runtime, vp2_day_shift_downtime,
		   vp2_day_shift_pouches, vp2_night_shift_runtime, vp2_night_shift_downtime,
		   vp2_night_shift_pouches, total_runtime, total_downtime, total_pouches, 
		   efficiency_percent, pouches_per_hour, created_at
	FROM production_days 
	ORDER BY date DESC
	LIMIT ?`

	rows, err := db.conn.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var days []*ProductionDay
	for rows.Next() {
		pd := &ProductionDay{}
		err := rows.Scan(&pd.ID, &pd.Date, &pd.ShiftDayIndex,
			&pd.VP1_DayShiftRuntime, &pd.VP1_DayShiftDowntime, &pd.VP1_DayShiftPouches,
			&pd.VP1_NightShiftRuntime, &pd.VP1_NightShiftDowntime, &pd.VP1_NightShiftPouches,
			&pd.VP2_DayShiftRuntime, &pd.VP2_DayShiftDowntime, &pd.VP2_DayShiftPouches,
			&pd.VP2_NightShiftRuntime, &pd.VP2_NightShiftDowntime, &pd.VP2_NightShiftPouches,
			&pd.TotalRuntime, &pd.TotalDowntime, &pd.TotalPouches,
			&pd.EfficiencyPercent, &pd.PouchesPerHour, &pd.CreatedAt)
		if err != nil {
			return nil, err
		}
		days = append(days, pd)
	}

	return days, rows.Err()
}
