package main

import (
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	_ "github.com/lib/pq"
	"github.com/danomagnum/gologix"
)

// Config holds service configuration
type Config struct {
	ServiceName string `json:"service_name"`
	Port        int    `json:"port"`
	Database    struct {
		Host     string `json:"host"`
		Port     int    `json:"port"`
		Username string `json:"username"`
		Password string `json:"password"`
		Database string `json:"database"`
	} `json:"database"`
	PLC struct {
		IP   string   `json:"ip"`
		Slot int      `json:"slot"`
		Tags []string `json:"tags"`
	} `json:"plc"`
	NATS struct {
		Enabled       bool   `json:"enabled"`
		Broker        string `json:"broker"`
		SubjectPrefix string `json:"subject_prefix"`
	} `json:"nats"`
	Polling struct {
		IntervalSeconds     int `json:"interval_seconds"`
		AggregationInterval int `json:"aggregation_interval"`
	} `json:"polling"`
}

// CurrentState holds live water consumption data
type CurrentState struct {
	Timestamp         time.Time `json:"timestamp"`
	DailyLiters       float32   `json:"daily_liters"`
	WeeklyLiters      float32   `json:"weekly_liters"`
	MonthlyLiters     float32   `json:"monthly_liters"`
	LastDailyLiters   float32   `json:"last_daily_liters"`
	LastWeeklyLiters  float32   `json:"last_weekly_liters"`
	LastMonthlyLiters float32   `json:"last_monthly_liters"`
	CurrentRateLPH    float32   `json:"current_rate_lph"`
	PulseCount        int32     `json:"pulse_count"`
	Status            string    `json:"status"`
}

// HourlyConsumption represents sampled water usage
type HourlyConsumption struct {
	Timestamp      string  `json:"timestamp"`
	FlowRateLPH    float32 `json:"flow_rate_lph"`
	LitersInHour   float32 `json:"liters_in_hour"`
}

// DailyTotal represents aggregated daily usage
type DailyTotal struct {
	Date     string  `json:"date"`
	Liters   float32 `json:"liters"`
	CostUSD  float32 `json:"cost_usd"`
}

// Service holds service state
type Service struct {
	config         *Config
	db             *sql.DB
	client         *gologix.Client
	currentState   *CurrentState
	mu             sync.RWMutex
	logger         *log.Logger
	lastAggregated time.Time
	lastAggError   string
}

// NewService creates a new water utilities monitor service
func NewService(cfg *Config) (*Service, error) {
	logger := log.New(os.Stdout, "[water_monitor] ", log.LstdFlags|log.Lshortfile)

	// Connect to PostgreSQL
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.Username,
		cfg.Database.Password,
		cfg.Database.Database,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	logger.Println("✓ Connected to PostgreSQL:", cfg.Database.Database)

	s := &Service{
		config: cfg,
		db:     db,
		currentState: &CurrentState{
			Timestamp: time.Now(),
			Status:    "initializing",
		},
		logger: logger,
	}

	return s, nil
}

// Start starts the service polling loop and HTTP server
func (s *Service) Start() error {
	// Start polling and rollup goroutines
	go s.pollLoop()
	go s.aggregationLoop()

	// Setup HTTP routes
	s.setupRoutes()

	// Start HTTP server
	addr := fmt.Sprintf(":%d", s.config.Port)
	s.logger.Printf("Starting HTTP server on %s", addr)

	return http.ListenAndServe(addr, nil)
}

// pollLoop continuously reads PLC tags and updates database
func (s *Service) pollLoop() {
	interval := time.Duration(s.config.Polling.IntervalSeconds) * time.Second
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	s.logger.Printf("Poll loop started (interval: %v)", interval)

	for range ticker.C {
		if err := s.readPLCTags(); err != nil {
			s.logger.Printf("ERROR reading PLC: %v", err)
			s.mu.Lock()
			s.currentState.Status = "error"
			s.mu.Unlock()
			continue
		}

		if err := s.persistSample(); err != nil {
			s.logger.Printf("ERROR persisting sample: %v", err)
		}
	}
}

// readPLCTags reads current values from MN02 controller
func (s *Service) readPLCTags() error {
	// Reconnect if needed
	if s.client == nil {
		client := gologix.NewClient(s.config.PLC.IP)
		client.SocketTimeout = 5 * time.Second
		if err := client.Connect(); err != nil {
			return fmt.Errorf("failed to connect to PLC: %w", err)
		}
		s.client = client
		s.logger.Println("✓ Connected to PLC at", s.config.PLC.IP)
	}

	// Read all required tags
	var dailyL, weeklyL, monthlyL, lastDayL, lastWeekL, lastMonthL, rate float32
	var rawPulses int32

	readings := []struct {
		name string
		dest interface{}
	}{
		{"Water_Daily_Liters", &dailyL},
		{"Water_Weekly_Liters", &weeklyL},
		{"Water_Monthly_Liters", &monthlyL},
		{"Water_Last_Day_Liters", &lastDayL},
		{"Water_Last_Week_Liters", &lastWeekL},
		{"Water_Last_Month_Liters", &lastMonthL},
		{"Water_Daily_Rate_LPH", &rate},
		{"Water_Raw_Pulse_Count", &rawPulses},
	}

	for _, r := range readings {
		if err := s.client.Read(r.name, r.dest); err != nil {
			s.client.Disconnect()
			s.client = nil
			return fmt.Errorf("failed to read %s: %w", r.name, err)
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.currentState = &CurrentState{
		Timestamp:         time.Now(),
		DailyLiters:       dailyL,
		WeeklyLiters:      weeklyL,
		MonthlyLiters:     monthlyL,
		LastDailyLiters:   lastDayL,
		LastWeeklyLiters:  lastWeekL,
		LastMonthlyLiters: lastMonthL,
		CurrentRateLPH:    rate,
		PulseCount:        rawPulses,
		Status:            "healthy",
	}

	s.logger.Printf("Read: Daily=%.1f L, Rate=%.1f LPH, Pulses=%d",
		s.currentState.DailyLiters, s.currentState.CurrentRateLPH, s.currentState.PulseCount)

	return nil
}

// persistSample writes the current read to PostgreSQL hourly_samples
func (s *Service) persistSample() error {
	s.mu.RLock()
	state := s.currentState
	s.mu.RUnlock()

	_, err := s.db.Exec(`
		INSERT INTO hourly_samples (read_at, plc_timestamp, flow_rate_lph, liters_since_midnight, pulse_count, pulse_input_state)
		VALUES ($1, $2, $3, $4, $5, FALSE)
	`,
		state.Timestamp,
		state.Timestamp,
		state.CurrentRateLPH,
		state.DailyLiters,
		state.PulseCount,
	)

	return err
}

// setupRoutes configures HTTP endpoints
func (s *Service) setupRoutes() {
	http.HandleFunc("/api/water/current", s.handleCurrent)
	http.HandleFunc("/api/water/hourly", s.handleHourly)
	http.HandleFunc("/api/water/daily", s.handleDaily)
	http.HandleFunc("/api/water/weekly", s.handleWeekly)
	http.HandleFunc("/api/water/monthly", s.handleMonthly)
	http.HandleFunc("/health", s.handleHealth)
}

// handleCurrent returns current water consumption state
func (s *Service) handleCurrent(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	s.mu.RLock()
	state := s.currentState
	s.mu.RUnlock()

	json.NewEncoder(w).Encode(state)
}

// handleHourly returns hourly consumption (configurable period, default 24h)
func (s *Service) handleHourly(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	hours := 24
	if h := r.URL.Query().Get("hours"); h != "" {
		fmt.Sscanf(h, "%d", &hours)
		if hours > 168 {
			hours = 168
		}
	}

	since := time.Now().Add(-time.Duration(hours) * time.Hour)

	rows, err := s.db.Query(`
		SELECT read_at, flow_rate_lph
		FROM hourly_samples
		WHERE read_at >= $1
		ORDER BY read_at ASC
	`, since)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		s.logger.Printf("ERROR querying hourly data: %v", err)
		return
	}
	defer rows.Close()

	var data []HourlyConsumption

	for rows.Next() {
		var h HourlyConsumption
		var ts time.Time
		if err := rows.Scan(&ts, &h.FlowRateLPH); err != nil {
			s.logger.Printf("ERROR scanning row: %v", err)
			continue
		}
		h.Timestamp = ts.Format(time.RFC3339)
		data = append(data, h)
	}

	resp := map[string]interface{}{
		"period_hours": hours,
		"data":         data,
		"sample_count": len(data),
	}

	json.NewEncoder(w).Encode(resp)
}

// handleDaily returns daily totals (last 30 days)
func (s *Service) handleDaily(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	rows, err := s.db.Query(`
		SELECT reading_date, total_liters, water_cost_usd
		FROM daily_totals
		ORDER BY reading_date DESC
		LIMIT 30
	`)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		s.logger.Printf("ERROR querying daily data: %v", err)
		return
	}
	defer rows.Close()

	var data []DailyTotal
	totalLiters := float32(0.0)

	for rows.Next() {
		var d DailyTotal
		var readingDate time.Time
		if err := rows.Scan(&readingDate, &d.Liters, &d.CostUSD); err != nil {
			s.logger.Printf("ERROR scanning row: %v", err)
			continue
		}
		d.Date = readingDate.Format("2006-01-02")
		data = append(data, d)
		totalLiters += d.Liters
	}

	avgDaily := float32(0.0)
	if len(data) > 0 {
		avgDaily = totalLiters / float32(len(data))
	}

	resp := map[string]interface{}{
		"period":               "last_30_days",
		"data":                 data,
		"total_liters":         totalLiters,
		"average_daily_liters": avgDaily,
	}

	json.NewEncoder(w).Encode(resp)
}

// handleWeekly returns ISO-week totals
func (s *Service) handleWeekly(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	rows, err := s.db.Query(`
		SELECT week_start, week_end, total_liters, COALESCE(water_cost_usd, 0),
		       COALESCE(avg_daily_liters, 0), day_count
		FROM weekly_totals
		ORDER BY week_start DESC
		LIMIT 13
	`)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		s.logger.Printf("ERROR querying weekly data: %v", err)
		return
	}
	defer rows.Close()

	type weekRow struct {
		WeekStart    string  `json:"week_start"`
		WeekEnd      string  `json:"week_end"`
		Liters       float32 `json:"liters"`
		CostUSD      float32 `json:"cost_usd"`
		DailyAverage float32 `json:"daily_average"`
		DayCount     int     `json:"day_count"`
	}
	var data []weekRow
	totalLiters := float32(0)
	for rows.Next() {
		var row weekRow
		var start, end time.Time
		if err := rows.Scan(&start, &end, &row.Liters, &row.CostUSD, &row.DailyAverage, &row.DayCount); err != nil {
			s.logger.Printf("ERROR scanning weekly row: %v", err)
			continue
		}
		row.WeekStart = start.Format("2006-01-02")
		row.WeekEnd = end.Format("2006-01-02")
		data = append(data, row)
		totalLiters += row.Liters
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"period":       "last_13_weeks",
		"data":         data,
		"total_liters": totalLiters,
	})
}

// handleMonthly returns calendar-month totals
func (s *Service) handleMonthly(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	rows, err := s.db.Query(`
		SELECT year_month, month_start, month_end, total_liters, COALESCE(water_cost_usd, 0),
		       COALESCE(avg_daily_liters, 0), day_count
		FROM monthly_totals
		ORDER BY year_month DESC
		LIMIT 12
	`)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		s.logger.Printf("ERROR querying monthly data: %v", err)
		return
	}
	defer rows.Close()

	type monthRow struct {
		YearMonth    string  `json:"year_month"`
		MonthStart   string  `json:"month_start"`
		MonthEnd     string  `json:"month_end"`
		Liters       float32 `json:"liters"`
		CostUSD      float32 `json:"cost_usd"`
		DailyAverage float32 `json:"daily_average"`
		DayCount     int     `json:"day_count"`
	}
	var data []monthRow
	totalLiters := float32(0)
	for rows.Next() {
		var row monthRow
		var yearMonth, start, end time.Time
		if err := rows.Scan(&yearMonth, &start, &end, &row.Liters, &row.CostUSD, &row.DailyAverage, &row.DayCount); err != nil {
			s.logger.Printf("ERROR scanning monthly row: %v", err)
			continue
		}
		row.YearMonth = yearMonth.Format("2006-01")
		row.MonthStart = start.Format("2006-01-02")
		row.MonthEnd = end.Format("2006-01-02")
		data = append(data, row)
		totalLiters += row.Liters
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"period":       "last_12_months",
		"data":         data,
		"total_liters": totalLiters,
	})
}

// handleHealth returns service health status
func (s *Service) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	s.mu.RLock()
	status := s.currentState.Status
	lastAggregated := s.lastAggregated
	lastAggError := s.lastAggError
	s.mu.RUnlock()

	health := map[string]interface{}{
		"status":           status,
		"timestamp":        time.Now().Format(time.RFC3339),
		"service":          s.config.ServiceName,
		"last_aggregated":  lastAggregated.Format(time.RFC3339),
		"aggregation_error": lastAggError,
	}

	json.NewEncoder(w).Encode(health)
}

// Shutdown gracefully stops the service
func (s *Service) Shutdown() {
	s.logger.Println("Shutting down service...")
	if s.client != nil {
		s.client.Disconnect()
	}
	if s.db != nil {
		s.db.Close()
	}
}

func main() {
	configFile := flag.String("config", "config.json", "Configuration file path")
	flag.Parse()

	// Load configuration
	configData, err := os.ReadFile(*configFile)
	if err != nil {
		log.Fatalf("Failed to read config file: %v", err)
	}

	var cfg Config
	if err := json.Unmarshal(configData, &cfg); err != nil {
		log.Fatalf("Failed to parse config file: %v", err)
	}

	// Create service
	svc, err := NewService(&cfg)
	if err != nil {
		log.Fatalf("Failed to create service: %v", err)
	}

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		svc.Shutdown()
		os.Exit(0)
	}()

	// Start service
	if err := svc.Start(); err != nil {
		log.Fatalf("Service failed: %v", err)
	}
}
