package database

import (
	"database/sql"
	"fmt"
	"log"
	"strings"
	"time"

	"downtime_tracker/models"

	_ "github.com/lib/pq"
	_ "modernc.org/sqlite"
)

// Database wraps the database connection
type Database struct {
	DB     *sql.DB // Exported for direct query access in API handlers
	driver string  // "sqlite" or "postgres"
}

// NewDatabase creates a new database connection and initializes schema.
// driver is "sqlite" (default) or "postgres".
// dsn is the file path for sqlite or a PostgreSQL connection string for postgres.
func NewDatabase(driver, dsn string) (*Database, error) {
	if driver == "" {
		driver = "sqlite"
	}

	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if driver == "sqlite" {
		// SQLite-specific configuration
		if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
			return nil, fmt.Errorf("failed to enable foreign keys: %w", err)
		}
		if _, err := db.Exec("PRAGMA journal_mode = WAL"); err != nil {
			return nil, fmt.Errorf("failed to enable WAL mode: %w", err)
		}
		if _, err := db.Exec("PRAGMA busy_timeout = 5000"); err != nil {
			return nil, fmt.Errorf("failed to set busy timeout: %w", err)
		}
		db.SetMaxOpenConns(1)
		db.SetMaxIdleConns(1)
	} else {
		// PostgreSQL: allow a small connection pool
		db.SetMaxOpenConns(5)
		db.SetMaxIdleConns(2)
	}

	database := &Database{DB: db, driver: driver}

	if err := database.initSchema(); err != nil {
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	if err := database.runMigrations(); err != nil {
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	log.Printf("Database initialized successfully (driver: %s)", driver)
	return database, nil
}

// Rebind converts SQLite-style ? placeholders to PostgreSQL $1, $2, ... notation.
// For SQLite the query is returned unchanged.
func (d *Database) Rebind(query string) string {
	if d.driver != "postgres" {
		return query
	}
	n := 0
	var b strings.Builder
	for i := 0; i < len(query); i++ {
		if query[i] == '?' {
			n++
			b.WriteString(fmt.Sprintf("$%d", n))
		} else {
			b.WriteByte(query[i])
		}
	}
	return b.String()
}

// execAndGetID executes an INSERT and returns the new row id.
// For PostgreSQL, RETURNING id is appended automatically.
// For SQLite, LastInsertId is used.
func (d *Database) execAndGetID(query string, args ...interface{}) (int64, error) {
	if d.driver == "postgres" {
		var id int64
		err := d.DB.QueryRow(d.Rebind(query)+" RETURNING id", args...).Scan(&id)
		return id, err
	}
	result, err := d.DB.Exec(d.Rebind(query), args...)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

// initSchema creates all necessary tables and indexes
func (d *Database) initSchema() error {
	var schema string
	if d.driver == "postgres" {
		schema = `
		CREATE TABLE IF NOT EXISTS downtime_events (
			id SERIAL PRIMARY KEY,
			equipment_name TEXT NOT NULL,
			stoppage_start_time TIMESTAMP NOT NULL,
			stoppage_end_time TIMESTAMP,
			duration_seconds INTEGER,
			shift_day INTEGER,
			shift_type TEXT,
			shift_date DATE,
			reason_category TEXT,
			reason_detail TEXT,
			reason_comment TEXT,
			operator_name TEXT,
			reason_entry_time TIMESTAMP,
			acknowledgment_source TEXT DEFAULT 'manual',
			status TEXT DEFAULT 'open',
			acknowledged BOOLEAN DEFAULT FALSE,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);
		CREATE INDEX IF NOT EXISTS idx_downtime_equipment ON downtime_events(equipment_name);
		CREATE INDEX IF NOT EXISTS idx_downtime_date ON downtime_events(shift_date);
		CREATE INDEX IF NOT EXISTS idx_downtime_status ON downtime_events(status);
		CREATE INDEX IF NOT EXISTS idx_downtime_acknowledged ON downtime_events(acknowledged);
		CREATE INDEX IF NOT EXISTS idx_downtime_shift ON downtime_events(shift_day, shift_type);
		CREATE INDEX IF NOT EXISTS idx_downtime_start_time ON downtime_events(stoppage_start_time);

		CREATE TABLE IF NOT EXISTS downtime_reasons (
			id SERIAL PRIMARY KEY,
			category TEXT NOT NULL,
			reason TEXT NOT NULL,
			description TEXT,
			display_order INTEGER,
			reason_code INTEGER,
			enabled BOOLEAN DEFAULT TRUE,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(category, reason)
		);
		CREATE INDEX IF NOT EXISTS idx_reasons_category ON downtime_reasons(category);
		CREATE INDEX IF NOT EXISTS idx_reasons_enabled ON downtime_reasons(enabled);

		CREATE TABLE IF NOT EXISTS daily_downtime_reports (
			id SERIAL PRIMARY KEY,
			report_date DATE NOT NULL UNIQUE,
			shift_day INTEGER,
			vp1_total_downtime_seconds INTEGER,
			vp1_stoppage_count INTEGER,
			vp1_avg_duration_seconds INTEGER,
			vp2_total_downtime_seconds INTEGER,
			vp2_stoppage_count INTEGER,
			vp2_avg_duration_seconds INTEGER,
			acknowledged_count INTEGER,
			unacknowledged_count INTEGER,
			acknowledgment_rate REAL,
			top_reasons_json TEXT,
			generated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);
		CREATE INDEX IF NOT EXISTS idx_reports_date ON daily_downtime_reports(report_date);

		CREATE TABLE IF NOT EXISTS hmps_daily_reports (
			id SERIAL PRIMARY KEY,
			production_date TEXT NOT NULL UNIQUE,
			shift_day_index INTEGER NOT NULL DEFAULT 0,
			recipe_name TEXT NOT NULL DEFAULT '',
			ds_cases INTEGER NOT NULL DEFAULT 0,
			ds_pouch_infeed INTEGER NOT NULL DEFAULT 0,
			ds_running_seconds INTEGER NOT NULL DEFAULT 0,
			ds_idle_seconds INTEGER NOT NULL DEFAULT 0,
			ds_down_seconds INTEGER NOT NULL DEFAULT 0,
			ds_rate_per_hour REAL NOT NULL DEFAULT 0.0,
			ns_cases INTEGER NOT NULL DEFAULT 0,
			ns_pouch_infeed INTEGER NOT NULL DEFAULT 0,
			ns_running_seconds INTEGER NOT NULL DEFAULT 0,
			ns_idle_seconds INTEGER NOT NULL DEFAULT 0,
			ns_down_seconds INTEGER NOT NULL DEFAULT 0,
			ns_rate_per_hour REAL NOT NULL DEFAULT 0.0,
			recorded_at TEXT NOT NULL,
			snapshot_trigger TEXT NOT NULL DEFAULT 'auto'
		);
		CREATE INDEX IF NOT EXISTS idx_hmps_reports_date ON hmps_daily_reports(production_date);
		`
	} else {
		schema = `
		CREATE TABLE IF NOT EXISTS downtime_events (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			equipment_name TEXT NOT NULL,
			stoppage_start_time TIMESTAMP NOT NULL,
			stoppage_end_time TIMESTAMP,
			duration_seconds INTEGER,
			shift_day INTEGER,
			shift_type TEXT,
			shift_date DATE,
			reason_category TEXT,
			reason_detail TEXT,
			reason_comment TEXT,
			operator_name TEXT,
			reason_entry_time TIMESTAMP,
			acknowledgment_source TEXT DEFAULT 'manual',
			status TEXT DEFAULT 'open',
			acknowledged BOOLEAN DEFAULT 0,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);
		CREATE INDEX IF NOT EXISTS idx_downtime_equipment ON downtime_events(equipment_name);
		CREATE INDEX IF NOT EXISTS idx_downtime_date ON downtime_events(shift_date);
		CREATE INDEX IF NOT EXISTS idx_downtime_status ON downtime_events(status);
		CREATE INDEX IF NOT EXISTS idx_downtime_acknowledged ON downtime_events(acknowledged);
		CREATE INDEX IF NOT EXISTS idx_downtime_shift ON downtime_events(shift_day, shift_type);
		CREATE INDEX IF NOT EXISTS idx_downtime_start_time ON downtime_events(stoppage_start_time);

		CREATE TABLE IF NOT EXISTS downtime_reasons (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			category TEXT NOT NULL,
			reason TEXT NOT NULL,
			description TEXT,
			display_order INTEGER,
			reason_code INTEGER,
			enabled BOOLEAN DEFAULT 1,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(category, reason)
		);
		CREATE INDEX IF NOT EXISTS idx_reasons_category ON downtime_reasons(category);
		CREATE INDEX IF NOT EXISTS idx_reasons_enabled ON downtime_reasons(enabled);

		CREATE TABLE IF NOT EXISTS daily_downtime_reports (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			report_date DATE NOT NULL UNIQUE,
			shift_day INTEGER,
			vp1_total_downtime_seconds INTEGER,
			vp1_stoppage_count INTEGER,
			vp1_avg_duration_seconds INTEGER,
			vp2_total_downtime_seconds INTEGER,
			vp2_stoppage_count INTEGER,
			vp2_avg_duration_seconds INTEGER,
			acknowledged_count INTEGER,
			unacknowledged_count INTEGER,
			acknowledgment_rate REAL,
			top_reasons_json TEXT,
			generated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);
		CREATE INDEX IF NOT EXISTS idx_reports_date ON daily_downtime_reports(report_date);

		CREATE TABLE IF NOT EXISTS hmps_daily_reports (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			production_date TEXT NOT NULL UNIQUE,
			shift_day_index INTEGER NOT NULL DEFAULT 0,
			recipe_name TEXT NOT NULL DEFAULT '',
			ds_cases INTEGER NOT NULL DEFAULT 0,
			ds_pouch_infeed INTEGER NOT NULL DEFAULT 0,
			ds_running_seconds INTEGER NOT NULL DEFAULT 0,
			ds_idle_seconds INTEGER NOT NULL DEFAULT 0,
			ds_down_seconds INTEGER NOT NULL DEFAULT 0,
			ds_rate_per_hour REAL NOT NULL DEFAULT 0.0,
			ns_cases INTEGER NOT NULL DEFAULT 0,
			ns_pouch_infeed INTEGER NOT NULL DEFAULT 0,
			ns_running_seconds INTEGER NOT NULL DEFAULT 0,
			ns_idle_seconds INTEGER NOT NULL DEFAULT 0,
			ns_down_seconds INTEGER NOT NULL DEFAULT 0,
			ns_rate_per_hour REAL NOT NULL DEFAULT 0.0,
			recorded_at TEXT NOT NULL,
			snapshot_trigger TEXT NOT NULL DEFAULT 'auto'
		);
		CREATE INDEX IF NOT EXISTS idx_hmps_reports_date ON hmps_daily_reports(production_date);
		`
	}

	_, err := d.DB.Exec(schema)
	return err
}

// runMigrations applies database migrations for existing databases
func (d *Database) runMigrations() error {
	log.Println("Running database migrations...")

	// Migration 1: Add reason_code column to downtime_reasons if it doesn't exist
	if err := d.addColumnIfNotExists("downtime_reasons", "reason_code", "INTEGER"); err != nil {
		return fmt.Errorf("migration failed (reason_code): %w", err)
	}

	// Migration 2: Add acknowledgment_source column to downtime_events if it doesn't exist
	if err := d.addColumnIfNotExists("downtime_events", "acknowledgment_source", "TEXT DEFAULT 'manual'"); err != nil {
		return fmt.Errorf("migration failed (acknowledgment_source): %w", err)
	}

	// Migration 3: Create index on reason_code if table exists and column was added
	_, err := d.DB.Exec("CREATE INDEX IF NOT EXISTS idx_reasons_code ON downtime_reasons(reason_code)")
	if err != nil {
		log.Printf("Warning: Could not create index on reason_code: %v", err)
	}

	// Migration 4: Add machine_id to downtime_events (additive; existing PCH01 rows default to 'PCH01')
	if err := d.addColumnIfNotExists("downtime_events", "machine_id", "TEXT DEFAULT 'PCH01'"); err != nil {
		return fmt.Errorf("migration failed (machine_id): %w", err)
	}

	log.Println("Database migrations completed successfully")
	return nil
}

// addColumnIfNotExists checks if a column exists in a table and adds it if not
func (d *Database) addColumnIfNotExists(tableName, columnName, columnDef string) error {
	var columnExists bool

	if d.driver == "postgres" {
		var count int
		err := d.DB.QueryRow(
			"SELECT COUNT(*) FROM information_schema.columns WHERE table_name=$1 AND column_name=$2",
			tableName, columnName,
		).Scan(&count)
		if err != nil {
			return fmt.Errorf("failed to query column info: %w", err)
		}
		columnExists = count > 0
	} else {
		// SQLite: use PRAGMA table_info
		query := fmt.Sprintf("PRAGMA table_info(%s)", tableName)
		rows, err := d.DB.Query(query)
		if err != nil {
			return fmt.Errorf("failed to query table info: %w", err)
		}
		defer rows.Close()

		for rows.Next() {
			var cid int
			var name, dtype string
			var notNull, dfltValue, pk interface{}
			if err := rows.Scan(&cid, &name, &dtype, &notNull, &dfltValue, &pk); err != nil {
				return fmt.Errorf("failed to scan table info: %w", err)
			}
			if name == columnName {
				columnExists = true
				break
			}
		}
	}

	if !columnExists {
		alterSQL := fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", tableName, columnName, columnDef)
		log.Printf("Adding column %s to table %s", columnName, tableName)
		if _, err := d.DB.Exec(alterSQL); err != nil {
			return fmt.Errorf("failed to add column %s: %w", columnName, err)
		}
		log.Printf("Successfully added column %s to table %s", columnName, tableName)
	} else {
		log.Printf("Column %s already exists in table %s (skipping)", columnName, tableName)
	}

	return nil
}

// InsertDowntimeEvent creates a new downtime event record
func (d *Database) InsertDowntimeEvent(event *models.DowntimeEvent) (int64, error) {
	query := `
		INSERT INTO downtime_events (
			equipment_name, stoppage_start_time, shift_day, shift_type, shift_date,
			status, acknowledged, machine_id, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	machineID := event.MachineID
	if machineID == "" {
		machineID = "PCH01"
	}

	id, err := d.execAndGetID(query,
		event.EquipmentName,
		event.StoppageStartTime,
		event.ShiftDay,
		event.ShiftType,
		event.ShiftDate,
		event.Status,
		event.Acknowledged,
		machineID,
		time.Now(),
		time.Now(),
	)

	if err != nil {
		return 0, fmt.Errorf("failed to insert downtime event: %w", err)
	}

	log.Printf("Created downtime event ID %d for %s at %s", id, event.EquipmentName, event.StoppageStartTime.Format("15:04:05"))
	return id, nil
}

// UpdateDowntimeEventEnd updates a downtime event when stoppage ends
func (d *Database) UpdateDowntimeEventEnd(eventID int64, endTime time.Time, durationSeconds int) error {
	query := `
		UPDATE downtime_events 
		SET stoppage_end_time = ?,
		    duration_seconds = ?,
		    status = 'closed',
		    updated_at = ?
		WHERE id = ?
	`

	_, err := d.DB.Exec(d.Rebind(query), endTime, durationSeconds, time.Now(), eventID)
	if err != nil {
		return fmt.Errorf("failed to update downtime event end: %w", err)
	}

	log.Printf("Updated downtime event ID %d: ended at %s, duration %d seconds", eventID, endTime.Format("15:04:05"), durationSeconds)
	return nil
}

// DeleteDowntimeEvent removes a downtime event from the database
func (d *Database) DeleteDowntimeEvent(eventID int64) error {
	query := `DELETE FROM downtime_events WHERE id = ?`

	result, err := d.DB.Exec(d.Rebind(query), eventID)
	if err != nil {
		return fmt.Errorf("failed to delete downtime event: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("no event found with ID %d", eventID)
	}

	log.Printf("Deleted downtime event ID %d", eventID)
	return nil
}

// AcknowledgeDowntimeEvent updates a downtime event with operator-provided reason
func (d *Database) AcknowledgeDowntimeEvent(ack *models.ReasonAcknowledgment) error {
	query := `
		UPDATE downtime_events 
		SET reason_category = ?,
		    reason_detail = ?,
		    reason_comment = ?,
		    operator_name = ?,
		    reason_entry_time = ?,
		    acknowledged = true,
		    status = CASE WHEN stoppage_end_time IS NULL THEN 'acknowledged' ELSE 'closed' END,
		    updated_at = ?
		WHERE id = ?
	`

	_, err := d.DB.Exec(d.Rebind(query),
		ack.ReasonCategory,
		ack.ReasonDetail,
		ack.ReasonComment,
		ack.OperatorName,
		time.Now(),
		time.Now(),
		ack.EventID,
	)

	if err != nil {
		return fmt.Errorf("failed to acknowledge downtime event: %w", err)
	}

	log.Printf("Acknowledged downtime event ID %d: %s - %s by %s",
		ack.EventID, ack.ReasonCategory, ack.ReasonDetail, ack.OperatorName)
	return nil
}

// GetActiveStoppages returns stoppages where the machine is currently stopped.
//
// Important: do not rely solely on the status string here, because an event can be
// acknowledged while it is still ongoing (stoppage_end_time IS NULL).
func (d *Database) GetActiveStoppages() ([]*models.DowntimeEvent, error) {
	query := `
		SELECT id, equipment_name, stoppage_start_time, stoppage_end_time,
		       duration_seconds, shift_day, shift_type, shift_date,
		       reason_category, reason_detail, reason_comment, operator_name,
		       reason_entry_time, status, acknowledged, created_at, updated_at,
		       COALESCE(machine_id, 'PCH01')
		FROM downtime_events
		WHERE stoppage_end_time IS NULL
		ORDER BY stoppage_start_time DESC
	`

	rows, err := d.DB.Query(d.Rebind(query))
	if err != nil {
		return nil, fmt.Errorf("failed to query active stoppages: %w", err)
	}
	defer rows.Close()

	return d.scanDowntimeEvents(rows)
}

// GetPendingAcknowledgment returns stoppages that are closed but have not been acknowledged
// with an operator reason, and lasted long enough to require one (>= HMI threshold).
// These are events where the machine has restarted but the reason was never entered.
func (d *Database) GetPendingAcknowledgment(hmiThresholdSeconds int) ([]*models.DowntimeEvent, error) {
	query := `
		SELECT id, equipment_name, stoppage_start_time, stoppage_end_time,
		       duration_seconds, shift_day, shift_type, shift_date,
		       reason_category, reason_detail, reason_comment, operator_name,
		       reason_entry_time, status, acknowledged, created_at, updated_at,
		       COALESCE(machine_id, 'PCH01')
		FROM downtime_events
		WHERE status = 'closed'
		  AND acknowledged = false
		  AND duration_seconds >= ?
		ORDER BY stoppage_start_time DESC
	`

	rows, err := d.DB.Query(d.Rebind(query), hmiThresholdSeconds)
	if err != nil {
		return nil, fmt.Errorf("failed to query pending acknowledgments: %w", err)
	}
	defer rows.Close()

	return d.scanDowntimeEvents(rows)
}

// GetRecentDowntime returns downtime events within specified hours
func (d *Database) GetRecentDowntime(hours int, equipment string) ([]*models.DowntimeEvent, error) {
	query := `
		SELECT id, equipment_name, stoppage_start_time, stoppage_end_time,
		       duration_seconds, shift_day, shift_type, shift_date,
		       reason_category, reason_detail, reason_comment, operator_name,
		       reason_entry_time, status, acknowledged, created_at, updated_at,
		       COALESCE(machine_id, 'PCH01')
		FROM downtime_events
		WHERE stoppage_start_time >= ?
	`

	cutoff := time.Now().Add(-time.Duration(hours) * time.Hour)
	args := []interface{}{cutoff}

	if equipment != "" {
		query += " AND equipment_name = ?"
		args = append(args, equipment)
	}

	query += " ORDER BY stoppage_start_time DESC"

	rows, err := d.DB.Query(d.Rebind(query), args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query recent downtime: %w", err)
	}
	defer rows.Close()

	return d.scanDowntimeEvents(rows)
}

// GetDowntimeEventsByDate returns downtime events whose shift_date matches the given YYYY-MM-DD.
// limit <= 0 means no limit.
func (d *Database) GetDowntimeEventsByDate(date string, limit int) ([]*models.DowntimeEvent, error) {
	query := `
		SELECT id, equipment_name, stoppage_start_time, stoppage_end_time,
		       duration_seconds, shift_day, shift_type, shift_date,
		       reason_category, reason_detail, reason_comment, operator_name,
		       reason_entry_time, status, acknowledged, created_at, updated_at,
		       COALESCE(machine_id, 'PCH01')
		FROM downtime_events
		WHERE shift_date = ?
		ORDER BY stoppage_start_time DESC
	`
	if limit > 0 {
		query += fmt.Sprintf(" LIMIT %d", limit)
	}

	rows, err := d.DB.Query(d.Rebind(query), date)
	if err != nil {
		return nil, fmt.Errorf("failed to query events by date: %w", err)
	}
	defer rows.Close()

	return d.scanDowntimeEvents(rows)
}

// GetOpenStoppageForEquipment returns the most recent open stoppage for equipment
func (d *Database) GetOpenStoppageForEquipment(equipment string) (*models.DowntimeEvent, error) {
	query := `
		SELECT id, equipment_name, stoppage_start_time, stoppage_end_time,
		       duration_seconds, shift_day, shift_type, shift_date,
		       reason_category, reason_detail, reason_comment, operator_name,
		       reason_entry_time, status, acknowledged, created_at, updated_at,
		       COALESCE(machine_id, 'PCH01')
		FROM downtime_events
		WHERE equipment_name = ? AND stoppage_end_time IS NULL
		ORDER BY stoppage_start_time DESC
		LIMIT 1
	`

	rows, err := d.DB.Query(d.Rebind(query), equipment)
	if err != nil {
		return nil, fmt.Errorf("failed to query open stoppage: %w", err)
	}
	defer rows.Close()

	events, err := d.scanDowntimeEvents(rows)
	if err != nil {
		return nil, err
	}

	if len(events) == 0 {
		return nil, nil // No open stoppage
	}

	return events[0], nil
}

// scanDowntimeEvents scans SQL rows into DowntimeEvent structs
func (d *Database) scanDowntimeEvents(rows *sql.Rows) ([]*models.DowntimeEvent, error) {
	var events []*models.DowntimeEvent

	for rows.Next() {
		event := &models.DowntimeEvent{}
		err := rows.Scan(
			&event.ID,
			&event.EquipmentName,
			&event.StoppageStartTime,
			&event.StoppageEndTime,
			&event.DurationSeconds,
			&event.ShiftDay,
			&event.ShiftType,
			&event.ShiftDate,
			&event.ReasonCategory,
			&event.ReasonDetail,
			&event.ReasonComment,
			&event.OperatorName,
			&event.ReasonEntryTime,
			&event.Status,
			&event.Acknowledged,
			&event.CreatedAt,
			&event.UpdatedAt,
			&event.MachineID,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan downtime event: %w", err)
		}

		events = append(events, event)
	}

	return events, nil
}

// GetAllReasons returns all downtime reasons organized by category
func (d *Database) GetAllReasons() (map[string][]models.DowntimeReason, error) {
	query := `
		SELECT id, category, reason, description, display_order, enabled, created_at
		FROM downtime_reasons
		WHERE enabled = true
		ORDER BY category, display_order
	`

	rows, err := d.DB.Query(d.Rebind(query))
	if err != nil {
		return nil, fmt.Errorf("failed to query reasons: %w", err)
	}
	defer rows.Close()

	reasonsByCategory := make(map[string][]models.DowntimeReason)

	for rows.Next() {
		var reason models.DowntimeReason
		err := rows.Scan(
			&reason.ID,
			&reason.Category,
			&reason.Reason,
			&reason.Description,
			&reason.DisplayOrder,
			&reason.Enabled,
			&reason.CreatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan reason: %w", err)
		}

		reasonsByCategory[reason.Category] = append(reasonsByCategory[reason.Category], reason)
	}

	return reasonsByCategory, nil
}

// InsertReason adds a new downtime reason to the master list
func (d *Database) InsertReason(category, reason, description string, displayOrder, reasonCode int) error {
	query := `
		INSERT INTO downtime_reasons (category, reason, description, display_order, reason_code, enabled)
		VALUES (?, ?, ?, ?, ?, true)
	`

	_, err := d.DB.Exec(d.Rebind(query), category, reason, description, displayOrder, reasonCode)
	if err != nil {
		return fmt.Errorf("failed to insert reason: %w", err)
	}

	return nil
}

// GetReasonByCode retrieves a reason by its reason_code
func (d *Database) GetReasonByCode(reasonCode int) (category, reason string, err error) {
	query := `
		SELECT category, reason
		FROM downtime_reasons
		WHERE reason_code = ? AND enabled = true
		LIMIT 1
	`

	err = d.DB.QueryRow(d.Rebind(query), reasonCode).Scan(&category, &reason)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", "", fmt.Errorf("no reason found for code %d", reasonCode)
		}
		return "", "", fmt.Errorf("failed to get reason by code: %w", err)
	}

	return category, reason, nil
}

// UpdateEventWithHMIData updates an existing event with HMI-provided acknowledgment data
func (d *Database) UpdateEventWithHMIData(eventID int64, category, reason, operator, source string) error {
	query := `
		UPDATE downtime_events
		SET reason_category = ?,
		    reason_detail = ?,
		    operator_name = ?,
		    acknowledged = true,
		    reason_entry_time = CURRENT_TIMESTAMP,
		    acknowledgment_source = ?,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`

	result, err := d.DB.Exec(d.Rebind(query), category, reason, operator, source, eventID)
	if err != nil {
		return fmt.Errorf("failed to update event with HMI data: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("no event found with ID %d", eventID)
	}

	return nil
}

// Close closes the database connection
func (d *Database) Close() error {
	return d.DB.Close()
}

// ─── HMPS daily production report functions ───────────────────────────────────

// HMPSReportRow is the raw struct used for DB reads/writes.
type HMPSReportRow struct {
	ProductionDate   string
	ShiftDayIndex    int
	RecipeName       string
	DSCases          int64
	DSPouchInfeed    int64
	DSRunningSeconds int64
	DSIdleSeconds    int64
	DSDownSeconds    int64
	DSRatePerHour    float64
	NSCases          int64
	NSPouchInfeed    int64
	NSRunningSeconds int64
	NSIdleSeconds    int64
	NSDownSeconds    int64
	NSRatePerHour    float64
	RecordedAt       string
	SnapshotTrigger  string
}

// UpsertHMPSReport inserts or replaces a daily HMPS production snapshot.
func (d *Database) UpsertHMPSReport(r HMPSReportRow) error {
	query := `INSERT INTO hmps_daily_reports
		(production_date, shift_day_index, recipe_name,
		 ds_cases, ds_pouch_infeed, ds_running_seconds, ds_idle_seconds, ds_down_seconds, ds_rate_per_hour,
		 ns_cases, ns_pouch_infeed, ns_running_seconds, ns_idle_seconds, ns_down_seconds, ns_rate_per_hour,
		 recorded_at, snapshot_trigger)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(production_date) DO UPDATE SET
			shift_day_index=excluded.shift_day_index,
			recipe_name=excluded.recipe_name,
			ds_cases=excluded.ds_cases,
			ds_pouch_infeed=excluded.ds_pouch_infeed,
			ds_running_seconds=excluded.ds_running_seconds,
			ds_idle_seconds=excluded.ds_idle_seconds,
			ds_down_seconds=excluded.ds_down_seconds,
			ds_rate_per_hour=excluded.ds_rate_per_hour,
			ns_cases=excluded.ns_cases,
			ns_pouch_infeed=excluded.ns_pouch_infeed,
			ns_running_seconds=excluded.ns_running_seconds,
			ns_idle_seconds=excluded.ns_idle_seconds,
			ns_down_seconds=excluded.ns_down_seconds,
			ns_rate_per_hour=excluded.ns_rate_per_hour,
			recorded_at=excluded.recorded_at,
			snapshot_trigger=excluded.snapshot_trigger`
	_, err := d.DB.Exec(d.Rebind(query),
		r.ProductionDate, r.ShiftDayIndex, r.RecipeName,
		r.DSCases, r.DSPouchInfeed, r.DSRunningSeconds, r.DSIdleSeconds, r.DSDownSeconds, r.DSRatePerHour,
		r.NSCases, r.NSPouchInfeed, r.NSRunningSeconds, r.NSIdleSeconds, r.NSDownSeconds, r.NSRatePerHour,
		r.RecordedAt, r.SnapshotTrigger,
	)
	return err
}

// GetHMPSReport returns the stored report for a single date, or nil if not found.
func (d *Database) GetHMPSReport(date string) (*HMPSReportRow, error) {
	query := `SELECT
		production_date, shift_day_index, recipe_name,
		ds_cases, ds_pouch_infeed, ds_running_seconds, ds_idle_seconds, ds_down_seconds, ds_rate_per_hour,
		ns_cases, ns_pouch_infeed, ns_running_seconds, ns_idle_seconds, ns_down_seconds, ns_rate_per_hour,
		recorded_at, snapshot_trigger
		FROM hmps_daily_reports WHERE production_date = ?`
	row := d.DB.QueryRow(d.Rebind(query), date)

	var r HMPSReportRow
	err := row.Scan(
		&r.ProductionDate, &r.ShiftDayIndex, &r.RecipeName,
		&r.DSCases, &r.DSPouchInfeed, &r.DSRunningSeconds, &r.DSIdleSeconds, &r.DSDownSeconds, &r.DSRatePerHour,
		&r.NSCases, &r.NSPouchInfeed, &r.NSRunningSeconds, &r.NSIdleSeconds, &r.NSDownSeconds, &r.NSRatePerHour,
		&r.RecordedAt, &r.SnapshotTrigger,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// GetHMPSReportsRange returns stored reports between start and end dates inclusive.
func (d *Database) GetHMPSReportsRange(start, end string) ([]HMPSReportRow, error) {
	query := `SELECT
		production_date, shift_day_index, recipe_name,
		ds_cases, ds_pouch_infeed, ds_running_seconds, ds_idle_seconds, ds_down_seconds, ds_rate_per_hour,
		ns_cases, ns_pouch_infeed, ns_running_seconds, ns_idle_seconds, ns_down_seconds, ns_rate_per_hour,
		recorded_at, snapshot_trigger
		FROM hmps_daily_reports
		WHERE production_date >= ? AND production_date <= ?
		ORDER BY production_date ASC`
	rows, err := d.DB.Query(d.Rebind(query), start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reports []HMPSReportRow
	for rows.Next() {
		var r HMPSReportRow
		if err := rows.Scan(
			&r.ProductionDate, &r.ShiftDayIndex, &r.RecipeName,
			&r.DSCases, &r.DSPouchInfeed, &r.DSRunningSeconds, &r.DSIdleSeconds, &r.DSDownSeconds, &r.DSRatePerHour,
			&r.NSCases, &r.NSPouchInfeed, &r.NSRunningSeconds, &r.NSIdleSeconds, &r.NSDownSeconds, &r.NSRatePerHour,
			&r.RecordedAt, &r.SnapshotTrigger,
		); err != nil {
			return nil, err
		}
		reports = append(reports, r)
	}
	return reports, nil
}
