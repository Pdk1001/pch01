package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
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
		resp = extractHMPSMetrics(tags, resp, natsData)
		resp.ProductType = tagLabel(tags, "RECIPE_INDICATOR", machine.ProductTypes, "Product")
		resp.CartonFormat = tagLabel(tags, "HMPS_CURRENT_PRODUCT", machine.CartonFormats, "Recipe")
		return resp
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

// tagLabel names an integer tag's value from names. A value with no name is
// shown as "<fallback> <n>"; a missing tag gives "".
func tagLabel(tags map[string]interface{}, key string, names map[string]string, fallback string) string {
	v := getTagValue(tags, key, -1)
	if v < 0 {
		return ""
	}
	n := strconv.Itoa(int(v))
	if name := strings.TrimSpace(names[n]); name != "" {
		return name
	}
	return fallback + " " + n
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
	now := time.Now()
	return a.hmpsStoppages(machine, conn, now.Add(-24*time.Hour), now, dashboardStoppageLimit)
}

// hmpsStoppages lists the HMPS stops that overlap [from, to), newest first.
// See openStopLookback for stops with no end.
func (a *Aggregator) hmpsStoppages(machine *Machine, conn *sql.DB, from, to time.Time, limit int) []StoppageInfo {
	loc := plantLocation()
	rows, err := conn.Query(`
		SELECT d.stoppage_start_time, d.stoppage_end_time, d.duration_seconds,
		       d.reason_category, d.reason_detail
		FROM downtime_events d
		WHERE d.equipment_name = 'HMPS'
		  AND d.stoppage_start_time < $2
		  AND (d.stoppage_start_time >= $1
		       OR d.stoppage_end_time > $1
		       OR (d.stoppage_end_time IS NULL AND d.stoppage_start_time >= $4
		           AND NOT EXISTS (SELECT 1 FROM downtime_events later
		                           WHERE later.equipment_name = 'HMPS'
		                             AND later.stoppage_start_time > d.stoppage_start_time)))
		ORDER BY d.stoppage_start_time DESC
		LIMIT $3
	`, wallClock(from.In(loc)), wallClock(to.In(loc)), limit, wallClock(from.Add(-openStopLookback).In(loc)))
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
	now := time.Now()
	return a.fillerStoppages(machine, conn, now.Add(-24*time.Hour), now, dashboardStoppageLimit)
}

// fillerStoppages lists the filler stops that started in [from, to), newest first.
// fillerStoppages lists the filler stops that overlap [from, to), newest
// first. See openStopLookback for stops with no end.
func (a *Aggregator) fillerStoppages(machine *Machine, conn *sql.DB, from, to time.Time, limit int) []StoppageInfo {
	rows, err := conn.Query(`
		SELECT d.started_at, d.ended_at, d.duration_seconds, d.stop_reason, d.seq_fault_code, d.fault_description
		FROM downtime_events d
		WHERE d.started_at < $2
		  AND (d.started_at >= $1
		       OR d.ended_at > $1
		       OR (d.ended_at IS NULL AND d.started_at >= $4
		           AND NOT EXISTS (SELECT 1 FROM downtime_events later
		                           WHERE later.started_at > d.started_at)))
		ORDER BY d.started_at DESC
		LIMIT $3
	`, from, to, limit, from.Add(-openStopLookback))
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
		return nil, fmt.Errorf("database %s unavailable for %s: %w", machine.Database.Name, machine.ID, err)
	}

	resp := &DashboardResponse{
		MachineID:   machine.ID,
		MachineName: machine.Name,
		Status:      "UNKNOWN",
		LastUpdated: time.Now().UTC(),
	}

	// Handle VP1/VP2 (pch01_production) differently than other machines
	if machine.Database.Name == "pch01_production" {
		// No table records the VP's current state, so without live NATS data
		// it is OFFLINE. The monitor's open shift row is still real and is
		// shown; it is the same row Reporting uses.
		resp.Status = "OFFLINE"
		resp.LastUpdated = time.Time{}
		if seen, ok := a.lastNATSSeen(machine.ID); ok {
			resp.LastUpdated = seen.UTC()
		}
		resp.Stoppages = a.getRecentVPStoppages(machine, conn)

		var produced, runningSeconds, stoppedSeconds int64
		var efficiencyPct sql.NullFloat64
		// pch01_monitor writes pouches_produced; produced_count is an older
		// column that stays 0.
		err := conn.QueryRow(`
			SELECT COALESCE(pouches_produced, produced_count, 0),
			       COALESCE(running_seconds, 0), COALESCE(stopped_seconds, 0), efficiency_pct
			FROM shift_summaries
			WHERE LOWER(machine) = LOWER($1) AND started_at > $2
			ORDER BY started_at DESC
			LIMIT 1
		`, machine.ID, time.Now().Add(-openShiftWindow)).Scan(&produced, &runningSeconds, &stoppedSeconds, &efficiencyPct)
		switch {
		case err == sql.ErrNoRows:
			// No open shift row: nothing to show beyond the stops.
		case err != nil:
			return nil, fmt.Errorf("querying %s metrics: %w", machine.ID, err)
		default:
			resp.ShiftDataAvailable = true
			resp.ProducedShift = produced
			resp.Runtime = int(runningSeconds / 60)
			resp.Downtime = int(stoppedSeconds / 60)
			if efficiencyPct.Valid {
				resp.Efficiency = efficiencyPct.Float64
			}
			// Shift average in pouches/hr, as the live path computes it.
			resp.Rate = perHour(produced, runningSeconds)
		}
	} else {
		// Fillers and HMPS: no table mirrors their live state, so without live
		// NATS data the machine is OFFLINE. The filler monitors' shift rows and
		// the stoppage tables are still real records and are shown.
		resp.Status = "OFFLINE"
		resp.LastUpdated = time.Time{}
		if seen, ok := a.lastNATSSeen(machine.ID); ok {
			resp.LastUpdated = seen.UTC()
		}
		if kindOf(machine) == kindHMPS {
			resp.Stoppages = a.getRecentHMPSStoppages(machine, conn)
		} else {
			a.enrichNATSResponseWithCalculatedMetrics(machine, resp, conn)
		}
		applyDashboardPresentation(resp, machine)
		// The lifetime counter only comes from the controller.
		resp.TotalCounterAvailable = false
		resp.TotalCounter = 0
		return resp, nil
	}

	applyDashboardPresentation(resp, machine)
	return resp, nil
}

// perHour is count per hour of running time, or 0 without running time.
func perHour(count, runningSeconds int64) float64 {
	if count <= 0 || runningSeconds <= 0 {
		return 0
	}
	return float64(count) * 3600 / float64(runningSeconds)
}

func (a *Aggregator) getRecentVPStoppages(machine *Machine, conn *sql.DB) []StoppageInfo {
	now := time.Now()
	return a.vpStoppages(machine, conn, now.Add(-24*time.Hour), now, dashboardStoppageLimit)
}

// vpStoppages lists the VP1/VP2 stops that overlap [from, to), newest first.
func (a *Aggregator) vpStoppages(machine *Machine, conn *sql.DB, from, to time.Time, limit int) []StoppageInfo {
	downtimeTable := machine.Database.Tables["downtime"]
	if downtimeTable == "" {
		downtimeTable = "downtime_events"
	}

	// Stops that overlap [from, to); see openStopLookback for stops with no end.
	query := fmt.Sprintf(`
		SELECT d.started_at, COALESCE(d.ended_at, d.resolved_at), d.duration_seconds, d.reason
		FROM %[1]s d
		WHERE LOWER(d.machine) = LOWER($1)
		  AND d.started_at < $3
		  AND (d.started_at >= $2
		       OR COALESCE(d.ended_at, d.resolved_at) > $2
		       OR (COALESCE(d.ended_at, d.resolved_at) IS NULL AND d.started_at >= $5
		           AND NOT EXISTS (SELECT 1 FROM %[1]s later
		                           WHERE LOWER(later.machine) = LOWER(d.machine)
		                             AND later.started_at > d.started_at)))
		ORDER BY d.started_at DESC
		LIMIT $4
	`, downtimeTable)

	rows, err := conn.Query(query, machine.ID, from, to, limit, from.Add(-openStopLookback))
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
		return nil, fmt.Errorf("database %s unavailable for %s: %w", machine.Database.Name, machine.ID, err)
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

// lastNATSSeen returns when the last NATS message for machineID arrived.
func (a *Aggregator) lastNATSSeen(machineID string) (time.Time, bool) {
	a.natsMutex.RLock()
	defer a.natsMutex.RUnlock()
	seen, ok := a.natsSeen[machineID]
	return seen, ok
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
