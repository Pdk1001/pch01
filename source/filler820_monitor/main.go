package main

import (
	"bufio"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	_ "time/tzdata" // embed IANA timezone DB — required on Windows Server

	_ "github.com/lib/pq"
	natsgo "github.com/nats-io/nats.go"
)

// ─── Config ───────────────────────────────────────────────────────────────────

type Config struct {
	NatsURL         string `json:"nats_url"`
	NatsTopic       string `json:"nats_topic"`
	PostgresDSN     string `json:"postgres_dsn"`
	APIPort         string `json:"api_port"`
	DayShiftStart   string `json:"day_shift_start"`   // e.g. "07:00"
	NightShiftStart string `json:"night_shift_start"` // e.g. "19:00"
	Timezone        string `json:"timezone"`          // IANA name e.g. "Africa/Johannesburg"
}

func loadConfig(path string) (*Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var cfg Config
	if err := json.NewDecoder(f).Decode(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func parseHour(s string) int {
	parts := strings.SplitN(s, ":", 2)
	if len(parts) < 1 {
		return 0
	}
	h, _ := strconv.Atoi(parts[0])
	return h
}

// ─── NATS / PLC data ──────────────────────────────────────────────────────────

type TagValue struct {
	Value     interface{} `json:"value"`
	Quality   string      `json:"quality"`
	Timestamp time.Time   `json:"timestamp"`
}

type NATSMessage struct {
	Topic     string              `json:"topic"`
	Timestamp time.Time           `json:"timestamp"`
	Tags      map[string]TagValue `json:"tags"`
}

// PlcSnapshot holds decoded tag values from one NATS poll cycle.
type PlcSnapshot struct {
	At               time.Time `json:"at"`
	SeqRun           bool      `json:"seq_run"`
	SeqStopped       bool      `json:"seq_stopped"`
	SeqHeld          bool      `json:"seq_held"`
	SeqHolding       bool      `json:"seq_holding"`
	SeqReady         bool      `json:"seq_ready"`
	SeqStopping      bool      `json:"seq_stopping"`
	SeqAborting      bool      `json:"seq_aborting"`
	SeqAborted       bool      `json:"seq_aborted"`
	SeqRestarting    bool      `json:"seq_restarting"`
	SeqFltGen        bool      `json:"seq_flt_gen"`
	SeqEStop         bool      `json:"seq_estop"`
	SeqInterlock     bool      `json:"seq_interlock"`
	SeqAlarm         bool      `json:"seq_alarm"`
	SeqStCode        int64     `json:"seq_st_code"`
	SeqStep          int64     `json:"seq_step"`
	SeqFaultCode     int64     `json:"seq_fault_code"`
	EmStFlt          bool      `json:"em_st_flt"`
	EmFaultCode      int64     `json:"em_fault_code"`
	EmStep           int64     `json:"em_step"`
	EmAutoMan        bool      `json:"em_automan"`
	CanStop          bool      `json:"can_stop"`
	BuildBackEn      bool      `json:"build_back_en"`
	BuildBackAccMs   int64     `json:"build_back_acc_ms"`
	CanProductionCnt int64     `json:"can_production_cnt"`
	CanTotalCnt      int64     `json:"can_total_cnt"`
	CansPerMin       int64     `json:"cans_per_min"`
	RecipeTypeID     int64     `json:"recipe_type_id"`
	RecipeName       string    `json:"recipe_name,omitempty"`
}

func boolVal(tags map[string]TagValue, name string) bool {
	tv, ok := tags[name]
	if !ok || !strings.EqualFold(tv.Quality, "GOOD") { // publishers send "Good"
		return false
	}
	switch v := tv.Value.(type) {
	case bool:
		return v
	case float64:
		return v != 0
	}
	return false
}

func strVal(tags map[string]TagValue, name string) string {
	tv, ok := tags[name]
	if !ok || !strings.EqualFold(tv.Quality, "GOOD") { // publishers send "Good"
		return ""
	}
	if s, ok := tv.Value.(string); ok {
		return strings.TrimRight(s, "\x00")
	}
	return ""
}

func intVal(tags map[string]TagValue, name string) int64 {
	tv, ok := tags[name]
	if !ok || !strings.EqualFold(tv.Quality, "GOOD") { // publishers send "Good"
		return 0
	}
	switch v := tv.Value.(type) {
	case float64:
		return int64(v)
	case int64:
		return v
	case int:
		return int64(v)
	}
	return 0
}

func decodeSnapshot(msg *NATSMessage) *PlcSnapshot {
	t := msg.Tags
	return &PlcSnapshot{
		At:               msg.Timestamp,
		SeqRun:           boolVal(t, "SEQ_RUN"),
		SeqStopped:       boolVal(t, "SEQ_STOPPED"),
		SeqHeld:          boolVal(t, "SEQ_HELD"),
		SeqHolding:       boolVal(t, "SEQ_HOLDING"),
		SeqReady:         boolVal(t, "SEQ_READY"),
		SeqStopping:      boolVal(t, "SEQ_STOPPING"),
		SeqAborting:      boolVal(t, "SEQ_ABORTING"),
		SeqAborted:       boolVal(t, "SEQ_ABORTED"),
		SeqRestarting:    boolVal(t, "SEQ_RESTARTING"),
		SeqFltGen:        boolVal(t, "SEQ_FLT_GEN"),
		SeqEStop:         boolVal(t, "SEQ_ESTOP"),
		SeqInterlock:     boolVal(t, "SEQ_INTERLOCK"),
		SeqAlarm:         boolVal(t, "SEQ_ALARM"),
		SeqStCode:        intVal(t, "SEQ_ST_CODE"),
		SeqStep:          intVal(t, "SEQ_STEP"),
		SeqFaultCode:     intVal(t, "SEQ_FAULT_CODE"),
		EmStFlt:          boolVal(t, "EM_ST_FLT"),
		EmFaultCode:      intVal(t, "EM_FAULT_CODE"),
		EmStep:           intVal(t, "EM_STEP"),
		EmAutoMan:        boolVal(t, "EM_AUTOMAN"),
		CanStop:          boolVal(t, "CAN_STOP"),
		BuildBackEn:      boolVal(t, "BUILD_BACK_EN"),
		BuildBackAccMs:   intVal(t, "BUILD_BACK_ACC"),
		CanProductionCnt: intVal(t, "CAN_PRODUCTION_COUNT"),
		CanTotalCnt:      intVal(t, "CAN_TOTAL_COUNT"),
		CansPerMin:       intVal(t, "CANS_PER_MIN"),
		RecipeTypeID:     intVal(t, "RECIPE_TYPE_ID"),
		RecipeName:       strVal(t, "RECIPE_NAME"),
	}
}

// stopReason classifies the type of stoppage from the current snapshot state.
func stopReason(s *PlcSnapshot) string {
	if s.SeqEStop {
		return "ESTOP"
	}
	if s.SeqFltGen || s.EmStFlt {
		return "FAULT"
	}
	if s.SeqInterlock {
		return "INTERLOCK"
	}
	if s.SeqAborted || s.SeqAborting {
		return "ABORTED"
	}
	if s.BuildBackEn {
		return "BUILD_BACK"
	}
	if s.SeqHeld || s.SeqHolding {
		return "HELD"
	}
	if s.SeqStopped || s.SeqStopping {
		return "STOPPED"
	}
	return "UNKNOWN"
}

// ─── Shift helpers ────────────────────────────────────────────────────────────

type ShiftType string

const (
	ShiftDay   ShiftType = "DAY"
	ShiftNight ShiftType = "NIGHT"
)

// shiftFor returns the shift type and canonical start time of the shift containing t.
func shiftFor(t time.Time, dayHour, nightHour int) (ShiftType, time.Time) {
	loc := t.Location()
	y, m, d := t.Date()
	h := t.Hour()
	if h >= dayHour && h < nightHour {
		return ShiftDay, time.Date(y, m, d, dayHour, 0, 0, 0, loc)
	}
	if h >= nightHour {
		return ShiftNight, time.Date(y, m, d, nightHour, 0, 0, 0, loc)
	}
	// Before dayHour — still in the night shift that started yesterday
	yest := t.AddDate(0, 0, -1)
	y2, m2, d2 := yest.Date()
	return ShiftNight, time.Date(y2, m2, d2, nightHour, 0, 0, 0, loc)
}

// shiftEnd returns the time at which the shift containing startAt ends.
func shiftEnd(startAt time.Time, dayHour, nightHour int) time.Time {
	loc := startAt.Location()
	y, m, d := startAt.Date()
	h := startAt.Hour()
	if h == dayHour {
		return time.Date(y, m, d, nightHour, 0, 0, 0, loc)
	}
	// Night shift ends at day start the next day
	return time.Date(y, m, d+1, dayHour, 0, 0, 0, loc)
}

// ─── Monitor state ────────────────────────────────────────────────────────────

type currentShift struct {
	id               int64
	shiftType        ShiftType
	startedAt        time.Time
	cansAtStart      int64
	runSeconds       int64
	stoppedSeconds   int64
	heldSeconds      int64
	buildBackSeconds int64
	faultSeconds     int64
	stoppageCount    int64
	lastRecipeID     int64
}

func (s *currentShift) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		ID               int64     `json:"id"`
		ShiftType        ShiftType `json:"shift_type"`
		StartedAt        time.Time `json:"started_at"`
		CansAtStart      int64     `json:"cans_at_start"`
		RunSeconds       int64     `json:"running_seconds"`
		StoppedSeconds   int64     `json:"stopped_seconds"`
		HeldSeconds      int64     `json:"held_seconds"`
		BuildBackSeconds int64     `json:"build_back_seconds"`
		FaultSeconds     int64     `json:"fault_seconds"`
		StoppageCount    int64     `json:"stoppage_count"`
		RecipeTypeID     int64     `json:"recipe_type_id"`
	}{
		ID:               s.id,
		ShiftType:        s.shiftType,
		StartedAt:        s.startedAt,
		CansAtStart:      s.cansAtStart,
		RunSeconds:       s.runSeconds,
		StoppedSeconds:   s.stoppedSeconds,
		HeldSeconds:      s.heldSeconds,
		BuildBackSeconds: s.buildBackSeconds,
		FaultSeconds:     s.faultSeconds,
		StoppageCount:    s.stoppageCount,
		RecipeTypeID:     s.lastRecipeID,
	})
}

type openDowntime struct {
	id        int64
	startedAt time.Time
	reason    string
}

type Monitor struct {
	cfg        *Config
	db         *sql.DB
	dayHour    int
	nightHour  int
	loc        *time.Location   // configured local timezone (e.g. Africa/Johannesburg)
	faultCodes map[int64]string // fault code → description (loaded from fault_codes.csv)
	reportsDir string           // directory where shift reports are written

	mu         sync.RWMutex
	latest     *PlcSnapshot // latest decoded snapshot (updated by NATS goroutine)
	wasRunning bool         // previous SEQ_RUN state for transition detection
	lastAt     time.Time    // last accumulation timestamp
	firstTick  bool         // true until first tick with data has completed

	shift    *currentShift // current open shift (nil before first NATS message)
	downtime *openDowntime // current open downtime event (nil when running)
}

func newMonitor(cfg *Config, db *sql.DB, loc *time.Location, faultCodes map[int64]string, reportsDir string) *Monitor {
	return &Monitor{
		cfg:        cfg,
		db:         db,
		dayHour:    parseHour(cfg.DayShiftStart),
		nightHour:  parseHour(cfg.NightShiftStart),
		loc:        loc,
		faultCodes: faultCodes,
		reportsDir: reportsDir,
		firstTick:  true,
	}
}

// loadFaultCodes reads fault_codes.csv — format: code,description
// Lines starting with # or the header row ("code,") are skipped.
// Returns an empty map if the file does not exist (not a fatal error).
func loadFaultCodes(path string) map[int64]string {
	codes := make(map[int64]string)
	f, err := os.Open(path)
	if err != nil {
		return codes // file is optional
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	headerSeen := false
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if !headerSeen {
			headerSeen = true
			continue // skip the header row
		}
		parts := strings.SplitN(line, ",", 2)
		if len(parts) < 2 {
			continue
		}
		code, err := strconv.ParseInt(strings.TrimSpace(parts[0]), 10, 64)
		if err != nil {
			continue
		}
		codes[code] = strings.TrimSpace(parts[1])
	}
	return codes
}

// faultDesc returns a human-readable fault description for the given codes.
func (m *Monitor) faultDesc(seqCode, emCode int64) string {
	if seqCode != 0 {
		if d, ok := m.faultCodes[seqCode]; ok {
			return d
		}
		return fmt.Sprintf("SEQ fault %d (unknown — update fault_codes.csv)", seqCode)
	}
	if emCode != 0 {
		if d, ok := m.faultCodes[emCode]; ok {
			return d
		}
		return fmt.Sprintf("EM fault %d (unknown — update fault_codes.csv)", emCode)
	}
	return ""
}

// reasonDefaults provides maintenance-facing descriptions for each stop-reason
// category when no specific fault code is present.
var reasonDefaults = map[string]string{
	"ESTOP":      "Emergency stop activated — ZSI11010 (820 E-STOP) circuit active. Locate and release all E-stop buttons, then Reset to IDLE.",
	"FAULT":      "Machine fault — check SEQ/EM fault code for details.",
	"INTERLOCK":  "Interlock active — safety gate or process interlock condition preventing run. Check all safety gates and interlock contacts.",
	"ABORTED":    "Machine aborted — E-stop or critical fault during operation. Full stop required. Reset to IDLE before restart.",
	"BUILD_BACK": "Downstream accumulation full — filler paused waiting for downstream conveyor to clear. If >1 second, fault code 65 is raised.",
	"HELD":       "Machine paused mid-cycle — new device fault/alarm detected, or operator Hold command. Clear fault then press RESTART on HMI (no full re-start needed).",
	"STOPPED":    "Machine stopped — operator Stop command from HMI or SCADA. Press START to resume production.",
	"UNKNOWN":    "Unknown stop state — check PLC for active faults.",
}

func reasonDefaultDesc(reason string) string {
	return reasonDefaults[reason]
}

// ─── Database schema ──────────────────────────────────────────────────────────

func initDB(db *sql.DB) error {
	_, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS shift_summaries (
		id                 SERIAL PRIMARY KEY,
		shift_date         DATE        NOT NULL,
		shift_type         VARCHAR(5)  NOT NULL,
		started_at         TIMESTAMPTZ NOT NULL,
		ended_at           TIMESTAMPTZ,
		cans_start         BIGINT,
		cans_end           BIGINT,
		cans_produced      BIGINT,
		running_seconds    INT NOT NULL DEFAULT 0,
		stopped_seconds    INT NOT NULL DEFAULT 0,
		held_seconds       INT NOT NULL DEFAULT 0,
		build_back_seconds INT NOT NULL DEFAULT 0,
		fault_seconds      INT NOT NULL DEFAULT 0,
		stoppage_count     INT NOT NULL DEFAULT 0,
		recipe_type_id     SMALLINT,
		created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		UNIQUE(shift_date, shift_type)
	);

	CREATE TABLE IF NOT EXISTS downtime_events (
		id                SERIAL PRIMARY KEY,
		shift_id          INT REFERENCES shift_summaries(id),
		started_at        TIMESTAMPTZ NOT NULL,
		ended_at          TIMESTAMPTZ,
		duration_seconds  INT,
		stop_reason       VARCHAR(20),
		seq_fault_code    SMALLINT,
		em_fault_code     SMALLINT,
		fault_description VARCHAR(200),
		created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);
	`)
	if err != nil {
		return err
	}
	// Migration: add fault_description if upgrading from an older schema.
	_, err = db.Exec(`ALTER TABLE downtime_events ADD COLUMN IF NOT EXISTS fault_description VARCHAR(200)`)
	return err
}

// closeOrphanedDowntimeEvents closes any downtime_events that are still open (ended_at IS NULL).
// These are leftovers from a previous service run that was stopped while the machine was down.
// Duration is calculated from the actual timestamps so the data remains useful for analysis.
func closeOrphanedDowntimeEvents(db *sql.DB) error {
	result, err := db.Exec(`
		UPDATE downtime_events
		SET    ended_at         = created_at,
		       duration_seconds = 0
		WHERE  ended_at IS NULL`)
	if err != nil {
		return fmt.Errorf("closeOrphanedDowntimeEvents: %w", err)
	}
	n, _ := result.RowsAffected()
	if n > 0 {
		log.Printf("Startup cleanup: closed %d orphaned open downtime event(s) from previous run (duration set to 0)", n)
	}
	return nil
}

// backfillFaultDescriptions updates any downtime_events rows that still have a
// NULL fault_description, using the current in-memory fault-code table first,
// then the reason-default descriptions as a fallback.
func backfillFaultDescriptions(db *sql.DB, faultCodes map[int64]string) error {
	rows, err := db.Query(`
		SELECT id, stop_reason, seq_fault_code, em_fault_code
		FROM   downtime_events
		WHERE  fault_description IS NULL`)
	if err != nil {
		return fmt.Errorf("backfillFaultDescriptions query: %w", err)
	}
	type row struct {
		id      int64
		reason  string
		seqCode int64
		emCode  int64
	}
	var todo []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.reason, &r.seqCode, &r.emCode); err != nil {
			continue
		}
		todo = append(todo, r)
	}
	rows.Close()

	updated := 0
	for _, r := range todo {
		var desc string
		if r.seqCode != 0 {
			if d, ok := faultCodes[r.seqCode]; ok {
				desc = d
			} else {
				desc = fmt.Sprintf("SEQ fault %d (unknown \u2014 update fault_codes.csv)", r.seqCode)
			}
		} else if r.emCode != 0 {
			if d, ok := faultCodes[r.emCode]; ok {
				desc = d
			} else {
				desc = fmt.Sprintf("EM fault %d (unknown \u2014 update fault_codes.csv)", r.emCode)
			}
		}
		if desc == "" {
			desc = reasonDefaultDesc(r.reason)
		}
		if desc == "" {
			continue
		}
		if _, err := db.Exec(`UPDATE downtime_events SET fault_description=$1 WHERE id=$2`, desc, r.id); err != nil {
			log.Printf("backfill id=%d: %v", r.id, err)
			continue
		}
		updated++
	}
	if updated > 0 {
		log.Printf("Startup backfill: updated fault_description on %d downtime event(s)", updated)
	}
	return nil
}

// openShift opens (or resumes after restart) a shift. Idempotent via ON CONFLICT DO NOTHING.
func (m *Monitor) openShift(now time.Time, cansNow int64) error {
	shiftType, startAt := shiftFor(now, m.dayHour, m.nightHour)
	shiftDate := startAt.Format("2006-01-02")

	// Insert only if not already present (restart safety)
	_, err := m.db.Exec(`
		INSERT INTO shift_summaries (shift_date, shift_type, started_at, cans_start)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (shift_date, shift_type) DO NOTHING`,
		shiftDate, string(shiftType), startAt, cansNow,
	)
	if err != nil {
		return fmt.Errorf("openShift INSERT: %w", err)
	}

	// Load the row (existing or just-inserted) to pick up any prior accumulated data
	s := &currentShift{shiftType: shiftType, startedAt: startAt}
	err = m.db.QueryRow(`
		SELECT id, COALESCE(cans_start,0), running_seconds, stopped_seconds,
		       held_seconds, build_back_seconds, fault_seconds,
		       stoppage_count, COALESCE(recipe_type_id, 0)
		FROM shift_summaries
		WHERE shift_date=$1 AND shift_type=$2`,
		shiftDate, string(shiftType),
	).Scan(&s.id, &s.cansAtStart, &s.runSeconds, &s.stoppedSeconds,
		&s.heldSeconds, &s.buildBackSeconds, &s.faultSeconds,
		&s.stoppageCount, &s.lastRecipeID)
	if err != nil {
		return fmt.Errorf("openShift SELECT: %w", err)
	}

	resumed := s.runSeconds > 0 || s.stoppedSeconds > 0
	log.Printf("Shift opened: %s %s id=%d cansAtStart=%d (resumed=%v)",
		shiftDate, shiftType, s.id, s.cansAtStart, resumed)
	m.shift = s
	return nil
}

// closeShift finalises the shift row and clears m.shift.
func (m *Monitor) closeShift(endAt time.Time, cansNow int64) error {
	if m.shift == nil {
		return nil
	}
	s := m.shift
	cansProduced := cansNow - s.cansAtStart
	if cansProduced < 0 {
		cansProduced = 0 // counter was reset during shift
	}
	var recipeID *int64
	if s.lastRecipeID > 0 {
		recipeID = &s.lastRecipeID
	}
	_, err := m.db.Exec(`
		UPDATE shift_summaries SET
			ended_at           = $1,
			cans_end           = $2,
			cans_produced      = $3,
			running_seconds    = $4,
			stopped_seconds    = $5,
			held_seconds       = $6,
			build_back_seconds = $7,
			fault_seconds      = $8,
			stoppage_count     = $9,
			recipe_type_id     = $10
		WHERE id = $11`,
		endAt, cansNow, cansProduced,
		s.runSeconds, s.stoppedSeconds, s.heldSeconds,
		s.buildBackSeconds, s.faultSeconds,
		s.stoppageCount, recipeID, s.id,
	)
	if err != nil {
		return fmt.Errorf("closeShift UPDATE: %w", err)
	}
	log.Printf("Shift closed: id=%d cans_produced=%d run=%ds stopped=%ds held=%ds",
		s.id, cansProduced, s.runSeconds, s.stoppedSeconds, s.heldSeconds)
	// Generate a shift report file.
	if m.reportsDir != "" {
		if err2 := m.generateShiftReport(s, endAt, cansNow, cansProduced); err2 != nil {
			log.Printf("generateShiftReport: %v", err2)
		}
	}
	m.shift = nil
	return nil
}

// generateShiftReport writes a formatted text report to reportsDir.
func (m *Monitor) generateShiftReport(s *currentShift, endAt time.Time, cansEnd, cansProduced int64) error {
	total := s.runSeconds + s.stoppedSeconds
	pct := func(sec int64) string {
		if total == 0 {
			return "0.0%"
		}
		return fmt.Sprintf("%.1f%%", float64(sec)/float64(total)*100)
	}
	hms := func(sec int64) string {
		if sec < 0 {
			sec = 0
		}
		h := sec / 3600
		m := (sec % 3600) / 60
		sec2 := sec % 60
		return fmt.Sprintf("%dh %02dm %02ds", h, m, sec2)
	}

	var buf bytes.Buffer
	line := func(format string, args ...interface{}) {
		fmt.Fprintf(&buf, format+"\n", args...)
	}

	line("========================================")
	line("FILLER 820 — SHIFT REPORT")
	line("========================================")
	line("Date:       %s", s.startedAt.Format("2006-01-02"))
	line("Shift:      %s (%s – %s)", s.shiftType,
		s.startedAt.Format("15:04"), endAt.Format("15:04"))
	line("Generated:  %s", endAt.In(m.loc).Format("2006-01-02 15:04:05 MST"))
	line("")
	line("PRODUCTION")
	line("  Cans at start:  %d", s.cansAtStart)
	line("  Cans at end:    %d", cansEnd)
	line("  Cans produced:  %d", cansProduced)
	line("")
	line("TIME DISTRIBUTION (of accounted time)")
	line("  Running:        %s  (%s)", hms(s.runSeconds), pct(s.runSeconds))
	line("  Stopped:        %s  (%s)", hms(s.stoppedSeconds), pct(s.stoppedSeconds))
	line("  Fault:          %s", hms(s.faultSeconds))
	line("  Held:           %s", hms(s.heldSeconds))
	line("  Build-back:     %s", hms(s.buildBackSeconds))
	line("  Stoppages:      %d events", s.stoppageCount)
	line("")
	line("TOP STOPPAGES BY DURATION")

	rows, err := m.db.Query(`
		SELECT stop_reason, COALESCE(fault_description,''), COALESCE(duration_seconds,0),
		       COALESCE(seq_fault_code,0), COALESCE(em_fault_code,0)
		FROM downtime_events
		WHERE shift_id = $1 AND ended_at IS NOT NULL
		ORDER BY duration_seconds DESC LIMIT 10`, s.id)
	if err == nil {
		defer rows.Close()
		i := 1
		for rows.Next() {
			var reason, desc string
			var dur, seqFault, emFault int64
			if rows.Scan(&reason, &desc, &dur, &seqFault, &emFault) != nil {
				continue
			}
			durStr := hms(dur)
			if desc != "" {
				line("  %2d. %-12s %s  — %s", i, reason, durStr, desc)
			} else if seqFault != 0 || emFault != 0 {
				code := seqFault
				if code == 0 {
					code = emFault
				}
				line("  %2d. %-12s %s  — fault code %d", i, reason, durStr, code)
			} else {
				line("  %2d. %-12s %s", i, reason, durStr)
			}
			i++
		}
		if i == 1 {
			line("  (no completed stoppage events recorded)")
		}
	}
	line("========================================")

	filename := fmt.Sprintf("%s_%s.txt", s.startedAt.Format("2006-01-02"), s.shiftType)
	fullPath := filepath.Join(m.reportsDir, filename)
	if err2 := os.WriteFile(fullPath, buf.Bytes(), 0644); err2 != nil {
		return fmt.Errorf("write report %s: %w", fullPath, err2)
	}
	log.Printf("Shift report written: %s", fullPath)
	return nil
}

// flushShift writes the current in-progress shift accumulators to the DB (without closing).
func (m *Monitor) flushShift(cansNow int64) error {
	if m.shift == nil {
		return nil
	}
	s := m.shift
	cansProduced := cansNow - s.cansAtStart
	if cansProduced < 0 {
		cansProduced = 0
	}
	var recipeID *int64
	if s.lastRecipeID > 0 {
		recipeID = &s.lastRecipeID
	}
	_, err := m.db.Exec(`
		UPDATE shift_summaries SET
			cans_end           = $1,
			cans_produced      = $2,
			running_seconds    = $3,
			stopped_seconds    = $4,
			held_seconds       = $5,
			build_back_seconds = $6,
			fault_seconds      = $7,
			stoppage_count     = $8,
			recipe_type_id     = $9
		WHERE id = $10`,
		cansNow, cansProduced,
		s.runSeconds, s.stoppedSeconds, s.heldSeconds,
		s.buildBackSeconds, s.faultSeconds,
		s.stoppageCount, recipeID, s.id,
	)
	return err
}

// ─── Downtime event management ────────────────────────────────────────────────

func (m *Monitor) openDowntimeEvent(snap *PlcSnapshot) error {
	if m.downtime != nil {
		return nil // already open
	}
	reason := stopReason(snap)
	desc := m.faultDesc(snap.SeqFaultCode, snap.EmFaultCode)
	if desc == "" {
		desc = reasonDefaultDesc(reason)
	}

	var shiftID *int64
	if m.shift != nil {
		id := m.shift.id
		shiftID = &id
		m.shift.stoppageCount++
	}

	var id int64
	err := m.db.QueryRow(`
		INSERT INTO downtime_events (shift_id, started_at, stop_reason, seq_fault_code, em_fault_code, fault_description)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		shiftID, snap.At, reason, snap.SeqFaultCode, snap.EmFaultCode, nullStr(desc),
	).Scan(&id)
	if err != nil {
		return fmt.Errorf("openDowntimeEvent: %w", err)
	}
	m.downtime = &openDowntime{id: id, startedAt: snap.At, reason: reason}
	log.Printf("Downtime started: id=%d reason=%s faultDesc=%q at %s", id, reason, desc, snap.At.Format(time.RFC3339))
	return nil
}

func nullStr(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

func (m *Monitor) closeDowntimeEvent(endAt time.Time) error {
	if m.downtime == nil {
		return nil
	}
	duration := int64(endAt.Sub(m.downtime.startedAt).Seconds())
	if duration < 0 {
		duration = 0
	}
	_, err := m.db.Exec(`
		UPDATE downtime_events SET ended_at=$1, duration_seconds=$2 WHERE id=$3`,
		endAt, duration, m.downtime.id,
	)
	if err != nil {
		return fmt.Errorf("closeDowntimeEvent: %w", err)
	}
	log.Printf("Downtime ended: id=%d reason=%s duration=%ds", m.downtime.id, m.downtime.reason, duration)
	m.downtime = nil
	return nil
}

// ─── Accumulation tick ────────────────────────────────────────────────────────

// tick is called every second. It holds the write lock throughout to serialise
// against the NATS handler and HTTP readers.
// staleSnapshotAfter is how old the latest NATS snapshot may be before tick
// stops accumulating shift time from it.
const staleSnapshotAfter = 30 * time.Second

func (m *Monitor) tick(now time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Convert to configured local timezone for all shift boundary calculations.
	localNow := now.In(m.loc)

	snap := m.latest
	if snap == nil {
		m.lastAt = localNow
		return
	}

	// On the very first tick with data, open the shift and initialise state.
	if m.firstTick {
		m.firstTick = false
		if err := m.openShift(localNow, snap.CanTotalCnt); err != nil {
			log.Printf("openShift: %v", err)
		}
		m.wasRunning = snap.SeqRun
		m.lastAt = localNow
		return
	}

	// Check if we have crossed into a new shift since the last tick.
	_, curShiftStart := shiftFor(localNow, m.dayHour, m.nightHour)
	if m.shift != nil && m.shift.startedAt != curShiftStart {
		boundary := shiftEnd(m.shift.startedAt, m.dayHour, m.nightHour)

		// Close any open downtime event at the boundary.
		if m.downtime != nil {
			if err := m.closeDowntimeEvent(boundary); err != nil {
				log.Printf("closeDowntimeEvent at boundary: %v", err)
			}
		}
		// Finalise the old shift.
		if err := m.closeShift(boundary, snap.CanTotalCnt); err != nil {
			log.Printf("closeShift: %v", err)
		}
		// Open the new shift.
		if err := m.openShift(localNow, snap.CanTotalCnt); err != nil {
			log.Printf("openShift new: %v", err)
		}
		m.wasRunning = snap.SeqRun
		m.lastAt = boundary
	}

	// If the publisher has stopped, the last snapshot no longer describes the
	// machine: do not count that time as running or stopped.
	if !snap.At.IsZero() && now.Sub(snap.At) > staleSnapshotAfter {
		m.lastAt = localNow
		return
	}

	// Accumulate time since last tick (capped at 10 s to handle pauses/gaps).
	delta := int64(localNow.Sub(m.lastAt).Seconds())
	if delta < 0 {
		delta = 0
	}
	if delta > 10 {
		delta = 10
	}
	m.lastAt = localNow

	if m.shift != nil {
		// Mutually exclusive state accounting — priority order matches plant reality:
		// fault/estop > held/holding > build-back (downstream full) > running > stopped
		switch {
		case snap.SeqFltGen || snap.SeqEStop:
			m.shift.faultSeconds += delta
		case snap.SeqHeld || snap.SeqHolding:
			m.shift.heldSeconds += delta
		case snap.BuildBackEn:
			m.shift.buildBackSeconds += delta
		case snap.SeqRun:
			m.shift.runSeconds += delta
		default:
			m.shift.stoppedSeconds += delta
		}
		if snap.RecipeTypeID > 0 {
			m.shift.lastRecipeID = snap.RecipeTypeID
		}
	}

	// Detect run→stop transition: open a downtime event.
	if m.wasRunning && !snap.SeqRun {
		if err := m.openDowntimeEvent(snap); err != nil {
			log.Printf("openDowntimeEvent: %v", err)
		}
	}
	// Detect stop→run transition: close the downtime event.
	if !m.wasRunning && snap.SeqRun {
		if err := m.closeDowntimeEvent(snap.At); err != nil {
			log.Printf("closeDowntimeEvent: %v", err)
		}
	}
	m.wasRunning = snap.SeqRun
}

// ─── Main loop ────────────────────────────────────────────────────────────────

func (m *Monitor) run(ctx context.Context, nc *natsgo.Conn) error {
	sub, err := nc.Subscribe(m.cfg.NatsTopic, func(msg *natsgo.Msg) {
		var envelope NATSMessage
		if err := json.Unmarshal(msg.Data, &envelope); err != nil {
			return
		}
		snap := decodeSnapshot(&envelope)
		m.mu.Lock()
		m.latest = snap
		m.mu.Unlock()
	})
	if err != nil {
		return fmt.Errorf("NATS subscribe %s: %w", m.cfg.NatsTopic, err)
	}
	defer sub.Unsubscribe()

	log.Printf("Subscribed to NATS topic %s", m.cfg.NatsTopic)

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	flushTicker := time.NewTicker(60 * time.Second)
	defer flushTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			// Final flush before exit.
			m.mu.RLock()
			var cans int64
			if m.latest != nil {
				cans = m.latest.CanTotalCnt
			}
			m.mu.RUnlock()
			_ = m.flushShift(cans)
			return nil

		case now := <-ticker.C:
			m.tick(now)

		case <-flushTicker.C:
			m.mu.RLock()
			var cans int64
			if m.latest != nil {
				cans = m.latest.CanTotalCnt
			}
			m.mu.RUnlock()
			if err := m.flushShift(cans); err != nil {
				log.Printf("flushShift: %v", err)
			}
		}
	}
}

// ─── HTTP handlers ────────────────────────────────────────────────────────────

func (m *Monitor) handleLive(w http.ResponseWriter, r *http.Request) {
	m.mu.RLock()
	snap := m.latest
	m.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	if snap == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte(`{"error":"no data received yet"}`))
		return
	}
	json.NewEncoder(w).Encode(snap)
}

func (m *Monitor) handleCurrentShift(w http.ResponseWriter, r *http.Request) {
	m.mu.RLock()
	s := m.shift
	m.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	if s == nil {
		w.Write([]byte(`{"error":"no active shift"}`))
		return
	}
	json.NewEncoder(w).Encode(s)
}

func (m *Monitor) handleCurrentDowntime(w http.ResponseWriter, r *http.Request) {
	m.mu.RLock()
	dt := m.downtime
	m.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	if dt == nil {
		w.Write([]byte(`{"active":false}`))
		return
	}
	json.NewEncoder(w).Encode(map[string]interface{}{
		"active":           true,
		"id":               dt.id,
		"started_at":       dt.startedAt,
		"duration_seconds": int64(time.Since(dt.startedAt).Seconds()),
		"reason":           dt.reason,
	})
}

func (m *Monitor) handleShifts(w http.ResponseWriter, r *http.Request) {
	rows, err := m.db.QueryContext(r.Context(), `
		SELECT id, shift_date, shift_type, started_at, ended_at,
		       cans_start, cans_end, cans_produced,
		       running_seconds, stopped_seconds, held_seconds,
		       build_back_seconds, fault_seconds, stoppage_count, recipe_type_id
		FROM shift_summaries
		ORDER BY started_at DESC LIMIT 20`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type Row struct {
		ID               int64      `json:"id"`
		ShiftDate        string     `json:"shift_date"`
		ShiftType        string     `json:"shift_type"`
		StartedAt        time.Time  `json:"started_at"`
		EndedAt          *time.Time `json:"ended_at"`
		CansStart        *int64     `json:"cans_start"`
		CansEnd          *int64     `json:"cans_end"`
		CansProduced     *int64     `json:"cans_produced"`
		RunSeconds       int64      `json:"running_seconds"`
		StoppedSeconds   int64      `json:"stopped_seconds"`
		HeldSeconds      int64      `json:"held_seconds"`
		BuildBackSeconds int64      `json:"build_back_seconds"`
		FaultSeconds     int64      `json:"fault_seconds"`
		StoppageCount    int64      `json:"stoppage_count"`
		RecipeTypeID     *int64     `json:"recipe_type_id"`
	}

	var result []Row
	for rows.Next() {
		var row Row
		var endedAt sql.NullTime
		var cansStart, cansEnd, cansProduced sql.NullInt64
		var recipeID sql.NullInt64
		if err := rows.Scan(
			&row.ID, &row.ShiftDate, &row.ShiftType, &row.StartedAt, &endedAt,
			&cansStart, &cansEnd, &cansProduced,
			&row.RunSeconds, &row.StoppedSeconds, &row.HeldSeconds,
			&row.BuildBackSeconds, &row.FaultSeconds, &row.StoppageCount, &recipeID,
		); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if endedAt.Valid {
			row.EndedAt = &endedAt.Time
		}
		if cansStart.Valid {
			row.CansStart = &cansStart.Int64
		}
		if cansEnd.Valid {
			row.CansEnd = &cansEnd.Int64
		}
		if cansProduced.Valid {
			row.CansProduced = &cansProduced.Int64
		}
		if recipeID.Valid {
			row.RecipeTypeID = &recipeID.Int64
		}
		result = append(result, row)
	}

	w.Header().Set("Content-Type", "application/json")
	if result == nil {
		result = []Row{}
	}
	json.NewEncoder(w).Encode(result)
}

func (m *Monitor) handleRecentDowntime(w http.ResponseWriter, r *http.Request) {
	rows, err := m.db.QueryContext(r.Context(), `
		SELECT id, shift_id, started_at, ended_at, duration_seconds,
		       stop_reason, seq_fault_code, em_fault_code, fault_description
		FROM downtime_events
		ORDER BY started_at DESC LIMIT 50`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type Row struct {
		ID               int64      `json:"id"`
		ShiftID          *int64     `json:"shift_id"`
		StartedAt        time.Time  `json:"started_at"`
		EndedAt          *time.Time `json:"ended_at"`
		DurationSeconds  *int64     `json:"duration_seconds"`
		StopReason       string     `json:"stop_reason"`
		SeqFaultCode     *int64     `json:"seq_fault_code"`
		EmFaultCode      *int64     `json:"em_fault_code"`
		FaultDescription *string    `json:"fault_description"`
	}

	var result []Row
	for rows.Next() {
		var row Row
		var shiftID sql.NullInt64
		var endedAt sql.NullTime
		var duration, seqFault, emFault sql.NullInt64
		var faultDesc sql.NullString
		if err := rows.Scan(
			&row.ID, &shiftID, &row.StartedAt, &endedAt,
			&duration, &row.StopReason, &seqFault, &emFault, &faultDesc,
		); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if shiftID.Valid {
			row.ShiftID = &shiftID.Int64
		}
		if endedAt.Valid {
			row.EndedAt = &endedAt.Time
		}
		if duration.Valid {
			row.DurationSeconds = &duration.Int64
		}
		if seqFault.Valid {
			row.SeqFaultCode = &seqFault.Int64
		}
		if emFault.Valid {
			row.EmFaultCode = &emFault.Int64
		}
		if faultDesc.Valid {
			row.FaultDescription = &faultDesc.String
		}
		result = append(result, row)
	}

	w.Header().Set("Content-Type", "application/json")
	if result == nil {
		result = []Row{}
	}
	json.NewEncoder(w).Encode(result)
}

// handleFaultCodes serves GET /api/filler820/fault-codes — returns the in-memory fault code map.
// POST /api/filler820/fault-codes with {"code":60,"description":"..."} to add/update a code
// (updates in-memory map only; edit fault_codes.csv to persist across restarts).
func (m *Monitor) handleFaultCodes(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		var req struct {
			Code        int64  `json:"code"`
			Description string `json:"description"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad request: "+err.Error(), http.StatusBadRequest)
			return
		}
		m.mu.Lock()
		m.faultCodes[req.Code] = req.Description
		m.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
		log.Printf("Fault code %d updated: %s", req.Code, req.Description)
		return
	}
	// GET — return all codes as [{code, description}]
	m.mu.RLock()
	codes := make(map[int64]string, len(m.faultCodes))
	for k, v := range m.faultCodes {
		codes[k] = v
	}
	m.mu.RUnlock()
	type Entry struct {
		Code        int64  `json:"code"`
		Description string `json:"description"`
	}
	var result []Entry
	for k, v := range codes {
		result = append(result, Entry{Code: k, Description: v})
	}
	if result == nil {
		result = []Entry{}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// handleReports serves GET /api/filler820/reports — returns a list of completed shifts
// with their summary data (last 30 shifts, newest first).
func (m *Monitor) handleReports(w http.ResponseWriter, r *http.Request) {
	rows, err := m.db.QueryContext(r.Context(), `
		SELECT id, shift_date, shift_type, started_at, ended_at,
		       COALESCE(cans_start,0), COALESCE(cans_end,0), COALESCE(cans_produced,0),
		       running_seconds, stopped_seconds, held_seconds,
		       build_back_seconds, fault_seconds, stoppage_count
		FROM shift_summaries
		WHERE ended_at IS NOT NULL
		ORDER BY started_at DESC LIMIT 30`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type Report struct {
		ID               int64     `json:"id"`
		ShiftDate        string    `json:"shift_date"`
		ShiftType        string    `json:"shift_type"`
		StartedAt        time.Time `json:"started_at"`
		EndedAt          time.Time `json:"ended_at"`
		CansStart        int64     `json:"cans_start"`
		CansEnd          int64     `json:"cans_end"`
		CansProduced     int64     `json:"cans_produced"`
		RunSeconds       int64     `json:"running_seconds"`
		StoppedSeconds   int64     `json:"stopped_seconds"`
		HeldSeconds      int64     `json:"held_seconds"`
		BuildBackSeconds int64     `json:"build_back_seconds"`
		FaultSeconds     int64     `json:"fault_seconds"`
		StoppageCount    int64     `json:"stoppage_count"`
		RunPct           float64   `json:"run_pct"`
		StopPct          float64   `json:"stop_pct"`
	}

	var result []Report
	for rows.Next() {
		var rep Report
		if err := rows.Scan(
			&rep.ID, &rep.ShiftDate, &rep.ShiftType, &rep.StartedAt, &rep.EndedAt,
			&rep.CansStart, &rep.CansEnd, &rep.CansProduced,
			&rep.RunSeconds, &rep.StoppedSeconds, &rep.HeldSeconds,
			&rep.BuildBackSeconds, &rep.FaultSeconds, &rep.StoppageCount,
		); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		total := rep.RunSeconds + rep.StoppedSeconds
		if total > 0 {
			rep.RunPct = float64(rep.RunSeconds) / float64(total) * 100
			rep.StopPct = float64(rep.StoppedSeconds) / float64(total) * 100
		}
		result = append(result, rep)
	}
	if result == nil {
		result = []Report{}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// ─── Main ─────────────────────────────────────────────────────────────────────

func main() {
	cfgFile := flag.String("config", "config/config.json", "Path to config JSON")
	flag.Parse()

	cfg, err := loadConfig(*cfgFile)
	if err != nil {
		log.Fatalf("Load config %s: %v", *cfgFile, err)
	}

	if cfg.Timezone == "" {
		cfg.Timezone = "Africa/Johannesburg"
	}
	loc, err := time.LoadLocation(cfg.Timezone)
	if err != nil {
		log.Fatalf("Invalid timezone %q: %v", cfg.Timezone, err)
	}

	log.Printf("Filler820 Monitor starting")
	log.Printf("NATS    : %s  topic: %s", cfg.NatsURL, cfg.NatsTopic)
	log.Printf("Postgres: %s", maskDSN(cfg.PostgresDSN))
	log.Printf("API     : %s", cfg.APIPort)
	log.Printf("Shifts  : day=%s  night=%s  timezone=%s", cfg.DayShiftStart, cfg.NightShiftStart, cfg.Timezone)

	// PostgreSQL
	db, err := sql.Open("postgres", cfg.PostgresDSN)
	if err != nil {
		log.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatalf("db.Ping: %v", err)
	}
	if err := initDB(db); err != nil {
		log.Fatalf("initDB: %v", err)
	}
	if err := closeOrphanedDowntimeEvents(db); err != nil {
		log.Printf("Warning: orphan cleanup: %v", err)
	}
	log.Printf("PostgreSQL connected and schema ready")

	// NATS
	nc, err := natsgo.Connect(cfg.NatsURL,
		natsgo.RetryOnFailedConnect(true),
		natsgo.MaxReconnects(-1),
		natsgo.ReconnectWait(5*time.Second),
		natsgo.DisconnectErrHandler(func(c *natsgo.Conn, err error) {
			log.Printf("NATS disconnected: %v", err)
		}),
		natsgo.ReconnectHandler(func(c *natsgo.Conn) {
			log.Printf("NATS reconnected to %s", c.ConnectedUrl())
		}),
	)
	if err != nil {
		log.Fatalf("NATS connect: %v", err)
	}
	defer nc.Close()
	log.Printf("NATS connected to %s", nc.ConnectedUrl())

	// Resolve paths relative to the exe directory (works both locally and as a service)
	exeDir, _ := filepath.Abs(filepath.Dir(os.Args[0]))

	// Load fault code descriptions (optional — file may not exist yet)
	faultCodesPath := filepath.Join(exeDir, "config", "fault_codes.csv")
	faultCodes := loadFaultCodes(faultCodesPath)
	log.Printf("Fault codes loaded: %d entries from %s", len(faultCodes), faultCodesPath)

	if err := backfillFaultDescriptions(db, faultCodes); err != nil {
		log.Printf("Warning: description backfill: %v", err)
	}

	// Ensure reports directory exists
	reportsDir := filepath.Join(exeDir, "reports")
	if err := os.MkdirAll(reportsDir, 0755); err != nil {
		log.Printf("Warning: could not create reports dir %s: %v", reportsDir, err)
		reportsDir = "" // disable report generation rather than crash
	}

	monitor := newMonitor(cfg, db, loc, faultCodes, reportsDir)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// HTTP server
	mux := http.NewServeMux()
	mux.HandleFunc("/api/filler820/live", monitor.handleLive)
	mux.HandleFunc("/api/filler820/shifts", monitor.handleShifts)
	mux.HandleFunc("/api/filler820/shifts/current", monitor.handleCurrentShift)
	mux.HandleFunc("/api/filler820/downtime/current", monitor.handleCurrentDowntime)
	mux.HandleFunc("/api/filler820/downtime/recent", monitor.handleRecentDowntime)
	mux.HandleFunc("/api/filler820/fault-codes", monitor.handleFaultCodes)
	mux.HandleFunc("/api/filler820/reports", monitor.handleReports)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})
	// Serve static dashboard files from web/ directory (relative to exe location)
	webDir := filepath.Join(exeDir, "web")
	log.Printf("Serving static files from: %s", webDir)
	mux.Handle("/", http.FileServer(http.Dir(webDir)))
	srv := &http.Server{Addr: cfg.APIPort, Handler: mux}
	go func() {
		log.Printf("HTTP API listening on %s", cfg.APIPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("HTTP server: %v", err)
		}
	}()

	// Graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := monitor.run(ctx, nc); err != nil {
			log.Printf("monitor.run: %v", err)
		}
	}()

	<-sigCh
	log.Printf("Shutdown signal received — flushing and exiting")
	cancel()
	srv.Shutdown(context.Background())
}

var rePwd = regexp.MustCompile(`password=\S+`)

func maskDSN(dsn string) string {
	return rePwd.ReplaceAllString(dsn, "password=***")
}
