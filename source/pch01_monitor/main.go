package main

import (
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
	NatsURL         string   `json:"nats_url"`
	NatsTopic       string   `json:"nats_topic"`
	PostgresDSN     string   `json:"postgres_dsn"`
	APIPort         string   `json:"api_port"`
	DayShiftStart   string   `json:"day_shift_start"`   // e.g. "07:00"
	NightShiftStart string   `json:"night_shift_start"` // e.g. "19:00"
	Timezone        string   `json:"timezone"`          // IANA name e.g. "Africa/Johannesburg"
	Machines        []string `json:"machines"`          // e.g. ["VP1","VP2"]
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
	if len(cfg.Machines) == 0 {
		cfg.Machines = []string{"VP1", "VP2"}
	}
	return &cfg, nil
}

func parseHour(s string) int {
	parts := strings.SplitN(s, ":", 2)
	h, _ := strconv.Atoi(parts[0])
	return h
}

// ─── NATS / PLC data ──────────────────────────────────────────────────────────

// The PCH01 payload (from the Python plc_nats_service) uses a FLAT tags map:
//
//	{ "plc": "PCH01", "tags": { "VP1_Running": false, "Shift_Day": 2, ... }, "timestamp": "..." }
//
// Unlike the filler820 publisher there are no per-tag quality wrappers — values are raw.
type NATSMessage struct {
	PLC       string                 `json:"plc"`
	Machine   string                 `json:"machine"`
	Timestamp time.Time              `json:"timestamp"`
	Tags      map[string]interface{} `json:"tags"`
}

// machineSnapshot holds the decoded live state for one machine (VP1 or VP2).
type machineSnapshot struct {
	Running   bool  `json:"running"`
	Stopped   bool  `json:"stopped"`
	Pouches   int64 `json:"pouches"`    // current-shift pouch count from array[Shift_Day]
	RuntimeS  int64 `json:"runtime_s"`  // current-shift runtime seconds (PLC array/timer, ms→s)
	DowntimeS int64 `json:"downtime_s"` // current-shift stopped seconds (PLC array/timer, ms→s)
}

// snapshot is the full decoded state of one plc.PCH01 message.
type snapshot struct {
	At       time.Time                  `json:"at"`
	ShiftDay int                        `json:"shift_day"`
	DayShift bool                       `json:"day_shift"` // Morning_Shift_Flag
	Machines map[string]machineSnapshot `json:"machines"`
}

func getBool(tags map[string]interface{}, key string) bool {
	v, ok := tags[key]
	if !ok {
		return false
	}
	if wrapped, ok := v.(map[string]interface{}); ok {
		v = wrapped["value"]
	}
	switch t := v.(type) {
	case bool:
		return t
	case float64:
		return t != 0
	case string:
		s := strings.ToLower(strings.TrimSpace(t))
		return s == "1" || s == "true" || s == "on"
	}
	return false
}

func getInt(tags map[string]interface{}, key string) int64 {
	v, ok := tags[key]
	if !ok {
		return 0
	}
	if wrapped, ok := v.(map[string]interface{}); ok {
		v = wrapped["value"]
	}
	switch t := v.(type) {
	case float64:
		return int64(t)
	case int64:
		return t
	case int:
		return int64(t)
	case string:
		n, _ := strconv.ParseInt(strings.TrimSpace(t), 10, 64)
		return n
	}
	return 0
}

// arrayTag builds the indexed tag name used by the PCH01 PLC, e.g. "VP1_DS_Pouches[3]".
func arrayTag(base string, index int) string {
	return fmt.Sprintf("%s[%d]", base, index)
}

// decodeSnapshot converts one raw plc.PCH01 message into a typed snapshot.
//
// Legacy indexing scheme (from production_monitor/main.go) — preserved exactly:
//   - currentIndex = Shift_Day tag value
//   - VP1 runtime/downtime: arrays  VP1_DS_Running_Time[i], VP1_DS_Stopped_Time[i] (ms→s)
//   - VP2 runtime/downtime: TIMERS  VP2_DS_Running_Timer.ACC, VP2_DS_Stopped_Timer.ACC (ms→s)
//   - pouches both machines: arrays VPx_DS_Total_Pouch_Count[i] / VPx_NS_...
//   - DS vs NS prefix chosen by Morning_Shift_Flag (true = day shift)
func decodeSnapshot(msg *NATSMessage, machines []string) *snapshot {
	t := msg.Tags
	shiftDay := int(getInt(t, "Shift_Day"))
	_, hasShiftFlag := t["Morning_Shift_Flag"]
	dayShiftValue := false
	if hasShiftFlag {
		dayShiftValue = getBool(t, "Morning_Shift_Flag")
	} else {
		dayShiftValue = msg.Timestamp.Hour() >= 7 && msg.Timestamp.Hour() < 19
	}

	var prefix string
	if dayShiftValue {
		prefix = "DS"
	} else {
		prefix = "NS"
	}

	out := &snapshot{
		At:       msg.Timestamp,
		ShiftDay: shiftDay,
		DayShift: dayShiftValue,
		Machines: make(map[string]machineSnapshot, len(machines)),
	}

	for _, m := range machines {
		ms := machineSnapshot{
			Running: getBool(t, m+"_Running"),
			Stopped: getBool(t, m+"_Stopped"),
			Pouches: getInt(t, m+"_Production_Count"),
		}
		if ms.Pouches == 0 {
			ms.Pouches = getInt(t, arrayTag(m+"_"+prefix+"_Total_Pouch_Count", shiftDay))
		}
		ms.RuntimeS = getInt(t, m+"_"+prefix+"_Running_Timer") / 1000
		ms.DowntimeS = getInt(t, m+"_"+prefix+"_Stopped_Timer") / 1000
		if ms.RuntimeS == 0 {
			ms.RuntimeS = getInt(t, m+"_"+prefix+"_Running_Timer.ACC") / 1000
		}
		if ms.DowntimeS == 0 {
			ms.DowntimeS = getInt(t, m+"_"+prefix+"_Stopped_Timer.ACC") / 1000
		}
		if m == "VP1" && ms.RuntimeS == 0 {
			ms.RuntimeS = getInt(t, arrayTag(m+"_"+prefix+"_Running_Time", shiftDay)) / 1000
			ms.DowntimeS = getInt(t, arrayTag(m+"_"+prefix+"_Stopped_Time", shiftDay)) / 1000
		}
		out.Machines[m] = ms
	}
	return out
}

// statusText derives a human status from the live booleans.
func statusText(running, stopped bool) string {
	switch {
	case running && !stopped:
		return "Running"
	case stopped && !running:
		return "Stopped"
	case running && stopped:
		return "Error"
	default:
		return "Unknown"
	}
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
	yest := t.AddDate(0, 0, -1)
	y2, m2, d2 := yest.Date()
	return ShiftNight, time.Date(y2, m2, d2, nightHour, 0, 0, 0, loc)
}

func shiftEnd(startAt time.Time, dayHour, nightHour int) time.Time {
	loc := startAt.Location()
	y, m, d := startAt.Date()
	h := startAt.Hour()
	if h == dayHour {
		return time.Date(y, m, d, nightHour, 0, 0, 0, loc)
	}
	return time.Date(y, m, d+1, dayHour, 0, 0, 0, loc)
}

// ─── Monitor state ────────────────────────────────────────────────────────────

// machineShift tracks one machine's live accumulated state for the open shift.
type machineShift struct {
	shiftID        int64
	pouchesAtStart int64
	runSeconds     int64
	stoppedSeconds int64
	stoppageCount  int64
	wasRunning     bool
}

type openDowntime struct {
	id        int64
	machine   string
	startedAt time.Time
}

type Monitor struct {
	cfg       *Config
	db        *sql.DB
	dayHour   int
	nightHour int
	loc       *time.Location

	mu           sync.RWMutex
	latest       *snapshot
	lastAt       time.Time
	firstTick    bool
	lastShiftDay int

	// Per-machine live shift state, keyed by machine name.
	shifts map[string]*machineShift
	// Per-machine open downtime (nil when that machine is running).
	downtimes map[string]*openDowntime
	// Current shift identity (shared across machines — same wall-clock shift).
	shiftType  ShiftType
	shiftStart time.Time
	shiftOpen  bool
}

func newMonitor(cfg *Config, db *sql.DB, loc *time.Location) *Monitor {
	return &Monitor{
		cfg:          cfg,
		db:           db,
		dayHour:      parseHour(cfg.DayShiftStart),
		nightHour:    parseHour(cfg.NightShiftStart),
		loc:          loc,
		firstTick:    true,
		lastShiftDay: -1,
		shifts:       make(map[string]*machineShift),
		downtimes:    make(map[string]*openDowntime),
	}
}

// ─── Database schema ──────────────────────────────────────────────────────────

func initDB(db *sql.DB) error {
	_, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS shift_summaries (
		id               SERIAL PRIMARY KEY,
		shift_date       DATE        NOT NULL,
		shift_type       VARCHAR(5)  NOT NULL,
		machine          VARCHAR(10) NOT NULL,
		started_at       TIMESTAMPTZ NOT NULL,
		ended_at         TIMESTAMPTZ,
		pouches_start    BIGINT,
		pouches_end      BIGINT,
		pouches_produced BIGINT,
		running_seconds  INT NOT NULL DEFAULT 0,
		stopped_seconds  INT NOT NULL DEFAULT 0,
		stoppage_count   INT NOT NULL DEFAULT 0,
		efficiency_pct   NUMERIC(5,1),
		created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		UNIQUE(shift_date, shift_type, machine)
	);

	CREATE TABLE IF NOT EXISTS downtime_events (
		id               SERIAL PRIMARY KEY,
		shift_id         INT REFERENCES shift_summaries(id),
		machine          VARCHAR(10) NOT NULL,
		started_at       TIMESTAMPTZ NOT NULL,
		ended_at         TIMESTAMPTZ,
		duration_seconds INT,
		created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);
	`)
	if err != nil {
		return err
	}

	_, err = db.Exec(`
		ALTER TABLE shift_summaries
			ADD COLUMN IF NOT EXISTS pouches_start BIGINT,
			ADD COLUMN IF NOT EXISTS pouches_end BIGINT,
			ADD COLUMN IF NOT EXISTS pouches_produced BIGINT,
			ADD COLUMN IF NOT EXISTS stoppage_count INT NOT NULL DEFAULT 0;
		ALTER TABLE downtime_events
			ADD COLUMN IF NOT EXISTS shift_id INT,
			ADD COLUMN IF NOT EXISTS ended_at TIMESTAMPTZ,
			ADD COLUMN IF NOT EXISTS reason VARCHAR(255);
	`)
	return err
}

// closeOrphanedDowntimeEvents closes downtime_events left open by a previous run.
func closeOrphanedDowntimeEvents(db *sql.DB) error {
	res, err := db.Exec(`
		UPDATE downtime_events
		SET ended_at = created_at, duration_seconds = 0
		WHERE ended_at IS NULL`)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n > 0 {
		log.Printf("Startup cleanup: closed %d orphaned open downtime event(s)", n)
	}
	return nil
}

// ─── Shift open/close ─────────────────────────────────────────────────────────

// openShift opens (or resumes) the shift row for every machine. Idempotent.
func (m *Monitor) openShift(now time.Time, snap *snapshot) error {
	shiftType, startAt := shiftFor(now, m.dayHour, m.nightHour)
	shiftDate := startAt.Format("2006-01-02")
	m.shiftType = shiftType
	m.shiftStart = startAt

	for _, name := range m.cfg.Machines {
		pouchesNow := snap.Machines[name].Pouches
		_, err := m.db.Exec(`
			INSERT INTO shift_summaries (shift_date, shift_type, machine, started_at, pouches_start)
			VALUES ($1,$2,$3,$4,$5)
			ON CONFLICT (shift_date, shift_type, machine) DO NOTHING`,
			shiftDate, string(shiftType), name, startAt, pouchesNow)
		if err != nil {
			return fmt.Errorf("openShift %s INSERT: %w", name, err)
		}

		ms := &machineShift{}
		err = m.db.QueryRow(`
			SELECT id, COALESCE(pouches_start,0), running_seconds, stopped_seconds, stoppage_count
			FROM shift_summaries
			WHERE shift_date=$1 AND shift_type=$2 AND machine=$3`,
			shiftDate, string(shiftType), name,
		).Scan(&ms.shiftID, &ms.pouchesAtStart, &ms.runSeconds, &ms.stoppedSeconds, &ms.stoppageCount)
		if err != nil {
			return fmt.Errorf("openShift %s SELECT: %w", name, err)
		}
		m.shifts[name] = ms
		log.Printf("Shift opened: %s %s %s id=%d pouchesAtStart=%d", shiftDate, shiftType, name, ms.shiftID, ms.pouchesAtStart)
	}
	m.shiftOpen = true
	return nil
}

// closeShift finalises all machine rows for the open shift and writes the daily report.
func (m *Monitor) closeShift(endAt time.Time, snap *snapshot) error {
	if !m.shiftOpen {
		return nil
	}
	for _, name := range m.cfg.Machines {
		ms := m.shifts[name]
		if ms == nil {
			continue
		}
		pouchesEnd := snap.Machines[name].Pouches
		produced := pouchesEnd - ms.pouchesAtStart
		if produced < 0 {
			produced = 0
		}
		total := ms.runSeconds + ms.stoppedSeconds
		var eff float64
		if total > 0 {
			eff = float64(ms.runSeconds) / float64(total) * 100
		}
		_, err := m.db.Exec(`
			UPDATE shift_summaries
			SET ended_at=$1, pouches_end=$2, pouches_produced=$3,
			    running_seconds=$4, stopped_seconds=$5, stoppage_count=$6, efficiency_pct=$7
			WHERE id=$8`,
			endAt, pouchesEnd, produced, ms.runSeconds, ms.stoppedSeconds, ms.stoppageCount, eff, ms.shiftID)
		if err != nil {
			log.Printf("closeShift %s: %v", name, err)
		}
		log.Printf("Shift closed: %s %s pouches=%d run=%ds stop=%ds eff=%.1f%%",
			name, m.shiftType, produced, ms.runSeconds, ms.stoppedSeconds, eff)
	}
	m.shiftOpen = false
	m.shifts = make(map[string]*machineShift)
	return nil
}

// flushShift persists the in-memory accumulators to the open shift rows (periodic safety).
func (m *Monitor) flushShift(snap *snapshot) {
	if !m.shiftOpen {
		return
	}
	for _, name := range m.cfg.Machines {
		ms := m.shifts[name]
		if ms == nil {
			continue
		}
		pouchesEnd := snap.Machines[name].Pouches
		produced := pouchesEnd - ms.pouchesAtStart
		if produced < 0 {
			produced = 0
		}
		total := ms.runSeconds + ms.stoppedSeconds
		var eff float64
		if total > 0 {
			eff = float64(ms.runSeconds) / float64(total) * 100
		}
		_, err := m.db.Exec(`
			UPDATE shift_summaries
			SET pouches_end=$1, pouches_produced=$2, running_seconds=$3,
			    stopped_seconds=$4, stoppage_count=$5, efficiency_pct=$6
			WHERE id=$7`,
			pouchesEnd, produced, ms.runSeconds, ms.stoppedSeconds, ms.stoppageCount, eff, ms.shiftID)
		if err != nil {
			log.Printf("flushShift %s: %v", name, err)
		}
	}
}

// ─── Downtime events ──────────────────────────────────────────────────────────

func (m *Monitor) openDowntimeEvent(name string, now time.Time) {
	if m.downtimes[name] != nil {
		return // already open
	}
	ms := m.shifts[name]
	if ms == nil {
		return
	}
	var id int64
	err := m.db.QueryRow(`
		INSERT INTO downtime_events (shift_id, machine, started_at)
		VALUES ($1,$2,$3) RETURNING id`,
		ms.shiftID, name, now).Scan(&id)
	if err != nil {
		log.Printf("openDowntimeEvent %s: %v", name, err)
		return
	}
	m.downtimes[name] = &openDowntime{id: id, machine: name, startedAt: now}
	ms.stoppageCount++
	log.Printf("Downtime started: %s id=%d", name, id)
}

func (m *Monitor) closeDowntimeEvent(name string, now time.Time) {
	od := m.downtimes[name]
	if od == nil {
		return
	}
	dur := int64(now.Sub(od.startedAt).Seconds())
	if dur < 0 {
		dur = 0
	}
	_, err := m.db.Exec(`
		UPDATE downtime_events SET ended_at=$1, duration_seconds=$2 WHERE id=$3`,
		now, dur, od.id)
	if err != nil {
		log.Printf("closeDowntimeEvent %s: %v", name, err)
	}
	log.Printf("Downtime ended: %s id=%d duration=%ds", name, od.id, dur)
	delete(m.downtimes, name)
}

// ─── Accumulation tick ────────────────────────────────────────────────────────

func (m *Monitor) tick(now time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()

	snap := m.latest
	if snap == nil {
		return
	}

	// First tick with data: open the shift and seed state.
	if m.firstTick {
		m.firstTick = false
		if err := m.openShift(now, snap); err != nil {
			log.Printf("openShift: %v", err)
			return
		}
		for _, name := range m.cfg.Machines {
			m.shifts[name].wasRunning = snap.Machines[name].Running
		}
		m.lastAt = now
		m.lastShiftDay = snap.ShiftDay
		return
	}

	// Detect a shift boundary (wall-clock) crossed since the last tick.
	if m.shiftOpen {
		_, curStart := shiftFor(now, m.dayHour, m.nightHour)
		if !curStart.Equal(m.shiftStart) {
			boundary := shiftEnd(m.shiftStart, m.dayHour, m.nightHour)
			m.closeDowntimeEventsLocked(boundary)
			if err := m.closeShift(boundary, snap); err != nil {
				log.Printf("closeShift: %v", err)
			}
			if err := m.openShift(now, snap); err != nil {
				log.Printf("openShift: %v", err)
				return
			}
			for _, name := range m.cfg.Machines {
				m.shifts[name].wasRunning = snap.Machines[name].Running
			}
			m.lastAt = now
			return
		}
	}

	// Accumulate elapsed time since last tick (capped to handle gaps/pauses).
	elapsed := now.Sub(m.lastAt)
	if elapsed < 0 {
		elapsed = 0
	}
	if elapsed > 10*time.Second {
		elapsed = 10 * time.Second
	}
	m.lastAt = now
	secs := int64(elapsed.Seconds())

	for _, name := range m.cfg.Machines {
		ms := m.shifts[name]
		if ms == nil {
			continue
		}
		cur := snap.Machines[name]
		if cur.Running && !cur.Stopped {
			ms.runSeconds += secs
		} else if cur.Stopped && !cur.Running {
			ms.stoppedSeconds += secs
		}
		// Downtime transitions on the running edge.
		if ms.wasRunning && !cur.Running {
			m.openDowntimeEvent(name, now)
		} else if !ms.wasRunning && cur.Running {
			m.closeDowntimeEvent(name, now)
		}
		ms.wasRunning = cur.Running
	}
}

// closeDowntimeEventsLocked closes all open downtimes at a boundary (caller holds lock).
func (m *Monitor) closeDowntimeEventsLocked(endAt time.Time) {
	for name := range m.downtimes {
		m.closeDowntimeEvent(name, endAt)
	}
}

// ─── Run loop ─────────────────────────────────────────────────────────────────

func (m *Monitor) run(ctx context.Context, nc *natsgo.Conn) error {
	sub, err := nc.Subscribe(m.cfg.NatsTopic, func(msg *natsgo.Msg) {
		var nm NATSMessage
		if err := json.Unmarshal(msg.Data, &nm); err != nil {
			return
		}
		machines := m.cfg.Machines
		if nm.Machine != "" {
			machineID := strings.ToUpper(nm.Machine)
			machines = []string{machineID}
			nm.Machine = machineID
		}
		snap := decodeSnapshot(&nm, machines)
		if snap.At.IsZero() {
			snap.At = time.Now()
		}
		m.mu.Lock()
		if nm.Machine == "" || m.latest == nil {
			m.latest = snap
		} else {
			if m.latest.Machines == nil {
				m.latest.Machines = make(map[string]machineSnapshot, len(m.cfg.Machines))
			}
			m.latest.At = snap.At
			m.latest.ShiftDay = snap.ShiftDay
			m.latest.DayShift = snap.DayShift
			for machine, state := range snap.Machines {
				m.latest.Machines[machine] = state
			}
		}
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
			return nil
		case now := <-ticker.C:
			m.tick(now)
		case <-flushTicker.C:
			m.mu.RLock()
			snap := m.latest
			m.mu.RUnlock()
			if snap != nil {
				m.mu.Lock()
				m.flushShift(snap)
				m.mu.Unlock()
			}
		}
	}
}

// ─── HTTP handlers ────────────────────────────────────────────────────────────

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(v)
}

// handleLive serves /api/pch01/live — the latest decoded state for all machines.
func (m *Monitor) handleLive(w http.ResponseWriter, r *http.Request) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.latest == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		writeJSON(w, map[string]string{"error": "no data yet"})
		return
	}
	// Enrich each machine with derived status text.
	type liveMachine struct {
		machineSnapshot
		Status string `json:"status"`
	}
	out := struct {
		At       time.Time              `json:"at"`
		ShiftDay int                    `json:"shift_day"`
		DayShift bool                   `json:"day_shift"`
		Machines map[string]liveMachine `json:"machines"`
	}{
		At:       m.latest.At,
		ShiftDay: m.latest.ShiftDay,
		DayShift: m.latest.DayShift,
		Machines: make(map[string]liveMachine, len(m.latest.Machines)),
	}
	for name, ms := range m.latest.Machines {
		out.Machines[name] = liveMachine{ms, statusText(ms.Running, ms.Stopped)}
	}
	writeJSON(w, out)
}

// handleCurrentShift serves /api/pch01/shifts/current — live accumulated shift metrics.
func (m *Monitor) handleCurrentShift(w http.ResponseWriter, r *http.Request) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if !m.shiftOpen {
		w.WriteHeader(http.StatusServiceUnavailable)
		writeJSON(w, map[string]string{"error": "no shift open yet"})
		return
	}
	type shiftView struct {
		Machine         string    `json:"machine"`
		ShiftType       string    `json:"shift_type"`
		StartedAt       time.Time `json:"started_at"`
		PouchesProduced int64     `json:"pouches_produced"`
		RunningSeconds  int64     `json:"running_seconds"`
		StoppedSeconds  int64     `json:"stopped_seconds"`
		StoppageCount   int64     `json:"stoppage_count"`
		EfficiencyPct   float64   `json:"efficiency_pct"`
	}
	views := []shiftView{}
	for _, name := range m.cfg.Machines {
		ms := m.shifts[name]
		if ms == nil {
			continue
		}
		var produced int64
		if m.latest != nil {
			produced = m.latest.Machines[name].Pouches - ms.pouchesAtStart
			if produced < 0 {
				produced = 0
			}
		}
		total := ms.runSeconds + ms.stoppedSeconds
		var eff float64
		if total > 0 {
			eff = float64(ms.runSeconds) / float64(total) * 100
		}
		views = append(views, shiftView{
			Machine: name, ShiftType: string(m.shiftType), StartedAt: m.shiftStart,
			PouchesProduced: produced, RunningSeconds: ms.runSeconds,
			StoppedSeconds: ms.stoppedSeconds, StoppageCount: ms.stoppageCount,
			EfficiencyPct: eff,
		})
	}
	writeJSON(w, map[string]interface{}{"shift_type": m.shiftType, "started_at": m.shiftStart, "machines": views})
}

// handleShifts serves /api/pch01/shifts — recent completed shift summaries.
func (m *Monitor) handleShifts(w http.ResponseWriter, r *http.Request) {
	rows, err := m.db.Query(`
		SELECT shift_date, shift_type, machine, started_at, ended_at,
		       COALESCE(pouches_produced,0), running_seconds, stopped_seconds,
		       stoppage_count, COALESCE(efficiency_pct,0)
		FROM shift_summaries
		ORDER BY shift_date DESC, shift_type DESC, machine
		LIMIT 60`)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()
	list := []map[string]interface{}{}
	for rows.Next() {
		var d, st, mach string
		var started time.Time
		var ended *time.Time
		var produced, run, stop, stops int64
		var eff float64
		if err := rows.Scan(&d, &st, &mach, &started, &ended, &produced, &run, &stop, &stops, &eff); err != nil {
			continue
		}
		list = append(list, map[string]interface{}{
			"shift_date": d, "shift_type": st, "machine": mach,
			"started_at": started, "ended_at": ended,
			"pouches_produced": produced, "running_seconds": run,
			"stopped_seconds": stop, "stoppage_count": stops, "efficiency_pct": eff,
		})
	}
	writeJSON(w, map[string]interface{}{"shifts": list})
}

// handleRecentDowntime serves /api/pch01/downtime/recent — last N downtime events.
func (m *Monitor) handleRecentDowntime(w http.ResponseWriter, r *http.Request) {
	rows, err := m.db.Query(`
		SELECT id, machine, started_at, ended_at, COALESCE(duration_seconds,0)
		FROM downtime_events
		ORDER BY started_at DESC
		LIMIT 50`)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()
	list := []map[string]interface{}{}
	for rows.Next() {
		var id int64
		var mach string
		var started time.Time
		var ended *time.Time
		var dur int64
		if err := rows.Scan(&id, &mach, &started, &ended, &dur); err != nil {
			continue
		}
		list = append(list, map[string]interface{}{
			"id": id, "machine": mach, "started_at": started,
			"ended_at": ended, "duration_seconds": dur,
		})
	}
	writeJSON(w, map[string]interface{}{"events": list})
}

// ─── main ─────────────────────────────────────────────────────────────────────

func main() {
	configPath := flag.String("config", "config/config.json", "Path to config.json")
	flag.Parse()

	exe, err := os.Executable()
	if err == nil {
		if !filepath.IsAbs(*configPath) {
			*configPath = filepath.Join(filepath.Dir(exe), *configPath)
		}
	}

	cfg, err := loadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	log.Printf("PCH01 Monitor starting")
	log.Printf("NATS    : %s  topic: %s", cfg.NatsURL, cfg.NatsTopic)
	log.Printf("Postgres: %s", cfg.PostgresDSN)
	log.Printf("API     : %s", cfg.APIPort)
	log.Printf("Shifts  : day=%s night=%s tz=%s machines=%v", cfg.DayShiftStart, cfg.NightShiftStart, cfg.Timezone, cfg.Machines)

	loc, err := time.LoadLocation(cfg.Timezone)
	if err != nil {
		log.Fatalf("Bad timezone %s: %v", cfg.Timezone, err)
	}

	db, err := sql.Open("postgres", cfg.PostgresDSN)
	if err != nil {
		log.Fatalf("Postgres open: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatalf("Postgres ping: %v", err)
	}
	if err := initDB(db); err != nil {
		log.Fatalf("Postgres schema: %v", err)
	}
	if err := closeOrphanedDowntimeEvents(db); err != nil {
		log.Printf("Warning: orphan cleanup: %v", err)
	}
	log.Printf("PostgreSQL connected and schema ready")

	nc, err := natsgo.Connect(cfg.NatsURL)
	if err != nil {
		log.Fatalf("NATS connect: %v", err)
	}
	defer nc.Close()
	log.Printf("NATS connected to %s", cfg.NatsURL)

	monitor := newMonitor(cfg, db, loc)

	// HTTP API
	mux := http.NewServeMux()
	mux.HandleFunc("/api/pch01/live", monitor.handleLive)
	mux.HandleFunc("/api/pch01/shifts", monitor.handleShifts)
	mux.HandleFunc("/api/pch01/shifts/current", monitor.handleCurrentShift)
	mux.HandleFunc("/api/pch01/downtime/recent", monitor.handleRecentDowntime)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]string{"status": "ok"})
	})

	srv := &http.Server{Addr: cfg.APIPort, Handler: mux}
	go func() {
		log.Printf("HTTP API listening on %s", cfg.APIPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server: %v", err)
		}
	}()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sig
		log.Printf("Shutting down...")
		cancel()
		srv.Shutdown(context.Background())
	}()

	if err := monitor.run(ctx, nc); err != nil {
		log.Fatalf("Monitor run: %v", err)
	}
}
