package services

import (
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"dashboard/config"
	"dashboard/models"

	"github.com/nats-io/nats.go"
	_ "modernc.org/sqlite"
)

var hmpsLocalTimezone = time.FixedZone("GMT+2", 2*60*60)

const hmpsShiftStatePath = "./hmps_shift_state.json"
const hmpsReportsDBPath = "./hmps_reports.db"
const hmpsMaxAccumulatorGap = 10 * time.Second

// HMPSShiftReport is the response model for the daily reports endpoint.
type HMPSShiftReport struct {
	Date            string           `json:"date"`
	ShiftDayIndex   int              `json:"shift_day_index"`
	RecipeName      string           `json:"recipe_name"`
	DayShift        HMPSShiftMetrics `json:"day_shift"`
	NightShift      HMPSShiftMetrics `json:"night_shift"`
	Total           HMPSReportTotal  `json:"total"`
	RecordedAt      string           `json:"recorded_at"`
	SnapshotTrigger string           `json:"snapshot_trigger"`
}

type HMPSShiftMetrics struct {
	Cases             int64   `json:"cases"`
	PouchInfeed       int64   `json:"pouch_infeed"`
	RunningSeconds    int64   `json:"running_seconds"`
	IdleSeconds       int64   `json:"idle_seconds"`
	DownSeconds       int64   `json:"down_seconds"`
	RatePerHour       float64 `json:"rate_per_hour"`
	EfficiencyPercent float64 `json:"efficiency_percent"`
}

type HMPSReportTotal struct {
	Cases             int64   `json:"cases"`
	PouchInfeed       int64   `json:"pouch_infeed"`
	RunningSeconds    int64   `json:"running_seconds"`
	EfficiencyPercent float64 `json:"efficiency_percent"`
}

type hmpsFaultMeta struct {
	Message      string
	Category     string
	PriorityRank int
	Enabled      bool
}

type hmpsShiftAccumulator struct {
	ShiftKey            string    `json:"shift_key"`
	ShiftWindow         string    `json:"shift_window"`
	ShiftStart          time.Time `json:"shift_start"`
	LastTimestamp       time.Time `json:"last_timestamp"`
	LastTotalBatchCount int64     `json:"last_total_batch_count"`
	CasesPacked         int64     `json:"cases_packed"`
	RunningSeconds      int64     `json:"running_seconds"`
	DownSeconds         int64     `json:"down_seconds"`
	IdleSeconds         int64     `json:"idle_seconds"`
}

type HMPSCurrentData struct {
	Timestamp                 time.Time `json:"timestamp"`
	ConnectionStatus          string    `json:"connection_status"`
	Status                    string    `json:"status"`
	MachineStateCode          int       `json:"machine_state_code"`
	MachineStateLabel         string    `json:"machine_state_label"`
	CycleRunning              bool      `json:"cycle_running"`
	CycleStopped              bool      `json:"cycle_stopped"`
	ProductionRunning         bool      `json:"production_running"`
	RecipeIndicator           int       `json:"recipe_indicator"`
	RecipeName                string    `json:"recipe_name"`
	CasesPacked               int64     `json:"cases_packed"`
	BatchCount                int64     `json:"batch_count"`
	TotalBatchCount           int64     `json:"total_batch_count"`
	NativeBatchCount          int64     `json:"native_batch_count"`
	NativeTotalBatchCount     int64     `json:"native_total_batch_count"`
	CurrentRunningMinutes     float64   `json:"current_running_minutes"`
	CurrentIdleMinutes        float64   `json:"current_idle_minutes"`
	CurrentDownMinutes        float64   `json:"current_down_minutes"`
	CurrentCaseRate           float64   `json:"current_case_rate"`
	HourlyRateSinceReset      float64   `json:"hourly_rate_since_reset"`
	NativeCartonRatePerMin    float64   `json:"native_carton_rate_per_min"`
	NativeCartonRatePerHour   float64   `json:"native_carton_rate_per_hour"`
	NativeCurrentShiftCode    int       `json:"native_current_shift_code"`
	NativeCurrentShiftLabel   string    `json:"native_current_shift_label"`
	HMPSShiftDay              int       `json:"hmps_shift_day"`
	HMPSCurrentShiftCode      int       `json:"hmps_current_shift_code"`
	HMPSCurrentShiftLabel     string    `json:"hmps_current_shift_label"`
	HMPSShiftStartTS          string    `json:"hmps_shift_start_ts"`
	HMPSCaseCounter           int64     `json:"hmps_case_counter"`
	HMPSTotalCaseCounter      int64     `json:"hmps_total_case_counter"`
	DayShiftCases             int64     `json:"day_shift_cases"`
	NightShiftCases           int64     `json:"night_shift_cases"`
	DayShiftPouchInfeed       int64     `json:"day_shift_pouch_infeed"`
	NightShiftPouchInfeed     int64     `json:"night_shift_pouch_infeed"`
	DayShiftRunningSeconds    int64     `json:"day_shift_running_seconds"`
	NightShiftRunningSeconds  int64     `json:"night_shift_running_seconds"`
	DayShiftIdleSeconds       int64     `json:"day_shift_idle_seconds"`
	NightShiftIdleSeconds     int64     `json:"night_shift_idle_seconds"`
	DayShiftDownSeconds       int64     `json:"day_shift_down_seconds"`
	NightShiftDownSeconds     int64     `json:"night_shift_down_seconds"`
	DayShiftRatePerHour       float64   `json:"day_shift_rate_per_hour"`
	NightShiftRatePerHour     float64   `json:"night_shift_rate_per_hour"`
	DerivedDayShiftCases      int64     `json:"derived_day_shift_cases"`
	DerivedNightShiftCases    int64     `json:"derived_night_shift_cases"`
	ReportingShift            string    `json:"reporting_shift"`
	ReportingShiftWindow      string    `json:"reporting_shift_window"`
	ReportingShiftStart       time.Time `json:"reporting_shift_start"`
	ReportingShiftCases       int64     `json:"reporting_shift_cases"`
	ReportingShiftPouchInfeed int64     `json:"reporting_shift_pouch_infeed"`
	ReportingRunningSeconds   int64     `json:"reporting_running_seconds"`
	ReportingDownSeconds      int64     `json:"reporting_down_seconds"`
	ReportingIdleSeconds      int64     `json:"reporting_idle_seconds"`
	ReportingRatePerHour      float64   `json:"reporting_rate_per_hour"`
	ReportingShiftSource      string    `json:"reporting_shift_source"`
	ActiveFaultCount          int       `json:"active_fault_count"`
	HighestPriorityFault      string    `json:"highest_priority_fault"`
	HighestPriorityCategory   string    `json:"highest_priority_category"`
	HighestPriorityRank       int       `json:"highest_priority_rank"`
	LastUpdate                time.Time `json:"last_update"`
}

type HMPSService struct {
	config        *config.Config
	conn          *nats.Conn
	sub           *nats.Subscription
	mu            sync.RWMutex
	current       HMPSCurrentData
	faultMap      map[string]hmpsFaultMeta
	shiftAcc      hmpsShiftAccumulator
	db            *sql.DB
	lastShiftCode int
}

func NewHMPSService(cfg *config.Config) (*HMPSService, error) {
	service := &HMPSService{
		config: cfg,
		current: HMPSCurrentData{
			ConnectionStatus: "offline",
			Status:           "unknown",
			RecipeName:       "Unknown",
		},
		faultMap: make(map[string]hmpsFaultMeta),
	}

	service.loadFaultMap("../docs/current/HMPS/HMPS_category_mapping.csv")
	service.loadShiftState()
	if err := service.initReportsDB(); err != nil {
		log.Printf("Warning: HMPS reports DB init failed: %v — historical reports disabled", err)
	}
	return service, nil
}

func (hs *HMPSService) Start() error {
	subject := hs.config.NATS.HMPSSubject
	if subject == "" {
		subject = "plc.HMPS"
	}

	log.Printf("Connecting HMPS dashboard service to NATS at %s", hs.config.NATS.URL)

	conn, err := nats.Connect(hs.config.NATS.URL,
		nats.Name("HMPS-Dashboard"),
		nats.ReconnectWait(hs.config.NATS.ReconnectWait),
		nats.MaxReconnects(hs.config.NATS.MaxReconnect),
	)
	if err != nil {
		return err
	}

	hs.conn = conn
	sub, err := hs.conn.Subscribe(subject, hs.handleMessage)
	if err != nil {
		return err
	}
	hs.sub = sub

	hs.mu.Lock()
	hs.current.ConnectionStatus = "online"
	hs.mu.Unlock()

	log.Printf("HMPS dashboard service subscribed to %s", subject)
	return nil
}

func (hs *HMPSService) Stop() {
	if hs.sub != nil {
		_ = hs.sub.Unsubscribe()
	}
	if hs.conn != nil {
		hs.conn.Close()
	}
	if hs.db != nil {
		hs.db.Close()
	}
	hs.mu.Lock()
	hs.current.ConnectionStatus = "offline"
	hs.mu.Unlock()
}

func (hs *HMPSService) initReportsDB() error {
	db, err := sql.Open("sqlite", hmpsReportsDBPath)
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS hmps_daily_reports (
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
	)`)
	if err != nil {
		db.Close()
		return fmt.Errorf("create table: %w", err)
	}
	hs.db = db
	log.Printf("HMPS reports DB ready at %s", hmpsReportsDBPath)
	return nil
}

// logShiftSnapshot captures a production-day snapshot into the DB.
// Called when Night→Day shift transition is detected (07:00 boundary).
// Uses the data still held in hs.current BEFORE it gets zeroed by the PLC.
func (hs *HMPSService) logShiftSnapshot(prevData HMPSCurrentData, trigger string) {
	if hs.db == nil {
		return
	}
	// Production date = the day the preceding day shift started.
	// Since the Night→Day transition fires at 07:00, subtract a few hours
	// to land on yesterday's date regardless of minor clock drift.
	now := time.Now().In(hmpsLocalTimezone)
	prodDate := now.Add(-8 * time.Hour).Format("2006-01-02")

	_, err := hs.db.Exec(`INSERT INTO hmps_daily_reports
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
			snapshot_trigger=excluded.snapshot_trigger`,
		prodDate,
		prevData.HMPSShiftDay,
		prevData.RecipeName,
		prevData.DayShiftCases, prevData.DayShiftPouchInfeed,
		prevData.DayShiftRunningSeconds, prevData.DayShiftIdleSeconds, prevData.DayShiftDownSeconds, prevData.DayShiftRatePerHour,
		prevData.NightShiftCases, prevData.NightShiftPouchInfeed,
		prevData.NightShiftRunningSeconds, prevData.NightShiftIdleSeconds, prevData.NightShiftDownSeconds, prevData.NightShiftRatePerHour,
		now.Format(time.RFC3339),
		trigger,
	)
	if err != nil {
		log.Printf("HMPS reports DB write error: %v", err)
		return
	}
	log.Printf("HMPS daily snapshot saved for %s (trigger=%s)", prodDate, trigger)
}

// GetDailyReport returns the stored report for a given date (YYYY-MM-DD).
// Returns (nil, nil) when no record exists for that date.
func (hs *HMPSService) GetDailyReport(date string) (*HMPSShiftReport, error) {
	if hs.db == nil {
		return nil, fmt.Errorf("reports database not available")
	}
	row := hs.db.QueryRow(`SELECT
		production_date, shift_day_index, recipe_name,
		ds_cases, ds_pouch_infeed, ds_running_seconds, ds_idle_seconds, ds_down_seconds, ds_rate_per_hour,
		ns_cases, ns_pouch_infeed, ns_running_seconds, ns_idle_seconds, ns_down_seconds, ns_rate_per_hour,
		recorded_at, snapshot_trigger
		FROM hmps_daily_reports WHERE production_date = ?`, date)

	var r HMPSShiftReport
	var ds, ns HMPSShiftMetrics
	err := row.Scan(
		&r.Date, &r.ShiftDayIndex, &r.RecipeName,
		&ds.Cases, &ds.PouchInfeed, &ds.RunningSeconds, &ds.IdleSeconds, &ds.DownSeconds, &ds.RatePerHour,
		&ns.Cases, &ns.PouchInfeed, &ns.RunningSeconds, &ns.IdleSeconds, &ns.DownSeconds, &ns.RatePerHour,
		&r.RecordedAt, &r.SnapshotTrigger,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	// Compute efficiencies
	if total := ds.RunningSeconds + ds.IdleSeconds + ds.DownSeconds; total > 0 {
		ds.EfficiencyPercent = float64(ds.RunningSeconds) / float64(total) * 100.0
	}
	if total := ns.RunningSeconds + ns.IdleSeconds + ns.DownSeconds; total > 0 {
		ns.EfficiencyPercent = float64(ns.RunningSeconds) / float64(total) * 100.0
	}

	r.DayShift = ds
	r.NightShift = ns

	totalRun := ds.RunningSeconds + ns.RunningSeconds
	totalAll := ds.RunningSeconds + ds.IdleSeconds + ds.DownSeconds + ns.RunningSeconds + ns.IdleSeconds + ns.DownSeconds
	eff := 0.0
	if totalAll > 0 {
		eff = float64(totalRun) / float64(totalAll) * 100.0
	}
	r.Total = HMPSReportTotal{
		Cases:             ds.Cases + ns.Cases,
		PouchInfeed:       ds.PouchInfeed + ns.PouchInfeed,
		RunningSeconds:    totalRun,
		EfficiencyPercent: eff,
	}
	return &r, nil
}

// GetReportsRange returns stored reports between start and end dates inclusive (YYYY-MM-DD).
func (hs *HMPSService) GetReportsRange(start, end string) ([]HMPSShiftReport, error) {
	if hs.db == nil {
		return nil, fmt.Errorf("reports database not available")
	}
	rows, err := hs.db.Query(`SELECT
		production_date, shift_day_index, recipe_name,
		ds_cases, ds_pouch_infeed, ds_running_seconds, ds_idle_seconds, ds_down_seconds, ds_rate_per_hour,
		ns_cases, ns_pouch_infeed, ns_running_seconds, ns_idle_seconds, ns_down_seconds, ns_rate_per_hour,
		recorded_at, snapshot_trigger
		FROM hmps_daily_reports
		WHERE production_date >= ? AND production_date <= ?
		ORDER BY production_date ASC`, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reports []HMPSShiftReport
	for rows.Next() {
		var r HMPSShiftReport
		var ds, ns HMPSShiftMetrics
		if err := rows.Scan(
			&r.Date, &r.ShiftDayIndex, &r.RecipeName,
			&ds.Cases, &ds.PouchInfeed, &ds.RunningSeconds, &ds.IdleSeconds, &ds.DownSeconds, &ds.RatePerHour,
			&ns.Cases, &ns.PouchInfeed, &ns.RunningSeconds, &ns.IdleSeconds, &ns.DownSeconds, &ns.RatePerHour,
			&r.RecordedAt, &r.SnapshotTrigger,
		); err != nil {
			return nil, err
		}
		if total := ds.RunningSeconds + ds.IdleSeconds + ds.DownSeconds; total > 0 {
			ds.EfficiencyPercent = float64(ds.RunningSeconds) / float64(total) * 100.0
		}
		if total := ns.RunningSeconds + ns.IdleSeconds + ns.DownSeconds; total > 0 {
			ns.EfficiencyPercent = float64(ns.RunningSeconds) / float64(total) * 100.0
		}
		r.DayShift = ds
		r.NightShift = ns
		totalRun := ds.RunningSeconds + ns.RunningSeconds
		totalAll := ds.RunningSeconds + ds.IdleSeconds + ds.DownSeconds + ns.RunningSeconds + ns.IdleSeconds + ns.DownSeconds
		eff := 0.0
		if totalAll > 0 {
			eff = float64(totalRun) / float64(totalAll) * 100.0
		}
		r.Total = HMPSReportTotal{
			Cases:             ds.Cases + ns.Cases,
			PouchInfeed:       ds.PouchInfeed + ns.PouchInfeed,
			RunningSeconds:    totalRun,
			EfficiencyPercent: eff,
		}
		reports = append(reports, r)
	}
	return reports, rows.Err()
}

func (hs *HMPSService) GetCurrentData() HMPSCurrentData {
	hs.mu.RLock()
	defer hs.mu.RUnlock()
	return hs.current
}

func (hs *HMPSService) handleMessage(msg *nats.Msg) {
	var plcData models.PLCData
	if err := json.Unmarshal(msg.Data, &plcData); err != nil {
		log.Printf("HMPS service parse error: %v", err)
		return
	}

	cycleRunning := getBoolTag(plcData.Tags, "CYCLE_RUNNING")
	cycleStopped := getBoolTag(plcData.Tags, "CYCLE_STOPPED")
	productionRunning := getBoolTag(plcData.Tags, "PRODUCTION_RUNNING")
	nativeRecipeIndicator := getIntTag(plcData.Tags, "RECIPE_INDICATOR")
	nativeBatchCount := getInt64Tag(plcData.Tags, "BATCH_COUNT")
	nativeTotalBatchCount := getInt64Tag(plcData.Tags, "TOTAL_BATCH_COUNT")
	casePulse := getBoolTag(plcData.Tags, "CARTON_PUSHED_OUT_ONS")
	nativeCurrentRunningMinutes := getFloatTag(plcData.Tags, "CURRENT_RUNNING_TIME")
	nativeCurrentIdleMinutes := getFloatTag(plcData.Tags, "CURRENT_IDLE_TIMER")
	nativeCurrentDownMinutes := getFloatTag(plcData.Tags, "CURRENT_FAULT_TIME")
	hourlyRateSinceReset := getFloatTag(plcData.Tags, "HOURLY_RATE_SINCE_BATCH_RESET")
	nativeCartonRatePerMin := getFloatTag(plcData.Tags, "CARTON_RATE_CALC.AVERAGE_RATE")
	nativeCurrentShiftCode := getIntTag(plcData.Tags, "CURRENT_SHIFT")
	morningShiftFlag := getBoolTag(plcData.Tags, "MORNING_SHIFT_FLAG")
	afternoonShiftFlag := getBoolTag(plcData.Tags, "AFTERNOON_SHIFT_FLAG")
	nightShiftFlag := getBoolTag(plcData.Tags, "NIGHT_SHIFT_FLAG")
	morningShiftCount := getInt64Tag(plcData.Tags, "MORNING_SHIFT_COUNT")
	morningShiftLHSCount := getInt64Tag(plcData.Tags, "MORNING_SHIFT_LHS_COUNT")
	morningShiftRHSCount := getInt64Tag(plcData.Tags, "MORNING_SHIFT_RHS_COUNT")
	afternoonShiftCases := getInt64Tag(plcData.Tags, "AFTERNOON_SHIFT_LHS_COUNT") + getInt64Tag(plcData.Tags, "AFTERNOON_SHIFT_RHS_COUNT")
	nightShiftCases := getInt64Tag(plcData.Tags, "NIGHT_SHIFT_LHS_COUNT") + getInt64Tag(plcData.Tags, "NIGHT_SHIFT_RHS_COUNT")
	hmpsShiftDay := getIntTag(plcData.Tags, "HMPS_SHIFT_DAY")
	hmpsCurrentShiftCode := getIntTag(plcData.Tags, "HMPS_CURRENT_SHIFT")
	hmpsShiftStartTS := getStringTag(plcData.Tags, "HMPS_SHIFT_START_TS")
	hmpsCaseCounter := getInt64Tag(plcData.Tags, "HMPS_CASE_COUNTER")
	hmpsTotalCaseCounter := getInt64Tag(plcData.Tags, "HMPS_TOTAL_CASE_COUNTER")
	hmpsDayShiftCases := getInt64Tag(plcData.Tags, "HMPS_DS_CASES_PACKED")
	hmpsNightShiftCases := getInt64Tag(plcData.Tags, "HMPS_NS_CASES_PACKED")
	hmpsDayRunningSeconds := getInt64Tag(plcData.Tags, "HMPS_DS_RUNNING_TIME")
	hmpsNightRunningSeconds := getInt64Tag(plcData.Tags, "HMPS_NS_RUNNING_TIME")
	hmpsDayIdleSeconds := getInt64Tag(plcData.Tags, "HMPS_DS_IDLE_TIME")
	hmpsNightIdleSeconds := getInt64Tag(plcData.Tags, "HMPS_NS_IDLE_TIME")
	hmpsDayDownSeconds := getInt64Tag(plcData.Tags, "HMPS_DS_DOWN_TIME")
	hmpsNightDownSeconds := getInt64Tag(plcData.Tags, "HMPS_NS_DOWN_TIME")
	hmpsDayShiftRate := getFloatTag(plcData.Tags, "HMPS_DS_CASE_RATE")
	hmpsNightShiftRate := getFloatTag(plcData.Tags, "HMPS_NS_CASE_RATE")
	hmpsCurrentCaseRate := getFloatTag(plcData.Tags, "HMPS_CURRENT_CASE_RATE")
	hmpsDayShiftPouchInfeed := getInt64Tag(plcData.Tags, "HMPS_DS_POUCH_INFEED")
	hmpsNightShiftPouchInfeed := getInt64Tag(plcData.Tags, "HMPS_NS_POUCH_INFEED")
	hmpsCurrentRecipe := getIntTag(plcData.Tags, "HMPS_CURRENT_RECIPE")
	hmpsMachineState := getIntTag(plcData.Tags, "HMPS_MACHINE_STATE")
	hmpsCurrentRunningMinutes := getFloatTag(plcData.Tags, "HMPS_CURRENT_RUNNING_TIME")
	hmpsCurrentIdleMinutes := getFloatTag(plcData.Tags, "HMPS_CURRENT_IDLE_TIME")
	hmpsCurrentDownMinutes := getFloatTag(plcData.Tags, "HMPS_CURRENT_DOWN_TIME")
	useNormalizedTags := hasTag(plcData.Tags, "HMPS_CURRENT_SHIFT") || hasTag(plcData.Tags, "HMPS_CASE_COUNTER") || hasTag(plcData.Tags, "HMPS_TOTAL_CASE_COUNTER") || hasTag(plcData.Tags, "HMPS_DS_RUNNING_TIME") || hasTag(plcData.Tags, "HMPS_NS_RUNNING_TIME") || hasTag(plcData.Tags, "HMPS_DS_POUCH_INFEED") || hasTag(plcData.Tags, "HMPS_NS_POUCH_INFEED")

	hs.mu.Lock()
	defer hs.mu.Unlock()

	// Capture a snapshot of the previous state before overwriting hs.current.
	// This is used to persist production-day data when a Night→Day transition
	// is detected (the PLC clears the slot at 07:00, so we must save BEFORE).
	prevData := hs.current

	highestFault, highestCategory, highestRank, activeCount := hs.getFaultSummary(plcData.Tags)

	ts := plcData.Timestamp
	if ts.IsZero() {
		ts = time.Now()
	}

	reportingShift, reportingWindow, reportingShiftStart := getHMPSReportingShift(ts)
	recipeIndicator := nativeRecipeIndicator
	if hasTag(plcData.Tags, "HMPS_CURRENT_RECIPE") {
		recipeIndicator = hmpsCurrentRecipe
	}

	currentRunningMinutes := nativeCurrentRunningMinutes
	if hasTag(plcData.Tags, "HMPS_CURRENT_RUNNING_TIME") {
		currentRunningMinutes = hmpsCurrentRunningMinutes
	}
	currentIdleMinutes := nativeCurrentIdleMinutes
	if hasTag(plcData.Tags, "HMPS_CURRENT_IDLE_TIME") {
		currentIdleMinutes = hmpsCurrentIdleMinutes
	}
	currentDownMinutes := nativeCurrentDownMinutes
	if hasTag(plcData.Tags, "HMPS_CURRENT_DOWN_TIME") {
		currentDownMinutes = hmpsCurrentDownMinutes
	}

	derivedMorningCases := morningShiftCount
	if derivedMorningCases == 0 {
		derivedMorningCases = morningShiftLHSCount + morningShiftRHSCount
	}
	derivedDayShiftCases := derivedMorningCases + afternoonShiftCases

	status := deriveHMPSStatus(hmpsMachineState, cycleRunning, cycleStopped, productionRunning)
	machineStateCode := hmpsMachineState
	if machineStateCode < 0 || machineStateCode > 3 {
		machineStateCode = deriveHMPSMachineStateCode(cycleRunning, cycleStopped, productionRunning)
	}
	machineStateLabel := describeHMPSMachineState(machineStateCode)

	dayShiftCases := derivedDayShiftCases
	nightShiftCasesNormalized := nightShiftCases
	dayShiftPouchInfeed := int64(0)
	nightShiftPouchInfeed := int64(0)
	dayRunningSeconds := hs.shiftAcc.RunningSeconds
	nightRunningSeconds := hs.shiftAcc.RunningSeconds
	dayIdleSeconds := hs.shiftAcc.IdleSeconds
	nightIdleSeconds := hs.shiftAcc.IdleSeconds
	dayDownSeconds := hs.shiftAcc.DownSeconds
	nightDownSeconds := hs.shiftAcc.DownSeconds
	dayShiftRate := 0.0
	nightShiftRate := 0.0

	if useNormalizedTags {
		dayShiftCases = hmpsDayShiftCases
		nightShiftCasesNormalized = hmpsNightShiftCases
		dayShiftPouchInfeed = hmpsDayShiftPouchInfeed
		nightShiftPouchInfeed = hmpsNightShiftPouchInfeed
		dayRunningSeconds = hmpsDayRunningSeconds
		nightRunningSeconds = hmpsNightRunningSeconds
		dayIdleSeconds = hmpsDayIdleSeconds
		nightIdleSeconds = hmpsNightIdleSeconds
		dayDownSeconds = hmpsDayDownSeconds
		nightDownSeconds = hmpsNightDownSeconds
		dayShiftRate = hmpsDayShiftRate
		nightShiftRate = hmpsNightShiftRate
		if hmpsCurrentShiftCode == 1 || hmpsCurrentShiftCode == 2 {
			reportingShift = describeHMPSNormalizedShift(hmpsCurrentShiftCode)
			reportingWindow = hmpsShiftWindow(hmpsCurrentShiftCode)
		}
		reportingShiftStart = parseHMPSShiftStart(hmpsShiftStartTS, reportingShiftStart)
	} else {
		hs.updateShiftAccumulator(ts, reportingShift, reportingWindow, reportingShiftStart, cycleRunning, cycleStopped, productionRunning, nativeTotalBatchCount)
		if reportingShift == "Day Shift" {
			dayRunningSeconds = hs.shiftAcc.RunningSeconds
			dayIdleSeconds = hs.shiftAcc.IdleSeconds
			dayDownSeconds = hs.shiftAcc.DownSeconds
		} else {
			nightRunningSeconds = hs.shiftAcc.RunningSeconds
			nightIdleSeconds = hs.shiftAcc.IdleSeconds
			nightDownSeconds = hs.shiftAcc.DownSeconds
		}
	}

	if hmpsCurrentShiftCode != 1 && hmpsCurrentShiftCode != 2 {
		if reportingShift == "Day Shift" {
			hmpsCurrentShiftCode = 1
		} else {
			hmpsCurrentShiftCode = 2
		}
	}

	reportingShiftCases := nightShiftCasesNormalized
	reportingShiftPouchInfeed := nightShiftPouchInfeed
	reportingRunningSeconds := nightRunningSeconds
	reportingIdleSeconds := nightIdleSeconds
	reportingDownSeconds := nightDownSeconds
	reportingRatePerHour := nightShiftRate
	if hmpsCurrentShiftCode == 1 {
		reportingShiftCases = dayShiftCases
		reportingShiftPouchInfeed = dayShiftPouchInfeed
		reportingRunningSeconds = dayRunningSeconds
		reportingIdleSeconds = dayIdleSeconds
		reportingDownSeconds = dayDownSeconds
		reportingRatePerHour = dayShiftRate
	}

	if reportingRatePerHour == 0 {
		if hmpsCurrentCaseRate > 0 {
			reportingRatePerHour = hmpsCurrentCaseRate
		} else if !useNormalizedTags && hs.shiftAcc.RunningSeconds >= 300 && hs.shiftAcc.CasesPacked > 0 {
			reportingRatePerHour = float64(hs.shiftAcc.CasesPacked) * 3600 / float64(hs.shiftAcc.RunningSeconds)
		} else if hourlyRateSinceReset > 0 {
			reportingRatePerHour = hourlyRateSinceReset
		} else if nativeCartonRatePerMin > 0 {
			reportingRatePerHour = nativeCartonRatePerMin * 60
		}
	}

	caseCounter := nativeBatchCount
	totalCaseCounter := nativeTotalBatchCount
	if useNormalizedTags {
		caseCounter = hmpsCaseCounter
		totalCaseCounter = hmpsTotalCaseCounter
	}

	casesPacked := caseCounter
	if casesPacked == 0 && totalCaseCounter > 0 {
		casesPacked = totalCaseCounter
	}
	if casesPacked == 0 && !useNormalizedTags && casePulse {
		casesPacked = hs.current.CasesPacked + 1
	}

	hs.current.Timestamp = ts
	hs.current.LastUpdate = time.Now()
	hs.current.ConnectionStatus = "online"
	hs.current.Status = status
	hs.current.MachineStateCode = machineStateCode
	hs.current.MachineStateLabel = machineStateLabel
	hs.current.CycleRunning = cycleRunning
	hs.current.CycleStopped = cycleStopped
	hs.current.ProductionRunning = productionRunning
	hs.current.RecipeIndicator = recipeIndicator
	hs.current.RecipeName = recipeName(recipeIndicator)
	hs.current.CasesPacked = casesPacked
	hs.current.BatchCount = caseCounter
	hs.current.TotalBatchCount = totalCaseCounter
	hs.current.NativeBatchCount = nativeBatchCount
	hs.current.NativeTotalBatchCount = nativeTotalBatchCount
	hs.current.CurrentRunningMinutes = currentRunningMinutes
	hs.current.CurrentIdleMinutes = currentIdleMinutes
	hs.current.CurrentDownMinutes = currentDownMinutes
	hs.current.CurrentCaseRate = hmpsCurrentCaseRate
	hs.current.HourlyRateSinceReset = hourlyRateSinceReset
	hs.current.NativeCartonRatePerMin = nativeCartonRatePerMin
	hs.current.NativeCartonRatePerHour = nativeCartonRatePerMin * 60
	hs.current.NativeCurrentShiftCode = nativeCurrentShiftCode
	hs.current.NativeCurrentShiftLabel = describeHMPSNativeShift(nativeCurrentShiftCode, morningShiftFlag, afternoonShiftFlag, nightShiftFlag)
	hs.current.HMPSShiftDay = hmpsShiftDay
	hs.current.HMPSCurrentShiftCode = hmpsCurrentShiftCode
	hs.current.HMPSCurrentShiftLabel = describeHMPSNormalizedShift(hmpsCurrentShiftCode)
	hs.current.HMPSShiftStartTS = hmpsShiftStartTS
	hs.current.HMPSCaseCounter = hmpsCaseCounter
	hs.current.HMPSTotalCaseCounter = hmpsTotalCaseCounter
	hs.current.DayShiftCases = dayShiftCases
	hs.current.NightShiftCases = nightShiftCasesNormalized
	hs.current.DayShiftPouchInfeed = dayShiftPouchInfeed
	hs.current.NightShiftPouchInfeed = nightShiftPouchInfeed
	hs.current.DayShiftRunningSeconds = dayRunningSeconds
	hs.current.NightShiftRunningSeconds = nightRunningSeconds
	hs.current.DayShiftIdleSeconds = dayIdleSeconds
	hs.current.NightShiftIdleSeconds = nightIdleSeconds
	hs.current.DayShiftDownSeconds = dayDownSeconds
	hs.current.NightShiftDownSeconds = nightDownSeconds
	hs.current.DayShiftRatePerHour = dayShiftRate
	hs.current.NightShiftRatePerHour = nightShiftRate
	hs.current.DerivedDayShiftCases = dayShiftCases
	hs.current.DerivedNightShiftCases = nightShiftCasesNormalized
	hs.current.ReportingShift = reportingShift
	hs.current.ReportingShiftWindow = reportingWindow
	hs.current.ReportingShiftStart = reportingShiftStart
	hs.current.ReportingShiftCases = reportingShiftCases
	hs.current.ReportingShiftPouchInfeed = reportingShiftPouchInfeed
	hs.current.ReportingRunningSeconds = reportingRunningSeconds
	hs.current.ReportingDownSeconds = reportingDownSeconds
	hs.current.ReportingIdleSeconds = reportingIdleSeconds
	hs.current.ReportingRatePerHour = reportingRatePerHour
	if useNormalizedTags {
		hs.current.ReportingShiftSource = "PLC normalized HMPS reporting tags"
	} else {
		hs.current.ReportingShiftSource = "Native HMPS counters with dashboard-side accumulator fallback"
	}
	hs.current.ActiveFaultCount = activeCount
	hs.current.HighestPriorityFault = highestFault
	hs.current.HighestPriorityCategory = highestCategory
	hs.current.HighestPriorityRank = highestRank

	// Detect Night(2)→Day(1) transition: the PLC is about to clear the slot.
	// Snapshot prevData (which still holds the completed production-day totals).
	if useNormalizedTags &&
		hs.lastShiftCode == 2 && hmpsCurrentShiftCode == 1 &&
		prevData.DayShiftCases+prevData.NightShiftCases > 0 {
		go hs.logShiftSnapshot(prevData, "night_to_day_boundary")
	}
	hs.lastShiftCode = hmpsCurrentShiftCode

	if !useNormalizedTags {
		hs.persistShiftState()
	}
}

func (hs *HMPSService) updateShiftAccumulator(ts time.Time, shiftKey, shiftWindow string, shiftStart time.Time, cycleRunning, cycleStopped, productionRunning bool, totalBatchCount int64) {
	if hs.shiftAcc.ShiftKey != shiftKey || hs.shiftAcc.ShiftStart.IsZero() || !hs.shiftAcc.ShiftStart.Equal(shiftStart) {
		hs.shiftAcc = hmpsShiftAccumulator{
			ShiftKey:            shiftKey,
			ShiftWindow:         shiftWindow,
			ShiftStart:          shiftStart,
			LastTimestamp:       ts,
			LastTotalBatchCount: totalBatchCount,
		}
		return
	}

	if !hs.shiftAcc.LastTimestamp.IsZero() {
		delta := ts.Sub(hs.shiftAcc.LastTimestamp)
		if delta > 0 && delta <= hmpsMaxAccumulatorGap {
			seconds := int64(delta / time.Second)
			if seconds == 0 {
				seconds = 1
			}
			switch {
			case cycleStopped:
				hs.shiftAcc.DownSeconds += seconds
			case cycleRunning && productionRunning:
				hs.shiftAcc.RunningSeconds += seconds
			case cycleRunning:
				hs.shiftAcc.IdleSeconds += seconds
			}
		}
	}

	if totalBatchCount > 0 {
		if hs.shiftAcc.LastTotalBatchCount > 0 && totalBatchCount >= hs.shiftAcc.LastTotalBatchCount {
			hs.shiftAcc.CasesPacked += totalBatchCount - hs.shiftAcc.LastTotalBatchCount
		}
		hs.shiftAcc.LastTotalBatchCount = totalBatchCount
	}

	hs.shiftAcc.LastTimestamp = ts
}

func (hs *HMPSService) loadShiftState() {
	data, err := os.ReadFile(hmpsShiftStatePath)
	if err != nil {
		return
	}

	var state hmpsShiftAccumulator
	if err := json.Unmarshal(data, &state); err != nil {
		log.Printf("HMPS shift state not loaded: %v", err)
		return
	}

	hs.shiftAcc = state
}

func (hs *HMPSService) persistShiftState() {
	data, err := json.Marshal(hs.shiftAcc)
	if err != nil {
		log.Printf("HMPS shift state marshal failed: %v", err)
		return
	}
	if err := os.WriteFile(hmpsShiftStatePath, data, 0644); err != nil {
		log.Printf("HMPS shift state save failed: %v", err)
	}
}

func (hs *HMPSService) getFaultSummary(tags map[string]interface{}) (string, string, int, int) {
	activeCount := 0
	highestFault := "No active faults"
	highestCategory := "-"
	highestRank := 999

	keys := make([]string, 0, len(tags))
	for key := range tags {
		if strings.HasPrefix(key, "FAULTS.F[") {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)

	for _, key := range keys {
		if !getBoolTag(tags, key) {
			continue
		}
		meta, ok := hs.faultMap[key]
		if !ok || !meta.Enabled {
			continue
		}
		activeCount++
		if meta.PriorityRank < highestRank {
			highestRank = meta.PriorityRank
			highestFault = meta.Message
			highestCategory = meta.Category
		}
	}

	if activeCount == 0 {
		return highestFault, highestCategory, 0, 0
	}

	return highestFault, highestCategory, highestRank, activeCount
}

func (hs *HMPSService) loadFaultMap(path string) {
	file, err := os.Open(path)
	if err != nil {
		log.Printf("HMPS fault map not loaded: %v", err)
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		log.Printf("HMPS fault map parse error: %v", err)
		return
	}

	for idx, record := range records {
		if idx == 0 || len(record) < 7 {
			continue
		}
		tagName := strings.TrimSpace(record[1])
		priorityRank, _ := strconv.Atoi(strings.TrimSpace(record[5]))
		enabled := strings.EqualFold(strings.TrimSpace(record[6]), "true")
		hs.faultMap[tagName] = hmpsFaultMeta{
			Message:      strings.TrimSpace(record[3]),
			Category:     strings.TrimSpace(record[4]),
			PriorityRank: priorityRank,
			Enabled:      enabled,
		}
	}

	log.Printf("Loaded %d HMPS fault map entries", len(hs.faultMap))
}

func getBoolTag(tags map[string]interface{}, key string) bool {
	value, ok := tags[key]
	if !ok {
		return false
	}
	switch v := value.(type) {
	case bool:
		return v
	case string:
		return strings.EqualFold(v, "true")
	default:
		return false
	}
}

func getIntTag(tags map[string]interface{}, key string) int {
	value, ok := tags[key]
	if !ok {
		return 0
	}
	switch v := value.(type) {
	case int:
		return v
	case int16:
		return int(v)
	case int32:
		return int(v)
	case int64:
		return int(v)
	case float64:
		return int(v)
	case float32:
		return int(v)
	default:
		return 0
	}
}

func getInt64Tag(tags map[string]interface{}, key string) int64 {
	value, ok := tags[key]
	if !ok {
		return 0
	}
	switch v := value.(type) {
	case int:
		return int64(v)
	case int16:
		return int64(v)
	case int32:
		return int64(v)
	case int64:
		return v
	case float32:
		return int64(v)
	case float64:
		return int64(v)
	default:
		return 0
	}
}

func getFloatTag(tags map[string]interface{}, key string) float64 {
	value, ok := tags[key]
	if !ok {
		return 0
	}
	switch v := value.(type) {
	case float64:
		return v
	case float32:
		return float64(v)
	case int:
		return float64(v)
	case int16:
		return float64(v)
	case int32:
		return float64(v)
	case int64:
		return float64(v)
	default:
		return 0
	}
}

func getStringTag(tags map[string]interface{}, key string) string {
	value, ok := tags[key]
	if !ok {
		return ""
	}
	switch v := value.(type) {
	case string:
		return strings.TrimSpace(v)
	default:
		return ""
	}
}

func hasTag(tags map[string]interface{}, key string) bool {
	_, ok := tags[key]
	return ok
}

func parseHMPSShiftStart(value string, fallback time.Time) time.Time {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return fallback
	}

	layouts := []string{
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05",
	}

	for _, layout := range layouts {
		if parsed, err := time.ParseInLocation(layout, trimmed, hmpsLocalTimezone); err == nil {
			return parsed
		}
	}

	return fallback
}

func describeHMPSNormalizedShift(code int) string {
	switch code {
	case 1:
		return "Day Shift"
	case 2:
		return "Night Shift"
	default:
		return "Unknown"
	}
}

func hmpsShiftWindow(code int) string {
	switch code {
	case 1:
		return "07:00-19:00"
	case 2:
		return "19:00-07:00"
	default:
		return "07:00-19:00"
	}
}

func deriveHMPSMachineStateCode(cycleRunning, cycleStopped, productionRunning bool) int {
	switch {
	case cycleStopped:
		return 3
	case cycleRunning && productionRunning:
		return 1
	case cycleRunning && !productionRunning:
		return 2
	default:
		return 0
	}
}

func describeHMPSMachineState(code int) string {
	switch code {
	case 1:
		return "RUNNING"
	case 2:
		return "IDLE"
	case 3:
		return "DOWN"
	default:
		return "UNKNOWN"
	}
}

func deriveHMPSStatus(machineState int, cycleRunning, cycleStopped, productionRunning bool) string {
	switch machineState {
	case 1:
		return "running"
	case 2:
		return "idle"
	case 3:
		return "stopped"
	}

	if cycleStopped {
		return "stopped"
	}
	if cycleRunning && productionRunning {
		return "running"
	}
	if cycleRunning {
		return "idle"
	}
	return "unknown"
}

func getHMPSReportingShift(ts time.Time) (string, string, time.Time) {
	local := ts.In(hmpsLocalTimezone)
	shiftStart := time.Date(local.Year(), local.Month(), local.Day(), 7, 0, 0, 0, hmpsLocalTimezone)
	if local.Hour() < 7 {
		shiftStart = shiftStart.Add(-12 * time.Hour)
		return "Night Shift", "19:00-07:00", shiftStart
	}
	if local.Hour() < 19 {
		return "Day Shift", "07:00-19:00", shiftStart
	}
	shiftStart = time.Date(local.Year(), local.Month(), local.Day(), 19, 0, 0, 0, hmpsLocalTimezone)
	return "Night Shift", "19:00-07:00", shiftStart
}

func describeHMPSNativeShift(code int, morning, afternoon, night bool) string {
	switch {
	case morning:
		return "Morning"
	case afternoon:
		return "Afternoon"
	case night:
		return "Night"
	}

	switch code {
	case 1:
		return "Morning"
	case 2:
		return "Afternoon"
	case 3:
		return "Night"
	default:
		return "Unknown"
	}
}

func recipeName(indicator int) string {
	switch indicator {
	case 1:
		return "Jelly"
	case 2:
		return "Gravy"
	case 4:
		return "Soup"
	case 8:
		return "Pate"
	case 0:
		return "No recipe"
	default:
		return "Unknown"
	}
}
