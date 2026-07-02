package database

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

type DB struct {
	conn *sql.DB
}

// StateTransition represents a complete state transition event
type StateTransition struct {
	ID              int       `json:"id"`
	Date            string    `json:"date"`
	PLC             string    `json:"plc"`
	TagName         string    `json:"tag_name"`
	Message         string    `json:"message"`
	OnTime          time.Time `json:"on_time"`
	OffTime         time.Time `json:"off_time"`
	DurationSeconds float64   `json:"duration_seconds"`
	CreatedAt       time.Time `json:"created_at"`
}

// Alarm represents an active alarm
type Alarm struct {
	ID          int        `json:"id"`
	PLC         string     `json:"plc"`
	TagName     string     `json:"tag_name"`
	AlarmType   string     `json:"alarm_type"`
	Priority    string     `json:"priority"`
	Message     string     `json:"message"`
	Value       string     `json:"value"`
	AlarmTime   time.Time  `json:"alarm_time"`
	IsActive    bool       `json:"is_active"`
	AckTime     *time.Time `json:"ack_time,omitempty"`
	AckBy       string     `json:"ack_by,omitempty"`
	ClearedTime *time.Time `json:"cleared_time,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

// AlarmAcknowledgment represents alarm acknowledgment records
type AlarmAcknowledgment struct {
	ID        int       `json:"id"`
	AlarmID   int       `json:"alarm_id"`
	AckBy     string    `json:"ack_by"`
	AckTime   time.Time `json:"ack_time"`
	Comment   string    `json:"comment,omitempty"`
	CreatedAt time.Time `json:"created_at"`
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
	EfficiencyPercent      float64   `json:"efficiency_percent"`       // Runtime / (runtime+downtime)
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

// initTables creates all necessary tables
func (db *DB) initTables() error {
	// Create state_transitions table
	stateTransitionsSQL := `
	CREATE TABLE IF NOT EXISTS state_transitions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		date TEXT NOT NULL,
		plc TEXT NOT NULL,
		tag_name TEXT NOT NULL,
		message TEXT NOT NULL,
		on_time DATETIME NOT NULL,
		off_time DATETIME NOT NULL,
		duration_seconds REAL NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	// Create alarms table
	alarmsSQL := `
	CREATE TABLE IF NOT EXISTS alarms (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		plc TEXT NOT NULL,
		tag_name TEXT NOT NULL,
		alarm_type TEXT NOT NULL,
		priority TEXT NOT NULL,
		message TEXT NOT NULL,
		value TEXT NOT NULL,
		alarm_time DATETIME NOT NULL,
		is_active BOOLEAN DEFAULT 1,
		ack_time DATETIME,
		ack_by TEXT,
		cleared_time DATETIME,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	// Create alarm_acknowledgments table
	acknowledgementsSQL := `
	CREATE TABLE IF NOT EXISTS alarm_acknowledgments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		alarm_id INTEGER NOT NULL,
		ack_by TEXT NOT NULL,
		ack_time DATETIME NOT NULL,
		comment TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (alarm_id) REFERENCES alarms(id) ON DELETE CASCADE
	);`

	// Create production_days table for completed production cycles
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
		efficiency_percent REAL DEFAULT 0,
		pouches_per_hour REAL DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	// Create current_production table for real-time monitoring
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
		vp1_running BOOLEAN DEFAULT 0,
		vp1_stopped BOOLEAN DEFAULT 0,
		vp2_running BOOLEAN DEFAULT 0,
		vp2_stopped BOOLEAN DEFAULT 0
	);`

	// Create downtime_events table for individual downtime tracking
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
		shift_type TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (production_day_id) REFERENCES production_days(id) ON DELETE CASCADE,
		FOREIGN KEY (cause_alarm_id) REFERENCES alarms(id) ON DELETE SET NULL
	);`

	// Execute table creation
	tables := []string{
		stateTransitionsSQL,
		alarmsSQL,
		acknowledgementsSQL,
		productionDaysSQL,
		currentProductionSQL,
		downtimeEventsSQL,
	}
	for _, tableSQL := range tables {
		if _, err := db.conn.Exec(tableSQL); err != nil {
			return fmt.Errorf("failed to create table: %w", err)
		}
	}

	// Create indexes
	indexes := []string{
		`CREATE INDEX IF NOT EXISTS idx_state_plc_date ON state_transitions (plc, date);`,
		`CREATE INDEX IF NOT EXISTS idx_state_tag_name ON state_transitions (tag_name);`,
		`CREATE INDEX IF NOT EXISTS idx_state_on_time ON state_transitions (on_time);`,
		`CREATE INDEX IF NOT EXISTS idx_alarm_plc_active ON alarms (plc, is_active);`,
		`CREATE INDEX IF NOT EXISTS idx_alarm_time ON alarms (alarm_time);`,
		`CREATE INDEX IF NOT EXISTS idx_alarm_priority ON alarms (priority);`,
		`CREATE INDEX IF NOT EXISTS idx_ack_alarm_id ON alarm_acknowledgments (alarm_id);`,
		`CREATE INDEX IF NOT EXISTS idx_prod_day_date ON production_days (date);`,
		`CREATE INDEX IF NOT EXISTS idx_prod_day_shift_index ON production_days (shift_day_index);`,
		`CREATE INDEX IF NOT EXISTS idx_current_prod_timestamp ON current_production (timestamp);`,
		`CREATE INDEX IF NOT EXISTS idx_current_prod_shift_index ON current_production (shift_day_index);`,
		`CREATE INDEX IF NOT EXISTS idx_downtime_production_day ON downtime_events (production_day_id);`,
		`CREATE INDEX IF NOT EXISTS idx_downtime_start_time ON downtime_events (start_time);`,
		`CREATE INDEX IF NOT EXISTS idx_downtime_equipment ON downtime_events (equipment);`,
		`CREATE INDEX IF NOT EXISTS idx_downtime_category ON downtime_events (category);`,
	}

	for _, indexSQL := range indexes {
		if _, err := db.conn.Exec(indexSQL); err != nil {
			return fmt.Errorf("failed to create index: %w", err)
		}
	}

	return nil
}

// InsertStateTransition inserts a complete state transition event
func (db *DB) InsertStateTransition(st *StateTransition) error {
	query := `
		INSERT INTO state_transitions (date, plc, tag_name, message, on_time, off_time, duration_seconds)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	result, err := db.conn.Exec(query, st.Date, st.PLC, st.TagName, st.Message,
		st.OnTime, st.OffTime, st.DurationSeconds)
	if err != nil {
		return fmt.Errorf("failed to insert state transition: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert ID: %w", err)
	}

	st.ID = int(id)
	return nil
}

// InsertAlarm inserts a new alarm
func (db *DB) InsertAlarm(alarm *Alarm) error {
	query := `
		INSERT INTO alarms (plc, tag_name, alarm_type, priority, message, value, alarm_time, is_active)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`

	result, err := db.conn.Exec(query, alarm.PLC, alarm.TagName, alarm.AlarmType,
		alarm.Priority, alarm.Message, alarm.Value, alarm.AlarmTime, alarm.IsActive)
	if err != nil {
		return fmt.Errorf("failed to insert alarm: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert ID: %w", err)
	}

	alarm.ID = int(id)
	return nil
}

// GetActiveAlarms returns all active alarms
func (db *DB) GetActiveAlarms() ([]Alarm, error) {
	query := `
		SELECT id, plc, tag_name, alarm_type, priority, message, value, alarm_time, 
			   is_active, ack_time, ack_by, cleared_time, created_at
		FROM alarms 
		WHERE is_active = 1 
		ORDER BY priority DESC, alarm_time DESC
	`

	rows, err := db.conn.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query active alarms: %w", err)
	}
	defer rows.Close()

	var alarms []Alarm
	for rows.Next() {
		var alarm Alarm
		err := rows.Scan(&alarm.ID, &alarm.PLC, &alarm.TagName, &alarm.AlarmType,
			&alarm.Priority, &alarm.Message, &alarm.Value, &alarm.AlarmTime,
			&alarm.IsActive, &alarm.AckTime, &alarm.AckBy, &alarm.ClearedTime, &alarm.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan alarm row: %w", err)
		}
		alarms = append(alarms, alarm)
	}

	return alarms, nil
}

// GetStateTransitionsByDate returns state transitions for a specific date and PLC
func (db *DB) GetStateTransitionsByDate(plc, date string) ([]StateTransition, error) {
	query := `
		SELECT id, date, plc, tag_name, message, on_time, off_time, duration_seconds, created_at
		FROM state_transitions 
		WHERE plc = ? AND date = ?
		ORDER BY on_time ASC
	`

	rows, err := db.conn.Query(query, plc, date)
	if err != nil {
		return nil, fmt.Errorf("failed to query state transitions: %w", err)
	}
	defer rows.Close()

	var transitions []StateTransition
	for rows.Next() {
		var st StateTransition
		err := rows.Scan(&st.ID, &st.Date, &st.PLC, &st.TagName, &st.Message,
			&st.OnTime, &st.OffTime, &st.DurationSeconds, &st.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan state transition row: %w", err)
		}
		transitions = append(transitions, st)
	}

	return transitions, nil
}

// AcknowledgeAlarm acknowledges an alarm
func (db *DB) AcknowledgeAlarm(alarmID int, ackBy, comment string) error {
	tx, err := db.conn.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Update alarm with acknowledgment info
	ackTime := time.Now()
	updateQuery := `UPDATE alarms SET ack_time = ?, ack_by = ? WHERE id = ?`
	_, err = tx.Exec(updateQuery, ackTime, ackBy, alarmID)
	if err != nil {
		return fmt.Errorf("failed to update alarm acknowledgment: %w", err)
	}

	// Insert acknowledgment record
	insertQuery := `
		INSERT INTO alarm_acknowledgments (alarm_id, ack_by, ack_time, comment)
		VALUES (?, ?, ?, ?)
	`
	_, err = tx.Exec(insertQuery, alarmID, ackBy, ackTime, comment)
	if err != nil {
		return fmt.Errorf("failed to insert acknowledgment: %w", err)
	}

	return tx.Commit()
}

// ClearAlarm marks an alarm as cleared
func (db *DB) ClearAlarm(alarmID int) error {
	query := `UPDATE alarms SET is_active = 0, cleared_time = CURRENT_TIMESTAMP WHERE id = ?`
	_, err := db.conn.Exec(query, alarmID)
	if err != nil {
		return fmt.Errorf("failed to clear alarm: %w", err)
	}
	return nil
}

// GetShiftReport generates a report for a specific shift
func (db *DB) GetShiftReport(plc string, startTime, endTime time.Time) (map[string]interface{}, error) {
	// Get state transitions for the shift
	query := `
		SELECT tag_name, COUNT(*) as occurrences, SUM(duration_seconds) as total_duration
		FROM state_transitions 
		WHERE plc = ? AND on_time >= ? AND off_time <= ?
		GROUP BY tag_name
		ORDER BY total_duration DESC
	`

	rows, err := db.conn.Query(query, plc, startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("failed to query shift data: %w", err)
	}
	defer rows.Close()

	var summaries []map[string]interface{}
	for rows.Next() {
		var tagName string
		var occurrences int
		var totalDuration float64

		err := rows.Scan(&tagName, &occurrences, &totalDuration)
		if err != nil {
			return nil, fmt.Errorf("failed to scan shift row: %w", err)
		}

		summaries = append(summaries, map[string]interface{}{
			"tag_name":       tagName,
			"occurrences":    occurrences,
			"total_duration": totalDuration,
			"avg_duration":   totalDuration / float64(occurrences),
		})
	}

	// Get alarm count for the shift
	alarmQuery := `
		SELECT COUNT(*) as alarm_count
		FROM alarms 
		WHERE plc = ? AND alarm_time >= ? AND alarm_time <= ?
	`

	var alarmCount int
	err = db.conn.QueryRow(alarmQuery, plc, startTime, endTime).Scan(&alarmCount)
	if err != nil {
		return nil, fmt.Errorf("failed to query alarm count: %w", err)
	}

	report := map[string]interface{}{
		"plc":            plc,
		"shift_start":    startTime,
		"shift_end":      endTime,
		"duration_hours": endTime.Sub(startTime).Hours(),
		"tag_summaries":  summaries,
		"total_alarms":   alarmCount,
		"generated_at":   time.Now(),
	}

	return report, nil
}

// InsertCurrentProduction stores current production snapshot
func (db *DB) InsertCurrentProduction(cp *CurrentProduction) error {
	query := `
		INSERT INTO current_production (
			timestamp, shift_day_index, vp1_day_shift_runtime, vp1_day_shift_downtime, 
			vp1_day_shift_pouches, vp1_night_shift_runtime, vp1_night_shift_downtime, 
			vp1_night_shift_pouches, vp2_day_shift_runtime, vp2_day_shift_downtime,
			vp2_day_shift_pouches, vp2_night_shift_runtime, vp2_night_shift_downtime,
			vp2_night_shift_pouches, vp1_running, vp1_stopped, vp2_running, vp2_stopped
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := db.conn.Exec(query,
		cp.Timestamp, cp.ShiftDayIndex, cp.VP1_DayShiftRuntime, cp.VP1_DayShiftDowntime,
		cp.VP1_DayShiftPouches, cp.VP1_NightShiftRuntime, cp.VP1_NightShiftDowntime,
		cp.VP1_NightShiftPouches, cp.VP2_DayShiftRuntime, cp.VP2_DayShiftDowntime,
		cp.VP2_DayShiftPouches, cp.VP2_NightShiftRuntime, cp.VP2_NightShiftDowntime,
		cp.VP2_NightShiftPouches, cp.VP1_Running, cp.VP1_Stopped, cp.VP2_Running, cp.VP2_Stopped,
	)

	if err != nil {
		return fmt.Errorf("failed to insert current production: %w", err)
	}
	return nil
}

// InsertProductionDay stores completed production day totals
func (db *DB) InsertProductionDay(pd *ProductionDay) error {
	query := `
		INSERT OR REPLACE INTO production_days (
			date, shift_day_index, vp1_day_shift_runtime, vp1_day_shift_downtime,
			vp1_day_shift_pouches, vp1_night_shift_runtime, vp1_night_shift_downtime,
			vp1_night_shift_pouches, vp2_day_shift_runtime, vp2_day_shift_downtime,
			vp2_day_shift_pouches, vp2_night_shift_runtime, vp2_night_shift_downtime,
			vp2_night_shift_pouches, total_runtime, total_downtime, total_pouches,
			efficiency_percent, pouches_per_hour
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := db.conn.Exec(query,
		pd.Date, pd.ShiftDayIndex, pd.VP1_DayShiftRuntime, pd.VP1_DayShiftDowntime,
		pd.VP1_DayShiftPouches, pd.VP1_NightShiftRuntime, pd.VP1_NightShiftDowntime,
		pd.VP1_NightShiftPouches, pd.VP2_DayShiftRuntime, pd.VP2_DayShiftDowntime,
		pd.VP2_DayShiftPouches, pd.VP2_NightShiftRuntime, pd.VP2_NightShiftDowntime,
		pd.VP2_NightShiftPouches, pd.TotalRuntime, pd.TotalDowntime, pd.TotalPouches,
		pd.EfficiencyPercent, pd.PouchesPerHour,
	)

	if err != nil {
		return fmt.Errorf("failed to insert production day: %w", err)
	}
	return nil
}

// GetCurrentProduction returns the latest production snapshot
func (db *DB) GetCurrentProduction() (*CurrentProduction, error) {
	query := `
		SELECT timestamp, shift_day_index, vp1_day_shift_runtime, vp1_day_shift_downtime,
			   vp1_day_shift_pouches, vp1_night_shift_runtime, vp1_night_shift_downtime,
			   vp1_night_shift_pouches, vp2_day_shift_pouches, vp2_night_shift_pouches,
			   vp1_running, vp1_stopped, vp2_running, vp2_stopped
		FROM current_production 
		ORDER BY timestamp DESC 
		LIMIT 1
	`

	row := db.conn.QueryRow(query)
	cp := &CurrentProduction{}

	err := row.Scan(
		&cp.Timestamp, &cp.ShiftDayIndex, &cp.VP1_DayShiftRuntime, &cp.VP1_DayShiftDowntime,
		&cp.VP1_DayShiftPouches, &cp.VP1_NightShiftRuntime, &cp.VP1_NightShiftDowntime,
		&cp.VP1_NightShiftPouches, &cp.VP2_DayShiftPouches, &cp.VP2_NightShiftPouches,
		&cp.VP1_Running, &cp.VP1_Stopped, &cp.VP2_Running, &cp.VP2_Stopped,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // No current production data
		}
		return nil, fmt.Errorf("failed to get current production: %w", err)
	}

	return cp, nil
}

// GetProductionDays returns production days within date range
func (db *DB) GetProductionDays(startDate, endDate string) ([]*ProductionDay, error) {
	query := `
		SELECT id, date, shift_day_index, vp1_day_shift_runtime, vp1_day_shift_downtime,
			   vp1_day_shift_pouches, vp1_night_shift_runtime, vp1_night_shift_downtime,
			   vp1_night_shift_pouches, vp2_day_shift_pouches, vp2_night_shift_pouches,
			   total_runtime, total_downtime, total_pouches, efficiency_percent, 
			   pouches_per_hour, created_at
		FROM production_days 
		WHERE date >= ? AND date <= ?
		ORDER BY date DESC
	`

	rows, err := db.conn.Query(query, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to query production days: %w", err)
	}
	defer rows.Close()

	var productionDays []*ProductionDay
	for rows.Next() {
		pd := &ProductionDay{}
		err := rows.Scan(
			&pd.ID, &pd.Date, &pd.ShiftDayIndex, &pd.VP1_DayShiftRuntime, &pd.VP1_DayShiftDowntime,
			&pd.VP1_DayShiftPouches, &pd.VP1_NightShiftRuntime, &pd.VP1_NightShiftDowntime,
			&pd.VP1_NightShiftPouches, &pd.VP2_DayShiftPouches, &pd.VP2_NightShiftPouches,
			&pd.TotalRuntime, &pd.TotalDowntime, &pd.TotalPouches, &pd.EfficiencyPercent,
			&pd.PouchesPerHour, &pd.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan production day: %w", err)
		}
		productionDays = append(productionDays, pd)
	}

	return productionDays, nil
}

// InsertDowntimeEvent records equipment downtime
func (db *DB) InsertDowntimeEvent(de *DowntimeEvent) (int, error) {
	query := `
		INSERT INTO downtime_events (
			production_day_id, equipment, start_time, end_time, duration_seconds,
			cause_alarm_id, cause_description, category, production_impact, shift_type
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	result, err := db.conn.Exec(query,
		de.ProductionDayID, de.Equipment, de.StartTime, de.EndTime, de.DurationSeconds,
		de.CauseAlarmID, de.CauseDescription, de.Category, de.ProductionImpact, de.ShiftType,
	)

	if err != nil {
		return 0, fmt.Errorf("failed to insert downtime event: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get downtime event ID: %w", err)
	}

	return int(id), nil
}

// GetDowntimeEventsByDay returns downtime events for a production day
func (db *DB) GetDowntimeEventsByDay(productionDayID int) ([]*DowntimeEvent, error) {
	query := `
		SELECT id, production_day_id, equipment, start_time, end_time, duration_seconds,
			   cause_alarm_id, cause_description, category, production_impact, shift_type, created_at
		FROM downtime_events 
		WHERE production_day_id = ?
		ORDER BY start_time
	`

	rows, err := db.conn.Query(query, productionDayID)
	if err != nil {
		return nil, fmt.Errorf("failed to query downtime events: %w", err)
	}
	defer rows.Close()

	var events []*DowntimeEvent
	for rows.Next() {
		de := &DowntimeEvent{}
		err := rows.Scan(
			&de.ID, &de.ProductionDayID, &de.Equipment, &de.StartTime, &de.EndTime,
			&de.DurationSeconds, &de.CauseAlarmID, &de.CauseDescription, &de.Category,
			&de.ProductionImpact, &de.ShiftType, &de.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan downtime event: %w", err)
		}
		events = append(events, de)
	}

	return events, nil
}

// CleanupCurrentProduction removes old production snapshots (keep last 1000)
func (db *DB) CleanupCurrentProduction() error {
	query := `
		DELETE FROM current_production 
		WHERE id NOT IN (
			SELECT id FROM current_production 
			ORDER BY timestamp DESC 
			LIMIT 1000
		)
	`

	_, err := db.conn.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to cleanup current production: %w", err)
	}
	return nil
}
