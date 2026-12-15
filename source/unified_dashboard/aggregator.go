package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	_ "github.com/lib/pq"
	natsgo "github.com/nats-io/nats.go"
)

// DatabasePool manages connections to all production databases
type DatabasePool struct {
	mu          sync.RWMutex
	connections map[string]*sql.DB // map[dbname]connection
}

// NewDatabasePool creates a new database pool
func NewDatabasePool() *DatabasePool {
	return &DatabasePool{
		connections: make(map[string]*sql.DB),
	}
}

// GetConnection gets or creates a connection to a database
func (dp *DatabasePool) GetConnection(dbname, dsn string) (*sql.DB, error) {
	dp.mu.Lock()
	defer dp.mu.Unlock()

	if conn, exists := dp.connections[dbname]; exists {
		if err := conn.Ping(); err != nil {
			log.Printf("Database %s connection stale, reconnecting: %v", dbname, err)
			conn.Close()
			delete(dp.connections, dbname)
		} else {
			return conn, nil
		}
	}

	// Append database name to DSN if not already present
	fullDSN := dsn
	if !strings.Contains(dsn, "dbname=") {
		fullDSN = dsn + " dbname=" + dbname
	}

	// Create new connection
	conn, err := sql.Open("postgres", fullDSN)
	if err != nil {
		return nil, err
	}

	conn.SetMaxOpenConns(25)
	conn.SetMaxIdleConns(5)
	conn.SetConnMaxLifetime(5 * time.Minute)

	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database %s: %w", dbname, err)
	}

	dp.connections[dbname] = conn
	log.Printf("Connected to database: %s", dbname)
	return conn, nil
}

// Close closes all database connections
func (dp *DatabasePool) Close() error {
	dp.mu.Lock()
	defer dp.mu.Unlock()

	for dbname, conn := range dp.connections {
		if err := conn.Close(); err != nil {
			log.Printf("Error closing database %s: %v", dbname, err)
		}
	}
	return nil
}

// Aggregator provides methods to query across all machine databases
type Aggregator struct {
	dbPool    *DatabasePool
	pgDSN     string                      // PostgreSQL connection string for .11 server
	natsConn  *natsgo.Conn                // NATS connection
	natsCache map[string]*json.RawMessage // map[machineID]latest NATS message
	natsSeen  map[string]time.Time        // map[machineID]when that message arrived
	natsMutex sync.RWMutex                // protect natsCache and natsSeen
}

const (
	// natsLiveWindow is how long a cached NATS message counts as live. After
	// this the publisher is assumed stopped and the database is used instead.
	natsLiveWindow = 2 * time.Minute
	// dbStaleAfter is how old the newest database row may be before the
	// machine is shown as STALE instead of the status stored in that row.
	dbStaleAfter = 15 * time.Minute
)

// NewAggregator creates a new aggregator
func NewAggregator(pgDSN string) *Aggregator {
	return &Aggregator{
		dbPool:    NewDatabasePool(),
		pgDSN:     pgDSN,
		natsCache: make(map[string]*json.RawMessage),
		natsSeen:  make(map[string]time.Time),
	}
}

// getTagValue safely extracts a numeric value from NATS tag
func getTagValue(tags map[string]interface{}, tagName string, defaultVal float64) float64 {
	if tag, exists := tags[tagName]; exists {
		if tagMap, ok := tag.(map[string]interface{}); ok {
			if val, exists := tagMap["value"]; exists {
				switch v := val.(type) {
				case float64:
					return v
				case bool:
					if v {
						return 1.0
					}
					return 0.0
				}
			}
		}
	}
	return defaultVal
}

func applyDashboardPresentation(resp *DashboardResponse, machine *Machine) {
	unit := strings.TrimSpace(machine.Unit)
	if unit == "" && (machine.ID == "vp1" || machine.ID == "vp2") {
		unit = "pouches/hr"
	}

	resp.RateUnit = unit
	resp.CountUnit = unit
	if slash := strings.Index(unit, "/"); slash > 0 {
		resp.CountUnit = strings.TrimSpace(unit[:slash])
	}
	lowerID := strings.ToLower(machine.ID)
	resp.TotalCounterAvailable = lowerID != "vp1" && lowerID != "vp2"
	if !resp.TotalCounterAvailable {
		resp.TotalCounter = 0
	}
}

// extractMetricsFromNATS converts NATS message tags into dashboard metrics
func (a *Aggregator) extractMetricsFromNATS(machineID string, machine *Machine) *DashboardResponse {
	natsData := a.getNATSMetrics(machineID)
	if natsData == nil {
		return nil
	}

	resp := &DashboardResponse{
		MachineID:   machine.ID,
		MachineName: machine.Name,
		LastUpdated: time.Now().UTC(),
		Status:      "UNKNOWN",
	}

	tags, ok := natsData["tags"].(map[string]interface{})
	if !ok {
		return nil
	}

	// Handle VP1/VP2 (VOLPAK) machines differently from Filler machines
	lowerID := strings.ToLower(machineID)
	if lowerID == "vp1" || lowerID == "vp2" {
		return extractVPMetrics(lowerID, tags, resp, natsData)
	}
	if lowerID == "hmps" {
		return extractHMPSMetrics(tags, resp, natsData)
	}

	// Extract metrics for Filler machines (Filler820, FillerRebuilt)
	resp.Status = fillerStatus(tags)

	// Production rate for standard machines (cans/min or cases/hour)
	resp.Rate = getTagValue(tags, "CANS_PER_MIN", 0)

	// Production counters
	resp.ProducedShift = int64(getTagValue(tags, "CAN_PRODUCTION_COUNT", 0))
	resp.TotalCounter = int64(getTagValue(tags, "CAN_TOTAL_COUNT", 0))

	// Efficiency
	resp.Efficiency = getTagValue(tags, "EFFICIENCY_PCT", 0)

	// Extract F820 accumulator values (in milliseconds, need to convert to minutes)
	// Try Day Shift accumulators first, then Night Shift if day shift is 0
	runningMs := getTagValue(tags, "F820_DS_Running_Accum", -1)
	stoppedMs := getTagValue(tags, "F820_DS_Stopped_Accum", -1)

	// If Day Shift accumulators not found or zero, try Night Shift
	if runningMs < 0 || runningMs == 0 {
		runningMs = getTagValue(tags, "F820_NS_Running_Accum", 0)
		stoppedMs = getTagValue(tags, "F820_NS_Stopped_Accum", 0)
	}

	// Convert milliseconds to minutes (1 minute = 60000 ms)
	if runningMs > 0 {
		resp.Runtime = int(runningMs / 60000)
	}
	if stoppedMs > 0 {
		resp.Downtime = int(stoppedMs / 60000)
	}

	// Calculate efficiency if we have running time
	if runningMs > 0 && stoppedMs > 0 {
		totalMs := runningMs + stoppedMs
		resp.Efficiency = (runningMs / totalMs) * 100.0
	}

	// Add timestamp from NATS message if available
	if ts, ok := natsData["timestamp"].(string); ok {
		if parsedTime, err := time.Parse(time.RFC3339, ts); err == nil {
			resp.LastUpdated = parsedTime
		}
	}

	return resp
}

// extractVPMetrics handles metric extraction for VP1/VP2 (VOLPAK) machines
func extractVPMetrics(machineID string, tags map[string]interface{}, resp *DashboardResponse, natsData map[string]interface{}) *DashboardResponse {
	// Determine which prefix to use (VP1_ or VP2_)
	prefix := "VP1_"
	if machineID == "vp2" {
		prefix = "VP2_"
	}

	// Status from VP1_Running/VP2_Running flags
	if runValue := getTagValue(tags, prefix+"Running", 0); runValue > 0 {
		resp.Status = "RUNNING"
	} else if stoppedValue := getTagValue(tags, prefix+"Stopped", 0); stoppedValue > 0 {
		resp.Status = "STOPPED"
	}

	// Production count (pouches)
	productionCount := getTagValue(tags, prefix+"Production_Count", 0)
	resp.ProducedShift = int64(productionCount)
	resp.TotalCounter = 0

	// Rate and duration calculations from timer accumulators (in milliseconds)
	// Get current shift timers and calculate pouch rate
	dsRunningMilliseconds := getTagValue(tags, prefix+"DS_Running_Timer", 0)
	dsStoppedMilliseconds := getTagValue(tags, prefix+"DS_Stopped_Timer", 0)
	if dsRunningMilliseconds > 0 {
		// Calculate pouches/hour from the running timer.
		minutesRunning := dsRunningMilliseconds / 60000.0
		if minutesRunning > 0 {
			resp.Rate = (productionCount / minutesRunning) * 60.0
		}
		resp.Runtime = int(dsRunningMilliseconds / 60000.0)
	}

	// Efficiency (calculated as proportion of running time vs total shift time)
	if dsStoppedMilliseconds > 0 {
		resp.Downtime = int(dsStoppedMilliseconds / 60000.0)
	}
	totalShiftMilliseconds := dsRunningMilliseconds + dsStoppedMilliseconds
	if totalShiftMilliseconds > 0 {
		resp.Efficiency = (dsRunningMilliseconds / totalShiftMilliseconds) * 100.0
	}

	// Add timestamp from NATS message if available
	if ts, ok := natsData["timestamp"].(string); ok {
		if parsedTime, err := time.Parse(time.RFC3339, ts); err == nil {
			resp.LastUpdated = parsedTime
		}
	}

	return resp
}

// fillerStatus maps the filler sequencer (PackML) booleans to a dashboard status.
// Running and held win over a latched fault; a fault, e-stop or abort wins over
// the idle states, so a faulted machine sitting in Ready shows FAULT.
func fillerStatus(tags map[string]interface{}) string {
	switch {
	case getTagValue(tags, "SEQ_RUN", 0) > 0:
		return "RUNNING"
	case getTagValue(tags, "SEQ_HELD", 0) > 0:
		return "HELD"
	case getTagValue(tags, "SEQ_FLT_GEN", 0) > 0,
		getTagValue(tags, "SEQ_ESTOP", 0) > 0,
		getTagValue(tags, "SEQ_ABORTED", 0) > 0:
		return "FAULT"
	case getTagValue(tags, "SEQ_STOPPED", 0) > 0:
		return "STOPPED"
	case getTagValue(tags, "SEQ_READY", 0) > 0:
		return "READY"
	}
	return "UNKNOWN"
}

// extractHMPSMetrics reads the HMPS controller's own shift reporting tags
// (HMPS10386 shift-report routine). Shift times there are in seconds, the
// case rate is cases per hour for the active shift, and HMPS_CURRENT_SHIFT is
// 1 for day and 2 for night.
func extractHMPSMetrics(tags map[string]interface{}, resp *DashboardResponse, natsData map[string]interface{}) *DashboardResponse {
	state := getTagValue(tags, "HMPS_MACHINE_STATE", -1)
	if state < 0 {
		// Same classification as the controller, for publishers that do not
		// send HMPS_MACHINE_STATE.
		switch {
		case getTagValue(tags, "CYCLE_STOPPED", 0) > 0:
			state = 3
		case getTagValue(tags, "CYCLE_RUNNING", 0) > 0 && getTagValue(tags, "PRODUCTION_RUNNING", 0) > 0:
			state = 1
		case getTagValue(tags, "CYCLE_RUNNING", 0) > 0:
			state = 2
		default:
			state = 0
		}
	}
	switch state {
	case 1:
		resp.Status = "RUNNING"
	case 2:
		resp.Status = "IDLE"
	case 3:
		resp.Status = "STOPPED"
	default:
		resp.Status = "UNKNOWN"
	}

	prefix := "HMPS_DS_"
	if getTagValue(tags, "HMPS_CURRENT_SHIFT", 1) == 2 {
		prefix = "HMPS_NS_"
	}
	_, resp.ShiftDataAvailable = tags[prefix+"RUNNING_TIME"]

	resp.Rate = getTagValue(tags, "HMPS_CURRENT_CASE_RATE", 0)
	resp.ProducedShift = int64(getTagValue(tags, prefix+"CASES_PACKED", 0))
	resp.TotalCounter = int64(getTagValue(tags, "HMPS_TOTAL_CASE_COUNTER", 0))

	runningSec := getTagValue(tags, prefix+"RUNNING_TIME", 0)
	downSec := getTagValue(tags, prefix+"DOWN_TIME", 0)
	idleSec := getTagValue(tags, prefix+"IDLE_TIME", 0)
	resp.Runtime = int(runningSec / 60)
	resp.Downtime = int(downSec / 60)
	if total := runningSec + downSec + idleSec; total > 0 {
		resp.Efficiency = runningSec / total * 100
	}

	if ts, ok := natsData["timestamp"].(string); ok {
		if parsedTime, err := time.Parse(time.RFC3339, ts); err == nil {
			resp.LastUpdated = parsedTime
		}
	}
	return resp
}

// enrichNATSResponseWithCalculatedMetrics fills shift production, runtime,
// downtime, efficiency and recent stoppages for a filler from the shift row
// that filler820_monitor / filler_rebuilt_monitor keep in the machine database.
//
// The open shift is found by its start time, not by shift_date: a night shift
// keeps the date it started on after midnight, and Postgres may run in UTC.
// Downtime is every non-running state the monitor records: stopped, held,
// fault and build-back.
func (a *Aggregator) enrichNATSResponseWithCalculatedMetrics(machine *Machine, resp *DashboardResponse, conn *sql.DB) {
	const query = `
		SELECT running_seconds,
		       stopped_seconds + held_seconds + fault_seconds + build_back_seconds,
		       cans_produced
		FROM shift_summaries
		WHERE started_at > NOW() - INTERVAL '13 hours'
		ORDER BY started_at DESC
		LIMIT 1
	`

	var runningSeconds, downSeconds int64
	var cansProduced sql.NullInt64
	if err := conn.QueryRow(query).Scan(&runningSeconds, &downSeconds, &cansProduced); err != nil {
		if err != sql.ErrNoRows {
			log.Printf("[ENRICH] Error for %s: %v", machine.ID, err)
		}
		return
	}

	resp.ShiftDataAvailable = true
	resp.Runtime = int(runningSeconds / 60)
	resp.Downtime = int(downSeconds / 60)
	resp.ProducedShift = 0
	if cansProduced.Valid {
		resp.ProducedShift = cansProduced.Int64
	}
	resp.Efficiency = 0
	if total := runningSeconds + downSeconds; total > 0 {
		resp.Efficiency = float64(runningSeconds) / float64(total) * 100
	}

	resp.Stoppages = a.getRecentFillerStoppages(machine, conn)
}

// getRecentHMPSStoppages lists the last day's stoppages written by the HMPS
// DowntimeTracker (downtime_tracker in hmps_auto_reason mode). It stores
// plant-local wall-clock time in TIMESTAMP columns without a time zone.
func (a *Aggregator) getRecentHMPSStoppages(machine *Machine, conn *sql.DB) []StoppageInfo {
	loc, err := time.LoadLocation(Config.Server.Timezone)
	if err != nil {
		loc = time.UTC
	}
	rows, err := conn.Query(`
		SELECT stoppage_start_time, stoppage_end_time, duration_seconds,
		       reason_category, reason_detail
		FROM downtime_events
		WHERE equipment_name = 'HMPS'
		  AND stoppage_start_time >= $1
		ORDER BY stoppage_start_time DESC
		LIMIT 50
	`, wallClock(time.Now().In(loc).Add(-24*time.Hour)))
	if err != nil {
		log.Printf("Error querying %s stoppages: %v", machine.ID, err)
		return []StoppageInfo{}
	}
	defer rows.Close()

	stoppages := make([]StoppageInfo, 0)
	for rows.Next() {
		var s StoppageInfo
		var start time.Time
		var end sql.NullTime
		var durationSeconds sql.NullInt64
		var category, detail sql.NullString
		if err := rows.Scan(&start, &end, &durationSeconds, &category, &detail); err != nil {
			log.Printf("Error scanning %s stoppage: %v", machine.ID, err)
			continue
		}
		s.StartTime = inLocation(start, loc)
		if end.Valid {
			s.EndTime = inLocation(end.Time, loc)
			s.Status = "resolved"
			if durationSeconds.Valid {
				s.DurationMin = int(durationSeconds.Int64 / 60)
			} else {
				s.DurationMin = int(s.EndTime.Sub(s.StartTime).Minutes())
			}
		} else {
			s.Status = "active"
			s.DurationMin = int(time.Since(s.StartTime).Minutes())
		}
		// Reasons look like "37: Door 1 Opened": split off the fault code.
		desc := detail.String
		if code, text, ok := strings.Cut(desc, ":"); ok && isDigits(strings.TrimSpace(code)) {
			s.FaultCode = strings.TrimSpace(code)
			desc = strings.TrimSpace(text)
		}
		if desc == "" {
			desc = category.String
		}
		s.FaultDesc = desc
		stoppages = append(stoppages, s)
	}
	if err := rows.Err(); err != nil {
		log.Printf("Error reading %s stoppages: %v", machine.ID, err)
	}
	return stoppages
}

// wallClock returns t's local date and time as a zone-less timestamp value,
// matching how the downtime tracker stores times.
func wallClock(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), time.UTC)
}

// inLocation re-reads a zone-less timestamp's wall-clock fields in loc.
func inLocation(t time.Time, loc *time.Location) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), loc)
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// getRecentFillerStoppages lists the last day's downtime events written by the
// filler monitors (one machine per database, so there is no machine column).
func (a *Aggregator) getRecentFillerStoppages(machine *Machine, conn *sql.DB) []StoppageInfo {
	rows, err := conn.Query(`
		SELECT started_at, ended_at, duration_seconds, stop_reason, seq_fault_code, fault_description
		FROM downtime_events
		WHERE started_at >= NOW() - INTERVAL '1 day'
		ORDER BY started_at DESC
		LIMIT 50
	`)
	if err != nil {
		log.Printf("Error querying %s filler stoppages: %v", machine.ID, err)
		return []StoppageInfo{}
	}
	defer rows.Close()

	stoppages := make([]StoppageInfo, 0)
	for rows.Next() {
		var s StoppageInfo
		var endedAt sql.NullTime
		var durationSeconds, faultCode sql.NullInt64
		var reason, desc sql.NullString
		if err := rows.Scan(&s.StartTime, &endedAt, &durationSeconds, &reason, &faultCode, &desc); err != nil {
			log.Printf("Error scanning %s filler stoppage: %v", machine.ID, err)
			continue
		}
		if endedAt.Valid {
			s.EndTime = endedAt.Time
			s.Status = "resolved"
			s.DurationMin = int(endedAt.Time.Sub(s.StartTime).Minutes())
		} else {
			s.Status = "active"
			s.DurationMin = int(time.Since(s.StartTime).Minutes())
		}
		if faultCode.Valid && faultCode.Int64 != 0 {
			s.FaultCode = fmt.Sprintf("%d", faultCode.Int64)
		}
		switch {
		case desc.Valid && desc.String != "":
			s.FaultDesc = desc.String
		case reason.Valid:
			s.FaultDesc = reason.String
		}
		stoppages = append(stoppages, s)
	}
	if err := rows.Err(); err != nil {
		log.Printf("Error reading %s filler stoppages: %v", machine.ID, err)
	}
	return stoppages
}

// GetMachineDashboard retrieves current dashboard data for a machine
func (a *Aggregator) GetMachineDashboard(machine *Machine) (*DashboardResponse, error) {
	// Try to get live data from NATS first
	natsResp := a.extractMetricsFromNATS(machine.ID, machine)
	if natsResp != nil {
		applyDashboardPresentation(natsResp, machine)
		log.Printf("Retrieved live data from NATS for %s", machine.ID)

		// For the fillers, enrich with calculated metrics from the database.
		// HMPS reports its own shift figures from the controller, which the
		// database must not overwrite.
		if strings.EqualFold(machine.ID, "hmps") {
			// Stoppages come from the HMPS DowntimeTracker's table.
			conn, err := a.dbPool.GetConnection(machine.Database.Name, a.pgDSN)
			if err == nil {
				natsResp.Stoppages = a.getRecentHMPSStoppages(machine, conn)
			} else {
				log.Printf("Warning: Could not connect to database for %s stoppages: %v", machine.ID, err)
			}
		} else if machine.Database.Name != "pch01_production" {
			conn, err := a.dbPool.GetConnection(machine.Database.Name, a.pgDSN)
			if err == nil {
				a.enrichNATSResponseWithCalculatedMetrics(machine, natsResp, conn)
			} else {
				log.Printf("Warning: Could not connect to database for enrichment: %v", err)
			}
		} else {
			// VP1/VP2 shift figures come from the PLC's own shift arrays/timers.
			natsResp.ShiftDataAvailable = true
			conn, err := a.dbPool.GetConnection(machine.Database.Name, a.pgDSN)
			if err == nil {
				natsResp.Stoppages = a.getRecentVPStoppages(machine, conn)
			} else {
				log.Printf("Warning: Could not connect to database for %s stoppages: %v", machine.ID, err)
			}
		}

		return natsResp, nil
	}

	conn, err := a.dbPool.GetConnection(machine.Database.Name, a.pgDSN)
	if err != nil {
		log.Printf("Database unavailable for %s, using mock data", machine.ID)
		resp := a.getMockDashboard(machine)
		applyDashboardPresentation(resp, machine)
		return resp, nil
	}

	resp := &DashboardResponse{
		MachineID:   machine.ID,
		MachineName: machine.Name,
		Status:      "UNKNOWN",
		LastUpdated: time.Now().UTC(),
	}

	// Handle VP1/VP2 (pch01_production) differently than other machines
	if machine.Database.Name == "pch01_production" {
		// VP1/VP2 use shift_summaries with different schema
		query := fmt.Sprintf(`
			SELECT machine, produced_count,
			       running_seconds, stopped_seconds, efficiency_pct
			FROM %s
			WHERE shift_date = CURRENT_DATE
			AND machine = $1
			ORDER BY created_at DESC
			LIMIT 1
		`, machine.Database.Tables["metrics"])

		var machineID string
		var runningSeconds, stoppedSeconds sql.NullInt64
		var efficiencyPct sql.NullFloat64

		row := conn.QueryRow(query, machine.ID)
		if err := row.Scan(&machineID, &resp.ProducedShift,
			&runningSeconds, &stoppedSeconds, &efficiencyPct); err != nil {
			if err == sql.ErrNoRows {
				resp.Status = "OFFLINE"
			} else {
				log.Printf("Error querying %s metrics: %v", machine.ID, err)
				resp := a.getMockDashboard(machine)
				applyDashboardPresentation(resp, machine)
				return resp, nil
			}
		} else {
			// The row is today's VP shift summary.
			resp.ShiftDataAvailable = true

			// Determine status based on running/stopped seconds
			if stoppedSeconds.Valid && stoppedSeconds.Int64 > 0 {
				resp.Status = "STOPPED"
			} else if runningSeconds.Valid && runningSeconds.Int64 > 0 {
				resp.Status = "RUNNING"
			}

			// Calculate runtime/downtime in minutes
			if runningSeconds.Valid {
				resp.Runtime = int(runningSeconds.Int64 / 60)
			}
			if stoppedSeconds.Valid {
				resp.Downtime = int(stoppedSeconds.Int64 / 60)
			}
			if efficiencyPct.Valid {
				resp.Efficiency = efficiencyPct.Float64
			}

			// Estimate rate based on runtime
			if resp.Runtime > 0 && resp.ProducedShift > 0 {
				resp.Rate = float64(resp.ProducedShift) / float64(resp.Runtime)
			}
		}
	} else {
		// Standard machines (Filler820, FillerRebuilt, HMPS) use production_metrics
		query := fmt.Sprintf(`
			SELECT status, rate, produced_shift, total_counter, running_seconds, stopped_seconds, efficiency_pct, created_at
			FROM %s
			ORDER BY created_at DESC
			LIMIT 1
		`, machine.Database.Tables["metrics"])

		var runningSeconds, stoppedSeconds sql.NullInt64
		var efficiencyPct sql.NullFloat64
		var createdAt time.Time

		row := conn.QueryRow(query)
		if err := row.Scan(&resp.Status, &resp.Rate, &resp.ProducedShift, &resp.TotalCounter,
			&runningSeconds, &stoppedSeconds, &efficiencyPct, &createdAt); err != nil {
			if err == sql.ErrNoRows {
				resp.Status = "OFFLINE"
			} else {
				log.Printf("Error querying %s metrics: %v", machine.ID, err)
			}
		} else {
			// Report when the row was written, not when it was read, and do not
			// present an old row's status as the machine's current state.
			resp.LastUpdated = createdAt.UTC()
			if time.Since(createdAt) > dbStaleAfter {
				resp.Status = "STALE"
			} else {
				resp.ShiftDataAvailable = true
			}
			// Populate runtime, downtime, and efficiency from database
			if runningSeconds.Valid {
				resp.Runtime = int(runningSeconds.Int64 / 60)
			}
			if stoppedSeconds.Valid {
				resp.Downtime = int(stoppedSeconds.Int64 / 60)
			}
			if efficiencyPct.Valid {
				resp.Efficiency = efficiencyPct.Float64
			}
		}
	}

	applyDashboardPresentation(resp, machine)
	return resp, nil
}

func (a *Aggregator) getRecentVPStoppages(machine *Machine, conn *sql.DB) []StoppageInfo {
	downtimeTable := machine.Database.Tables["downtime"]
	if downtimeTable == "" {
		downtimeTable = "downtime_events"
	}

	query := fmt.Sprintf(`
		SELECT started_at, COALESCE(ended_at, resolved_at), duration_seconds, reason
		FROM %s
		WHERE LOWER(machine) = LOWER($1)
		  AND started_at >= NOW() - INTERVAL '1 day'
		ORDER BY started_at DESC
		LIMIT 50
	`, downtimeTable)

	rows, err := conn.Query(query, machine.ID)
	if err != nil {
		log.Printf("Error querying %s dashboard stoppages: %v", machine.ID, err)
		return []StoppageInfo{}
	}
	defer rows.Close()

	stoppages := make([]StoppageInfo, 0)
	for rows.Next() {
		var stoppage StoppageInfo
		var resolvedAt sql.NullTime
		var durationSeconds sql.NullInt64
		var reason sql.NullString

		if err := rows.Scan(&stoppage.StartTime, &resolvedAt, &durationSeconds, &reason); err != nil {
			log.Printf("Error scanning %s dashboard stoppage: %v", machine.ID, err)
			continue
		}

		if resolvedAt.Valid {
			stoppage.EndTime = resolvedAt.Time
			stoppage.Status = "resolved"
			stoppage.DurationMin = int(resolvedAt.Time.Sub(stoppage.StartTime).Minutes())
		} else {
			stoppage.Status = "active"
			if durationSeconds.Valid {
				stoppage.DurationMin = int(durationSeconds.Int64 / 60)
			}
		}
		if reason.Valid {
			stoppage.FaultDesc = reason.String
		}
		stoppages = append(stoppages, stoppage)
	}

	if err := rows.Err(); err != nil {
		log.Printf("Error reading %s dashboard stoppages: %v", machine.ID, err)
	}
	return stoppages
}

// GetMachineReporting retrieves shift summary and downtime for a machine
func (a *Aggregator) GetMachineReporting(machine *Machine, dateRange string) (*ReportingResponse, error) {
	conn, err := a.dbPool.GetConnection(machine.Database.Name, a.pgDSN)
	if err != nil {
		log.Printf("Database unavailable for %s, using mock data", machine.ID)
		return a.getMockReporting(machine), nil
	}

	resp := &ReportingResponse{
		MachineID:   machine.ID,
		MachineName: machine.Name,
		ShiftType:   "DAY",
		ShiftStart:  time.Now(),
		Stoppages:   []StoppageInfo{},
	}

	// Query shift_summaries for current/recent shift
	shiftTable := machine.Database.Tables["shifts"]
	if shiftTable == "" {
		shiftTable = "shift_summaries"
	}

	query := fmt.Sprintf(`
		SELECT shift_type, started_at, produced_count, target_count, 
		       running_seconds, stopped_seconds, downtime_minutes
		FROM %s
		WHERE machine = $1 AND started_at >= NOW() - INTERVAL '1 day'
		ORDER BY started_at DESC
		LIMIT 1
	`, shiftTable)

	var runningSeconds, stoppedSeconds int
	row := conn.QueryRow(query, machine.ID)
	if err := row.Scan(&resp.ShiftType, &resp.ShiftStart, &resp.ProducedCount, &resp.TargetCount,
		&runningSeconds, &stoppedSeconds, &resp.DowntimeMinutes); err != nil {
		if err != sql.ErrNoRows {
			log.Printf("Error querying %s reporting: %v", machine.ID, err)
		}
	}
	
	// Calculate uptime percentage from running vs stopped time
	totalSeconds := runningSeconds + stoppedSeconds
	if totalSeconds > 0 {
		resp.Uptime = float64(runningSeconds) / float64(totalSeconds) * 100.0
	}

	// Query downtime_events to count stoppages for this machine today
	downtimeCountQuery := fmt.Sprintf(`
		SELECT COUNT(*)
		FROM downtime_events
		WHERE machine = $1 AND started_at >= NOW() - INTERVAL '1 day'
	`)
	countRow := conn.QueryRow(downtimeCountQuery, machine.ID)
	if err := countRow.Scan(&resp.StoppageCount); err != nil {
		log.Printf("Error counting stoppages for %s: %v", machine.ID, err)
	}

	// Query downtime_events for recent stoppages
	downtimeTable := machine.Database.Tables["downtime"]
	if downtimeTable == "" {
		downtimeTable = "downtime_events"
	}

	stoppageQuery := fmt.Sprintf(`
		SELECT started_at, resolved_at, reason
		FROM %s
		WHERE machine = $1 AND started_at >= NOW() - INTERVAL '1 day'
		ORDER BY started_at DESC
		LIMIT 50
	`, downtimeTable)

	rows, err := conn.Query(stoppageQuery, machine.ID)
	if err != nil {
		log.Printf("Error querying %s stoppages: %v", machine.ID, err)
	} else {
		defer rows.Close()
		for rows.Next() {
			var stoppage StoppageInfo
			var resolvedAt sql.NullTime
			var reason sql.NullString

			if err := rows.Scan(&stoppage.StartTime, &resolvedAt, &reason); err != nil {
				log.Printf("Error scanning stoppage: %v", err)
				continue
			}

			if resolvedAt.Valid {
				stoppage.EndTime = resolvedAt.Time
				stoppage.DurationMin = int(resolvedAt.Time.Sub(stoppage.StartTime).Minutes())
				stoppage.Status = "resolved"
			} else {
				stoppage.Status = "active"
			}

			if reason.Valid {
				stoppage.FaultDesc = reason.String
			}

			resp.Stoppages = append(resp.Stoppages, stoppage)
		}
	}

	return resp, nil
}

// GetMachineAnalytics retrieves MTBF, OEE, and fault trend data
func (a *Aggregator) GetMachineAnalytics(machine *Machine, periodDays int) (*AnalyticsResponse, error) {
	conn, err := a.dbPool.GetConnection(machine.Database.Name, a.pgDSN)
	if err != nil {
		log.Printf("Database unavailable for %s, using mock data", machine.ID)
		return a.getMockAnalytics(machine, periodDays), nil
	}

	resp := &AnalyticsResponse{
		MachineID:      machine.ID,
		MachineName:    machine.Name,
		MTBF:           0.0,
		MTBFTrend:      "→ stable",
		OEE:            75.0,
		Availability:   90.0,
		Performance:    85.0,
		Quality:        100.0,
		FaultFrequency: make(map[string]interface{}),
		PeriodDays:     periodDays,
	}

	// Query shift_summaries to calculate OEE
	shiftTable := machine.Database.Tables["shifts"]
	if shiftTable == "" {
		shiftTable = "shift_summaries"
	}

	query := fmt.Sprintf(`
		SELECT 
			AVG((running_seconds::float / (running_seconds + stopped_seconds + held_seconds)) * 100) as availability,
			AVG((produced_count::float / NULLIF(target_count, 0)) * 100) as performance,
			100.0 as quality
		FROM %s
		WHERE shift_start >= NOW() - INTERVAL '%d days'
	`, shiftTable, periodDays)

	row := conn.QueryRow(query)
	if err := row.Scan(&resp.Availability, &resp.Performance, &resp.Quality); err != nil {
		log.Printf("Warning: Error querying analytics for %s: %v", machine.ID, err)
	}

	// Calculate OEE = Availability × Performance × Quality
	resp.OEE = (resp.Availability / 100.0) * (resp.Performance / 100.0) * (resp.Quality / 100.0) * 100.0

	// Query fault frequency
	downtimeTable := machine.Database.Tables["downtime"]
	if downtimeTable == "" {
		downtimeTable = "downtime_events"
	}

	faultQuery := fmt.Sprintf(`
		SELECT fault_code, COUNT(*) as count
		FROM %s
		WHERE started_at >= NOW() - INTERVAL '%d days'
		GROUP BY fault_code
		ORDER BY count DESC
		LIMIT 10
	`, downtimeTable, periodDays)

	faultRows, err := conn.Query(faultQuery)
	if err != nil {
		log.Printf("Warning: Error querying fault frequency for %s: %v", machine.ID, err)
	} else {
		defer faultRows.Close()
		faultMap := make(map[string]int)
		for faultRows.Next() {
			var code string
			var count int
			if err := faultRows.Scan(&code, &count); err != nil {
				continue
			}
			faultMap[code] = count
		}
		// Convert map[string]int to map[string]interface{}
		respFaultMap := make(map[string]interface{})
		for k, v := range faultMap {
			respFaultMap[k] = v
		}
		resp.FaultFrequency = respFaultMap
	}

	return resp, nil
}

// GetMaintenance retrieves maintenance data for a machine
func (a *Aggregator) GetMaintenance(machine *Machine) (*MaintenanceResponse, error) {
	resp := &MaintenanceResponse{
		MachineID:       machine.ID,
		MachineName:     machine.Name,
		FaultHistory:    []FaultRecord{},
		MaintenanceLogs: []MaintenanceLog{},
		SpareParts:      []SparePart{},
	}

	conn, err := a.dbPool.GetConnection(machine.Database.Name, a.pgDSN)
	if err != nil {
		log.Printf("Database unavailable for %s, using mock data", machine.ID)
		return a.getMockMaintenance(machine), nil
	}

	// Query fault_history
	faultTable := machine.Database.Tables["faults"]
	if faultTable != "" {
		query := fmt.Sprintf(`
			SELECT id, timestamp, code, description, duration_minutes, status
			FROM %s
			ORDER BY timestamp DESC
			LIMIT 100
		`, faultTable)

		rows, err := conn.Query(query)
		if err != nil {
			log.Printf("Warning: Error querying fault history: %v", err)
		} else {
			defer rows.Close()
			for rows.Next() {
				var fault FaultRecord
				if err := rows.Scan(&fault.ID, &fault.Timestamp, &fault.Code, &fault.Description,
					&fault.DurationMin, &fault.Status); err != nil {
					continue
				}
				resp.FaultHistory = append(resp.FaultHistory, fault)
			}
		}
	}

	// Query maintenance_logs
	mainTable := machine.Database.Tables["maintenance"]
	if mainTable != "" {
		query := fmt.Sprintf(`
			SELECT id, date, type, technician, summary
			FROM %s
			ORDER BY date DESC
			LIMIT 50
		`, mainTable)

		rows, err := conn.Query(query)
		if err != nil {
			log.Printf("Warning: Error querying maintenance logs: %v", err)
		} else {
			defer rows.Close()
			for rows.Next() {
				var log MaintenanceLog
				if err := rows.Scan(&log.ID, &log.Date, &log.Type, &log.Technician, &log.Summary); err != nil {
					continue
				}
				resp.MaintenanceLogs = append(resp.MaintenanceLogs, log)
			}
		}
	}

	return resp, nil
}

// Mock data functions for local development/testing
func (a *Aggregator) getMockDashboard(machine *Machine) *DashboardResponse {
	statuses := []string{"RUNNING", "STOPPED", "HELD", "OFFLINE", "RUNNING", "STOPPED"}
	rates := []float64{120.5, 95.3, 110.2, 0, 2112.0, 1908.0}  // Cans/min for f820,frb,hmps; Pouches/hr for vp1,vp2
	runtimes := []int{465, 420, 480, 0, 450, 420}              // Minutes
	downtimes := []int{45, 60, 30, 0, 50, 60}                  // Minutes
	efficiencies := []float64{91.2, 87.5, 94.1, 0, 85.3, 80.1} // Percentage

	statusIdx := 0
	if machine.ID == "filler_rebuilt" {
		statusIdx = 1
	} else if machine.ID == "hmps" {
		statusIdx = 2
	} else if machine.ID == "vp1" {
		statusIdx = 4
	} else if machine.ID == "vp2" {
		statusIdx = 5
	}

	// VP1/VP2 measure in pouches; others in cans/cases
	produced := int64(1250 + len(machine.ID)*50)
	total := int64(125420 + len(machine.ID)*1000)
	if machine.ID == "vp1" {
		produced = int64(1575 + len(machine.ID)*40) // More pouches per shift
		total = int64(98750 + len(machine.ID)*900)
	} else if machine.ID == "vp2" {
		produced = int64(1350 + len(machine.ID)*35)
		total = int64(105600 + len(machine.ID)*950)
	}

	return &DashboardResponse{
		MachineID:     machine.ID,
		MachineName:   machine.Name,
		Status:        statuses[statusIdx],
		Rate:          rates[statusIdx],
		ProducedShift: produced,
		TotalCounter:  total,
		Runtime:       runtimes[statusIdx],
		Downtime:      downtimes[statusIdx],
		Efficiency:    efficiencies[statusIdx],
		LastUpdated:   time.Now().UTC(),
	}
}

func (a *Aggregator) getMockReporting(machine *Machine) *ReportingResponse {
	now := time.Now()
	shiftStart := now.Add(-8 * time.Hour)

	stoppages := []StoppageInfo{
		{
			StartTime:   shiftStart.Add(2 * time.Hour),
			EndTime:     shiftStart.Add(2*time.Hour + 15*time.Minute),
			FaultCode:   "E001",
			FaultDesc:   "Pressure sensor malfunction",
			DurationMin: 15,
			Status:      "resolved",
		},
		{
			StartTime:   shiftStart.Add(5 * time.Hour),
			EndTime:     shiftStart.Add(5*time.Hour + 8*time.Minute),
			FaultCode:   "E004",
			FaultDesc:   "Conveyor belt jam",
			DurationMin: 8,
			Status:      "resolved",
		},
		{
			StartTime:   shiftStart.Add(6 * time.Hour),
			EndTime:     time.Time{},
			FaultCode:   "E002",
			FaultDesc:   "Temperature control failure",
			DurationMin: 0,
			Status:      "active",
		},
	}

	return &ReportingResponse{
		MachineID:       machine.ID,
		MachineName:     machine.Name,
		ShiftType:       "DAY",
		ShiftStart:      shiftStart,
		ProducedCount:   1250,
		TargetCount:     1400,
		Uptime:          94.5,
		DowntimeMinutes: 45,
		StoppageCount:   3,
		Stoppages:       stoppages,
	}
}

func (a *Aggregator) getMockAnalytics(machine *Machine, periodDays int) *AnalyticsResponse {
	faultFreq := map[string]interface{}{
		"E001": 5,
		"E002": 3,
		"E004": 8,
		"E005": 2,
	}

	return &AnalyticsResponse{
		MachineID:      machine.ID,
		MachineName:    machine.Name,
		MTBF:           168.5,
		MTBFTrend:      "↑ improving",
		OEE:            78.9,
		Availability:   95.2,
		Performance:    82.1,
		Quality:        100.0,
		FaultFrequency: faultFreq,
		PeriodDays:     periodDays,
	}
}

func (a *Aggregator) getMockMaintenance(machine *Machine) *MaintenanceResponse {
	faultHistory := []FaultRecord{
		{
			ID:          1,
			Timestamp:   time.Now().Add(-48 * time.Hour),
			Code:        "E001",
			Description: "Pressure sensor malfunction",
			DurationMin: 15,
			Status:      "resolved",
			Notes:       "Replaced sensor, recalibrated",
		},
		{
			ID:          2,
			Timestamp:   time.Now().Add(-72 * time.Hour),
			Code:        "E004",
			Description: "Conveyor belt jam",
			DurationMin: 8,
			Status:      "resolved",
			Notes:       "Cleared jam, inspected belt",
		},
		{
			ID:          3,
			Timestamp:   time.Now().Add(-120 * time.Hour),
			Code:        "E002",
			Description: "Temperature control failure",
			DurationMin: 22,
			Status:      "resolved",
			Notes:       "Thermostat replaced",
		},
	}

	maintenanceLogs := []MaintenanceLog{
		{
			ID:         1,
			Date:       time.Now().Add(-24 * time.Hour),
			Type:       "PREVENTIVE",
			Technician: "John Smith",
			Summary:    "Weekly maintenance inspection",
			Details:    "Checked all seals, lubricated bearings, cleaned filters",
		},
		{
			ID:         2,
			Date:       time.Now().Add(-168 * time.Hour),
			Type:       "CORRECTIVE",
			Technician: "Sarah Jones",
			Summary:    "Motor bearing replacement",
			Details:    "Primary motor bearing showed excessive wear, replaced with new unit",
		},
	}

	spareParts := []SparePart{
		{
			PartNumber:   "PS-2401",
			Description:  "Pressure sensor assembly",
			OnHand:       8,
			ReorderPoint: 5,
			Status:       "in_stock",
			Supplier:     "Automation Direct",
		},
		{
			PartNumber:   "CB-1200",
			Description:  "Conveyor belt (standard)",
			OnHand:       2,
			ReorderPoint: 3,
			Status:       "low_stock",
			Supplier:     "ConveyTech Industries",
		},
		{
			PartNumber:   "FLT-A50",
			Description:  "Air filter assembly",
			OnHand:       15,
			ReorderPoint: 10,
			Status:       "in_stock",
			Supplier:     "FilterPro",
		},
	}

	equipmentHealth := &EquipmentHealth{
		Status:       "fair",
		OverallScore: 72,
		Components: map[string]ComponentHealth{
			"Motor": {
				Score:  85,
				Status: "good",
				Notes:  "Bearing temperature normal",
			},
			"Pump": {
				Score:  65,
				Status: "fair",
				Notes:  "Slight vibration detected, schedule maintenance",
			},
			"Sensors": {
				Score:  90,
				Status: "good",
				Notes:  "All sensors calibrated",
			},
			"Seals": {
				Score:  60,
				Status: "fair",
				Notes:  "Minor leakage detected",
			},
		},
		PredictiveAlerts: []string{
			"Pump bearing may fail within 7 days - schedule replacement",
			"Seal maintenance recommended",
		},
	}

	return &MaintenanceResponse{
		MachineID:       machine.ID,
		MachineName:     machine.Name,
		FaultHistory:    faultHistory,
		MaintenanceLogs: maintenanceLogs,
		SpareParts:      spareParts,
		EquipmentHealth: *equipmentHealth,
	}
}

// ConnectNATS connects to the NATS broker and subscribes to machine topics
func (a *Aggregator) ConnectNATS(natsURL string, machines []*Machine) error {
	conn, err := natsgo.Connect(natsURL,
		natsgo.RetryOnFailedConnect(true),
		natsgo.MaxReconnects(-1),
		natsgo.ReconnectWait(5*time.Second),
	)
	if err != nil {
		return fmt.Errorf("failed to connect to NATS at %s: %w", natsURL, err)
	}

	a.natsConn = conn
	log.Printf("Connected to NATS at %s", natsURL)

	// Subscribe to each machine's topic
	for _, machine := range machines {
		topic := machine.NATS.Topic
		machineID := machine.ID

		// Create closure to capture machineID
		sub, err := conn.Subscribe(topic, func(m *natsgo.Msg) {
			a.handleNATSMessage(machineID, m.Data)
		})
		if err != nil {
			log.Printf("Failed to subscribe to %s topic: %v", topic, err)
			continue
		}

		log.Printf("Subscribed to NATS topic: %s (machine: %s)", topic, machineID)
		// Keep subscription active for the lifetime of the connection
		_ = sub // Subscriptions will be cleaned up when NATS connection closes
	}

	return nil
}

// handleNATSMessage processes an incoming NATS message and updates the cache
func (a *Aggregator) handleNATSMessage(machineID string, data []byte) {
	var envelope struct {
		Machine string `json:"machine"`
	}
	if err := json.Unmarshal(data, &envelope); err != nil {
		log.Printf("Ignoring invalid NATS message for %s: %v", machineID, err)
		return
	}
	// VP1 and VP2 share plc.PCH01, so a message that names a machine must name
	// this one. Single-machine topics (the filler and HMPS publishers) do not
	// send a machine field; those messages belong to the topic's machine.
	if envelope.Machine != "" && !strings.EqualFold(envelope.Machine, machineID) {
		log.Printf("Ignoring NATS message for %s carrying machine %q", machineID, envelope.Machine)
		return
	}

	var msg json.RawMessage
	msg = json.RawMessage(data)

	a.natsMutex.Lock()
	defer a.natsMutex.Unlock()

	a.natsCache[machineID] = &msg
	a.natsSeen[machineID] = time.Now()
	log.Printf("✓ Received NATS message for %s (%d bytes)", machineID, len(data))
}

// getNATSMetrics extracts metrics from cached NATS message for a machine
func (a *Aggregator) getNATSMetrics(machineID string) map[string]interface{} {
	a.natsMutex.RLock()
	cachedMsg := a.natsCache[machineID]
	seenAt := a.natsSeen[machineID]
	a.natsMutex.RUnlock()

	if cachedMsg == nil || time.Since(seenAt) > natsLiveWindow {
		return nil
	}

	var natsMsg map[string]interface{}
	if err := json.Unmarshal(*cachedMsg, &natsMsg); err != nil {
		log.Printf("Failed to unmarshal NATS message for %s: %v", machineID, err)
		return nil
	}

	return natsMsg
}

// Close closes all database connections
func (a *Aggregator) Close() error {
	return a.dbPool.Close()
}
