package services

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "modernc.org/sqlite"
)

// AlarmService handles alarm database operations for the dashboard
type AlarmService struct {
	db     *sql.DB
	dbPath string
}

// Alarm represents an alarm record from the database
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

// StateTransition represents a state transition record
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

// AlarmSummary provides alarm statistics
type AlarmSummary struct {
	TotalActive         int            `json:"total_active"`
	TotalUnacknowledged int            `json:"total_unacknowledged"`
	HighPriority        int            `json:"high_priority"`
	MediumPriority      int            `json:"medium_priority"`
	LowPriority         int            `json:"low_priority"`
	ByPLC               map[string]int `json:"by_plc"`
	RecentAlarms        []Alarm        `json:"recent_alarms"`
}

// NewAlarmService creates a new alarm service instance
func NewAlarmService(dbPath string) (*AlarmService, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open alarm database: %w", err)
	}

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping alarm database: %w", err)
	}

	service := &AlarmService{
		db:     db,
		dbPath: dbPath,
	}

	log.Printf("Alarm service connected to database: %s", dbPath)
	return service, nil
}

// Close closes the database connection
func (as *AlarmService) Close() error {
	if as.db != nil {
		return as.db.Close()
	}
	return nil
}

// GetActiveAlarms returns all active alarms
func (as *AlarmService) GetActiveAlarms() ([]Alarm, error) {
	query := `
		SELECT id, plc, tag_name, alarm_type, priority, message, value, alarm_time, 
			   is_active, ack_time, ack_by, cleared_time, created_at
		FROM alarms 
		WHERE is_active = 1 
		ORDER BY 
			CASE priority 
				WHEN 'High' THEN 1 
				WHEN 'Medium' THEN 2 
				WHEN 'Low' THEN 3 
				ELSE 4 
			END,
			alarm_time DESC
	`

	rows, err := as.db.Query(query)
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

// GetAlarmSummary returns a summary of alarm statistics
func (as *AlarmService) GetAlarmSummary() (*AlarmSummary, error) {
	summary := &AlarmSummary{
		ByPLC: make(map[string]int),
	}

	// Count active alarms
	countQuery := `
		SELECT 
			COUNT(*) as total_active,
			COUNT(CASE WHEN ack_time IS NULL THEN 1 END) as unacknowledged,
			COUNT(CASE WHEN priority = 'High' THEN 1 END) as high_priority,
			COUNT(CASE WHEN priority = 'Medium' THEN 1 END) as medium_priority,
			COUNT(CASE WHEN priority = 'Low' THEN 1 END) as low_priority
		FROM alarms 
		WHERE is_active = 1
	`

	err := as.db.QueryRow(countQuery).Scan(
		&summary.TotalActive,
		&summary.TotalUnacknowledged,
		&summary.HighPriority,
		&summary.MediumPriority,
		&summary.LowPriority,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get alarm counts: %w", err)
	}

	// Count alarms by PLC
	plcQuery := `
		SELECT plc, COUNT(*) as count
		FROM alarms 
		WHERE is_active = 1
		GROUP BY plc
	`

	rows, err := as.db.Query(plcQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to query alarms by PLC: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var plc string
		var count int
		if err := rows.Scan(&plc, &count); err != nil {
			return nil, fmt.Errorf("failed to scan PLC count: %w", err)
		}
		summary.ByPLC[plc] = count
	}

	// Get recent alarms (last 10)
	recentQuery := `
		SELECT id, plc, tag_name, alarm_type, priority, message, value, alarm_time, 
			   is_active, ack_time, ack_by, cleared_time, created_at
		FROM alarms 
		WHERE is_active = 1 
		ORDER BY alarm_time DESC 
		LIMIT 10
	`

	recentRows, err := as.db.Query(recentQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to query recent alarms: %w", err)
	}
	defer recentRows.Close()

	for recentRows.Next() {
		var alarm Alarm
		err := recentRows.Scan(&alarm.ID, &alarm.PLC, &alarm.TagName, &alarm.AlarmType,
			&alarm.Priority, &alarm.Message, &alarm.Value, &alarm.AlarmTime,
			&alarm.IsActive, &alarm.AckTime, &alarm.AckBy, &alarm.ClearedTime, &alarm.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan recent alarm: %w", err)
		}
		summary.RecentAlarms = append(summary.RecentAlarms, alarm)
	}

	return summary, nil
}

// GetStateTransitions returns state transitions for a date range
func (as *AlarmService) GetStateTransitions(plc string, startDate, endDate string, limit int) ([]StateTransition, error) {
	query := `
		SELECT id, date, plc, tag_name, message, on_time, off_time, duration_seconds, created_at
		FROM state_transitions 
		WHERE plc = ? AND date >= ? AND date <= ?
		ORDER BY on_time DESC
		LIMIT ?
	`

	rows, err := as.db.Query(query, plc, startDate, endDate, limit)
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
			return nil, fmt.Errorf("failed to scan state transition: %w", err)
		}
		transitions = append(transitions, st)
	}

	return transitions, nil
}

// AcknowledgeAlarm acknowledges an alarm
func (as *AlarmService) AcknowledgeAlarm(alarmID int, ackBy, comment string) error {
	tx, err := as.db.Begin()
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

// GetShiftReport generates a shift report for the dashboard
func (as *AlarmService) GetShiftReport(plc string, startTime, endTime time.Time) (map[string]interface{}, error) {
	// Get state transitions for the shift
	query := `
		SELECT tag_name, COUNT(*) as occurrences, SUM(duration_seconds) as total_duration
		FROM state_transitions 
		WHERE plc = ? AND on_time >= ? AND off_time <= ?
		GROUP BY tag_name
		ORDER BY total_duration DESC
	`

	rows, err := as.db.Query(query, plc, startTime, endTime)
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
	err = as.db.QueryRow(alarmQuery, plc, startTime, endTime).Scan(&alarmCount)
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
