package main

// Reporting and analytics read the tables each machine's own monitor writes:
//
//   - Filler 820 and Filler Rebuilt (filler820_monitor, filler_rebuilt_monitor):
//     one machine per database. shift_summaries has cans_produced and
//     running/stopped/held/fault/build_back seconds; downtime_events has
//     stop_reason, seq_fault_code and fault_description.
//   - VP1 and VP2 (pch01_monitor): both in pch01_production, keyed by machine.
//     shift_summaries has pouches_produced and running/stopped seconds;
//     downtime_events has started_at/ended_at.
//   - HMPS: no shift table. Live shift figures come from the controller over
//     NATS, daily figures from hmps_daily_reports, and stops from the HMPS
//     DowntimeTracker's downtime_events (zone-less plant wall-clock times).

import (
	"database/sql"
	"fmt"
	"log"
	"strings"
	"time"
)

const (
	// Plant shifts: day 07:00–19:00, night 19:00–07:00 local time, as in the
	// filler monitors and the downtime tracker.
	dayShiftHour   = 7
	nightShiftHour = 19

	// openShiftWindow matches enrichNATSResponseWithCalculatedMetrics: a
	// shift row older than this is not the current shift.
	openShiftWindow = 13 * time.Hour

	dashboardStoppageLimit = 50
	reportStoppageLimit    = 500

	// MTBF trend: a change of more than this fraction against the previous
	// period counts as improving or declining.
	mtbfTrendThreshold = 0.10
)

type machineKind int

const (
	kindFiller machineKind = iota
	kindVP
	kindHMPS
)

func kindOf(machine *Machine) machineKind {
	switch {
	case strings.EqualFold(machine.ID, "hmps"):
		return kindHMPS
	case machine.Database.Name == "pch01_production":
		return kindVP
	default:
		return kindFiller
	}
}

func plantLocation() *time.Location {
	loc, err := time.LoadLocation(Config.Server.Timezone)
	if err != nil {
		return time.UTC
	}
	return loc
}

// currentPlantShift returns the type and start of the shift running at now.
func currentPlantShift(now time.Time, loc *time.Location) (string, time.Time) {
	local := now.In(loc)
	day := time.Date(local.Year(), local.Month(), local.Day(), dayShiftHour, 0, 0, 0, loc)
	night := time.Date(local.Year(), local.Month(), local.Day(), nightShiftHour, 0, 0, 0, loc)
	switch {
	case local.Before(day):
		return "NIGHT", night.AddDate(0, 0, -1)
	case local.Before(night):
		return "DAY", day
	default:
		return "NIGHT", night
	}
}

func uptimePercent(runningSeconds, downSeconds float64) float64 {
	if total := runningSeconds + downSeconds; total > 0 {
		return runningSeconds / total * 100
	}
	return 0
}

// GetMachineReporting returns the current shift's figures and stops.
func (a *Aggregator) GetMachineReporting(machine *Machine, dateRange string) (*ReportingResponse, error) {
	conn, err := a.dbPool.GetConnection(machine.Database.Name, a.pgDSN)
	if err != nil {
		return nil, fmt.Errorf("database %s unavailable for %s: %w", machine.Database.Name, machine.ID, err)
	}

	now := time.Now()
	shiftType, shiftStart := currentPlantShift(now, plantLocation())
	resp := &ReportingResponse{
		MachineID:   machine.ID,
		MachineName: machine.Name,
		ShiftType:   shiftType,
		ShiftStart:  shiftStart,
		Stoppages:   []StoppageInfo{},
	}
	presentation := &DashboardResponse{}
	applyDashboardPresentation(presentation, machine)
	resp.CountUnit = presentation.CountUnit

	switch kindOf(machine) {
	case kindFiller:
		a.fillerShiftReport(machine, conn, resp, now)
	case kindVP:
		a.vpShiftReport(machine, conn, resp, now)
	case kindHMPS:
		a.hmpsShiftReport(machine, conn, resp, now)
	}
	return resp, nil
}

func (a *Aggregator) fillerShiftReport(machine *Machine, conn *sql.DB, resp *ReportingResponse, now time.Time) {
	var shiftType string
	var startedAt time.Time
	var endedAt sql.NullTime
	var produced sql.NullInt64
	var running, down int64
	var stoppageCount int
	err := conn.QueryRow(`
		SELECT shift_type, started_at, ended_at, cans_produced, running_seconds,
		       stopped_seconds + held_seconds + fault_seconds + build_back_seconds,
		       stoppage_count
		FROM shift_summaries
		WHERE started_at > $1
		ORDER BY started_at DESC
		LIMIT 1
	`, now.Add(-openShiftWindow)).Scan(&shiftType, &startedAt, &endedAt, &produced, &running, &down, &stoppageCount)
	if err != nil {
		if err != sql.ErrNoRows {
			log.Printf("Error querying %s shift report: %v", machine.ID, err)
		}
		resp.Stoppages = a.fillerStoppages(machine, conn, resp.ShiftStart, now, reportStoppageLimit)
		resp.StoppageCount = len(resp.Stoppages)
		return
	}

	end := now
	if endedAt.Valid {
		end = endedAt.Time
	}
	resp.ShiftDataAvailable = true
	resp.ShiftType = shiftType
	resp.ShiftStart = startedAt
	resp.ProducedCount = produced.Int64
	resp.Uptime = uptimePercent(float64(running), float64(down))
	resp.DowntimeMinutes = int(down / 60)
	resp.StoppageCount = stoppageCount
	resp.Stoppages = a.fillerStoppages(machine, conn, startedAt, end, reportStoppageLimit)
}

func (a *Aggregator) vpShiftReport(machine *Machine, conn *sql.DB, resp *ReportingResponse, now time.Time) {
	var shiftType string
	var startedAt time.Time
	var endedAt sql.NullTime
	var produced sql.NullInt64
	var running, stopped int64
	var stoppageCount int
	// pch01_monitor writes pouches_produced; produced_count is an older
	// column that stays 0.
	err := conn.QueryRow(`
		SELECT shift_type, started_at, ended_at, COALESCE(pouches_produced, produced_count),
		       running_seconds, stopped_seconds, stoppage_count
		FROM shift_summaries
		WHERE LOWER(machine) = LOWER($1) AND started_at > $2
		ORDER BY started_at DESC
		LIMIT 1
	`, machine.ID, now.Add(-openShiftWindow)).Scan(&shiftType, &startedAt, &endedAt, &produced, &running, &stopped, &stoppageCount)
	if err != nil {
		if err != sql.ErrNoRows {
			log.Printf("Error querying %s shift report: %v", machine.ID, err)
		}
		resp.Stoppages = a.vpStoppages(machine, conn, resp.ShiftStart, now, reportStoppageLimit)
		resp.StoppageCount = len(resp.Stoppages)
		return
	}

	end := now
	if endedAt.Valid {
		end = endedAt.Time
	}
	resp.ShiftDataAvailable = true
	resp.ShiftType = shiftType
	resp.ShiftStart = startedAt
	resp.ProducedCount = produced.Int64
	resp.Uptime = uptimePercent(float64(running), float64(stopped))
	resp.DowntimeMinutes = int(stopped / 60)
	// The monitor's count includes stops too short to be logged as events.
	resp.StoppageCount = stoppageCount
	resp.Stoppages = a.vpStoppages(machine, conn, startedAt, end, reportStoppageLimit)
}

func (a *Aggregator) hmpsShiftReport(machine *Machine, conn *sql.DB, resp *ReportingResponse, now time.Time) {
	// The controller keeps HMPS shift figures; they reach us only over NATS.
	if live := a.extractMetricsFromNATS(machine.ID, machine); live != nil && live.ShiftDataAvailable {
		resp.ShiftDataAvailable = true
		resp.ProducedCount = live.ProducedShift
		resp.Uptime = live.Efficiency
		resp.DowntimeMinutes = live.Downtime
	}
	resp.Stoppages = a.hmpsStoppages(machine, conn, resp.ShiftStart, now, reportStoppageLimit)
	resp.StoppageCount = len(resp.Stoppages)
}

// periodTotals is recorded running and non-running time and the number of
// stops over a period. ok is false when the period has no shift data.
type periodTotals struct {
	runningSeconds float64
	downSeconds    float64
	stops          int
	ok             bool
}

// plus adds two periods' totals.
func (t periodTotals) plus(o periodTotals) periodTotals {
	return periodTotals{
		runningSeconds: t.runningSeconds + o.runningSeconds,
		downSeconds:    t.downSeconds + o.downSeconds,
		stops:          t.stops + o.stops,
		ok:             t.ok || o.ok,
	}
}

func (t periodTotals) mtbfHours() *float64 {
	if !t.ok || t.stops == 0 || t.runningSeconds <= 0 {
		return nil
	}
	h := t.runningSeconds / 3600 / float64(t.stops)
	return &h
}

func (t periodTotals) availability() *float64 {
	if !t.ok || t.runningSeconds+t.downSeconds <= 0 {
		return nil
	}
	v := uptimePercent(t.runningSeconds, t.downSeconds)
	return &v
}

// mtbfTrend compares this period's MTBF with the previous period's.
func mtbfTrend(current, previous *float64) string {
	if current == nil || previous == nil || *previous <= 0 {
		return ""
	}
	switch change := (*current - *previous) / *previous; {
	case change > mtbfTrendThreshold:
		return "↑ improving"
	case change < -mtbfTrendThreshold:
		return "↓ declining"
	default:
		return "→ stable"
	}
}

// GetMachineAnalytics computes availability, MTBF and fault frequency from
// recorded data over the last periodDays. Performance, quality and OEE stay
// null: no machine records a rated speed, shift target or reject count.
func (a *Aggregator) GetMachineAnalytics(machine *Machine, periodDays int) (*AnalyticsResponse, error) {
	conn, err := a.dbPool.GetConnection(machine.Database.Name, a.pgDSN)
	if err != nil {
		return nil, fmt.Errorf("database %s unavailable for %s: %w", machine.Database.Name, machine.ID, err)
	}

	now := time.Now()
	period := time.Duration(periodDays) * 24 * time.Hour
	from, prevFrom := now.Add(-period), now.Add(-2*period)

	resp := &AnalyticsResponse{
		MachineID:      machine.ID,
		MachineName:    machine.Name,
		PeriodDays:     periodDays,
		FaultFrequency: map[string]interface{}{},
	}

	var current, previous periodTotals
	var stopsNote string
	noDataNote := fmt.Sprintf("No shift data recorded in the last %d days.", periodDays)
	switch kindOf(machine) {
	case kindFiller:
		current = a.fillerTotals(machine, conn, from, now)
		previous = a.fillerTotals(machine, conn, prevFrom, from)
		resp.FaultFrequency = a.fillerFaultFrequency(machine, conn, from, now)
		stopsNote = "MTBF counts FAULT stops only; held, build-back and operator stops are excluded."
	case kindVP:
		current = a.vpTotals(machine, conn, from, now)
		previous = a.vpTotals(machine, conn, prevFrom, from)
		resp.FaultFrequency = a.vpFaultFrequency(machine, conn, from, now)
		stopsNote = "MTBF counts every stop the monitor records; VP stops carry no reason yet."
	case kindHMPS:
		current = a.hmpsTotals(machine, conn, from, now)
		previous = a.hmpsTotals(machine, conn, prevFrom, from)
		resp.FaultFrequency = a.hmpsFaultFrequency(machine, conn, from, now)
		stopsNote = "MTBF counts the DowntimeTracker's stops on days that have an HMPS daily report."
		noDataNote = "No HMPS daily report yet. The DowntimeTracker writes one for each production day at 07:00 the next morning, and no live controller data is available."
		if live, start, ok := a.hmpsLiveDay(machine, conn, now); ok {
			current = current.plus(live)
			resp.LiveFrom = &start
			stopsNote = "MTBF counts the DowntimeTracker's stops on days that have an HMPS daily report, plus the current production day."
			resp.Notes = append(resp.Notes, fmt.Sprintf(
				"Includes the current production day since %s from live controller timers. Its daily report replaces it at 07:00 tomorrow.",
				start.Format("07:00 on 2006-01-02")))
		}
	}

	resp.RunningHours = current.runningSeconds / 3600
	resp.Stops = current.stops
	resp.Availability = current.availability()
	resp.MTBF = current.mtbfHours()
	resp.MTBFTrend = mtbfTrend(resp.MTBF, previous.mtbfHours())

	if !current.ok {
		resp.Notes = append(resp.Notes, noDataNote)
	} else {
		resp.Notes = append(resp.Notes, stopsNote)
		if current.stops == 0 {
			resp.Notes = append(resp.Notes, "No stops recorded in this period, so MTBF cannot be calculated.")
		}
	}
	resp.Notes = append(resp.Notes,
		"Performance needs a rated speed or shift target, which no machine records yet.",
		"Quality needs reject counts, which are not recorded.",
		"OEE needs availability, performance and quality.")
	return resp, nil
}

func (a *Aggregator) fillerTotals(machine *Machine, conn *sql.DB, from, to time.Time) periodTotals {
	var t periodTotals
	var shifts int
	err := conn.QueryRow(`
		SELECT COUNT(*),
		       COALESCE(SUM(running_seconds), 0),
		       COALESCE(SUM(stopped_seconds + held_seconds + fault_seconds + build_back_seconds), 0)
		FROM shift_summaries
		WHERE started_at >= $1 AND started_at < $2
	`, from, to).Scan(&shifts, &t.runningSeconds, &t.downSeconds)
	if err != nil {
		log.Printf("Error querying %s shift totals: %v", machine.ID, err)
		return periodTotals{}
	}
	if err := conn.QueryRow(`
		SELECT COUNT(*) FROM downtime_events
		WHERE stop_reason = 'FAULT' AND started_at >= $1 AND started_at < $2
	`, from, to).Scan(&t.stops); err != nil {
		log.Printf("Error counting %s fault stops: %v", machine.ID, err)
		return periodTotals{}
	}
	t.ok = shifts > 0
	return t
}

func (a *Aggregator) vpTotals(machine *Machine, conn *sql.DB, from, to time.Time) periodTotals {
	var t periodTotals
	var shifts int
	err := conn.QueryRow(`
		SELECT COUNT(*),
		       COALESCE(SUM(running_seconds), 0),
		       COALESCE(SUM(stopped_seconds), 0),
		       COALESCE(SUM(stoppage_count), 0)
		FROM shift_summaries
		WHERE LOWER(machine) = LOWER($1) AND started_at >= $2 AND started_at < $3
	`, machine.ID, from, to).Scan(&shifts, &t.runningSeconds, &t.downSeconds, &t.stops)
	if err != nil {
		log.Printf("Error querying %s shift totals: %v", machine.ID, err)
		return periodTotals{}
	}
	t.ok = shifts > 0
	return t
}

// hmpsTotals uses hmps_daily_reports (production_date is a YYYY-MM-DD text
// key) and counts the tracker's stops on the same production dates.
// Idle time counts as non-running, as on the dashboard.
func (a *Aggregator) hmpsTotals(machine *Machine, conn *sql.DB, from, to time.Time) periodTotals {
	loc := plantLocation()
	fromDate, toDate := from.In(loc).Format("2006-01-02"), to.In(loc).Format("2006-01-02")
	var t periodTotals
	var days int
	err := conn.QueryRow(`
		SELECT COUNT(*),
		       COALESCE(SUM(ds_running_seconds + ns_running_seconds), 0),
		       COALESCE(SUM(ds_idle_seconds + ns_idle_seconds + ds_down_seconds + ns_down_seconds), 0)
		FROM hmps_daily_reports
		WHERE production_date >= $1 AND production_date < $2
	`, fromDate, toDate).Scan(&days, &t.runningSeconds, &t.downSeconds)
	if err != nil {
		log.Printf("Error querying %s daily report totals: %v", machine.ID, err)
		return periodTotals{}
	}
	if err := conn.QueryRow(`
		SELECT COUNT(*) FROM downtime_events
		WHERE equipment_name = 'HMPS'
		  AND shift_date::text IN (
		      SELECT production_date FROM hmps_daily_reports
		      WHERE production_date >= $1 AND production_date < $2)
	`, fromDate, toDate).Scan(&t.stops); err != nil {
		log.Printf("Error counting %s stops: %v", machine.ID, err)
		return periodTotals{}
	}
	t.ok = days > 0
	return t
}

// productionDayStart is the 07:00 that began the production day running at now.
func productionDayStart(now time.Time, loc *time.Location) time.Time {
	local := now.In(loc)
	start := time.Date(local.Year(), local.Month(), local.Day(), dayShiftHour, 0, 0, 0, loc)
	if local.Before(start) {
		start = start.AddDate(0, 0, -1)
	}
	return start
}

// hmpsLiveDay is the current production day so far: running, idle and down
// time from the controller's live day- and night-shift timers, and the
// tracker's stops since 07:00. The controller clears both shifts' timers for
// the new day at 07:00, so they hold only this production day. ok is false
// without live data, or once the day has its own daily report.
func (a *Aggregator) hmpsLiveDay(machine *Machine, conn *sql.DB, now time.Time) (periodTotals, time.Time, bool) {
	natsData := a.getNATSMetrics(machine.ID)
	if natsData == nil {
		return periodTotals{}, time.Time{}, false
	}
	tags, _ := natsData["tags"].(map[string]interface{})
	if getTagValue(tags, "HMPS_DS_RUNNING_TIME", -1) < 0 {
		return periodTotals{}, time.Time{}, false
	}

	loc := plantLocation()
	start := productionDayStart(now, loc)
	var reported bool
	if err := conn.QueryRow(`SELECT EXISTS (SELECT 1 FROM hmps_daily_reports WHERE production_date = $1)`,
		start.Format("2006-01-02")).Scan(&reported); err != nil {
		log.Printf("Error checking %s daily report: %v", machine.ID, err)
		return periodTotals{}, time.Time{}, false
	}
	if reported {
		return periodTotals{}, time.Time{}, false
	}

	var t periodTotals
	for _, prefix := range []string{"HMPS_DS_", "HMPS_NS_"} {
		t.runningSeconds += getTagValue(tags, prefix+"RUNNING_TIME", 0)
		t.downSeconds += getTagValue(tags, prefix+"IDLE_TIME", 0) + getTagValue(tags, prefix+"DOWN_TIME", 0)
	}
	if err := conn.QueryRow(`
		SELECT COUNT(*) FROM downtime_events
		WHERE equipment_name = 'HMPS' AND stoppage_start_time >= $1 AND stoppage_start_time < $2
	`, wallClock(start), wallClock(now.In(loc))).Scan(&t.stops); err != nil {
		log.Printf("Error counting %s stops today: %v", machine.ID, err)
		return periodTotals{}, time.Time{}, false
	}
	t.ok = t.runningSeconds+t.downSeconds > 0
	return t, start, t.ok
}

func scanFaultFrequency(machine *Machine, rows *sql.Rows, err error) map[string]interface{} {
	freq := map[string]interface{}{}
	if err != nil {
		log.Printf("Error querying %s fault frequency: %v", machine.ID, err)
		return freq
	}
	defer rows.Close()
	for rows.Next() {
		var label string
		var count int
		if err := rows.Scan(&label, &count); err != nil {
			log.Printf("Error scanning %s fault frequency: %v", machine.ID, err)
			continue
		}
		freq[label] = count
	}
	if err := rows.Err(); err != nil {
		log.Printf("Error reading %s fault frequency: %v", machine.ID, err)
	}
	return freq
}

// fillerFaultFrequency labels FAULT stops by their fault description and
// other stops by their state (HELD, BUILD_BACK, STOPPED).
func (a *Aggregator) fillerFaultFrequency(machine *Machine, conn *sql.DB, from, to time.Time) map[string]interface{} {
	rows, err := conn.Query(`
		SELECT CASE WHEN stop_reason = 'FAULT'
		            THEN COALESCE(NULLIF(fault_description, ''), 'FAULT')
		            ELSE COALESCE(stop_reason, 'Unknown') END AS label,
		       COUNT(*)
		FROM downtime_events
		WHERE started_at >= $1 AND started_at < $2
		GROUP BY 1
		ORDER BY 2 DESC
		LIMIT 10
	`, from, to)
	return scanFaultFrequency(machine, rows, err)
}

// vpFaultFrequency lists only stops that carry a reason; pch01_monitor does
// not record one yet, so this is usually empty.
func (a *Aggregator) vpFaultFrequency(machine *Machine, conn *sql.DB, from, to time.Time) map[string]interface{} {
	rows, err := conn.Query(`
		SELECT reason, COUNT(*)
		FROM downtime_events
		WHERE LOWER(machine) = LOWER($1) AND reason IS NOT NULL AND reason <> ''
		  AND started_at >= $2 AND started_at < $3
		GROUP BY 1
		ORDER BY 2 DESC
		LIMIT 10
	`, machine.ID, from, to)
	return scanFaultFrequency(machine, rows, err)
}

func (a *Aggregator) hmpsFaultFrequency(machine *Machine, conn *sql.DB, from, to time.Time) map[string]interface{} {
	loc := plantLocation()
	rows, err := conn.Query(`
		SELECT COALESCE(NULLIF(reason_detail, ''), NULLIF(reason_category, ''), 'Unknown'), COUNT(*)
		FROM downtime_events
		WHERE equipment_name = 'HMPS'
		  AND stoppage_start_time >= $1 AND stoppage_start_time < $2
		GROUP BY 1
		ORDER BY 2 DESC
		LIMIT 10
	`, wallClock(from.In(loc)), wallClock(to.In(loc)))
	return scanFaultFrequency(machine, rows, err)
}
