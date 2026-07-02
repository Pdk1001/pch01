package api

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"downtime_tracker/database"
	"downtime_tracker/models"

	"github.com/gorilla/mux"
)

// APIServer handles HTTP requests for the downtime tracker
type APIServer struct {
	db     *database.Database
	router *mux.Router
	server *http.Server
}

// NewAPIServer creates a new API server instance
func NewAPIServer(db *database.Database, port int) *APIServer {
	api := &APIServer{
		db:     db,
		router: mux.NewRouter(),
	}

	// Configure routes
	api.setupRoutes()

	// Configure HTTP server
	api.server = &http.Server{
		Addr:         ":" + strconv.Itoa(port),
		Handler:      api.router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return api
}

// setupRoutes configures all API endpoints
func (api *APIServer) setupRoutes() {
	// Add CORS middleware
	api.router.Use(corsMiddleware)

	// Downtime endpoints
	api.router.HandleFunc("/api/downtime/active", api.getActiveStoppages).Methods("GET", "OPTIONS")
	api.router.HandleFunc("/api/downtime/pending", api.getPendingAcknowledgment).Methods("GET", "OPTIONS")
	api.router.HandleFunc("/api/downtime/reasons", api.getDowntimeReasons).Methods("GET", "OPTIONS")
	api.router.HandleFunc("/api/downtime/acknowledge", api.acknowledgeStoppage).Methods("POST", "OPTIONS")
	api.router.HandleFunc("/api/downtime/recent", api.getRecentDowntime).Methods("GET", "OPTIONS")
	api.router.HandleFunc("/api/downtime/summary/shift", api.getShiftSummary).Methods("GET", "OPTIONS")

	api.router.HandleFunc("/api/downtime/events", api.getDowntimeEventsByDate).Methods("GET", "OPTIONS")

	// HMPS daily production report endpoints
	api.router.HandleFunc("/api/reports/daily", api.getHMPSReportDaily).Methods("GET", "OPTIONS")
	api.router.HandleFunc("/api/reports/range", api.getHMPSReportsRange).Methods("GET", "OPTIONS")

	// Health check endpoint
	api.router.HandleFunc("/api/health", api.healthCheck).Methods("GET")
}

// Start begins listening for HTTP requests
func (api *APIServer) Start() error {
	log.Printf("Starting API server on port %s...", api.server.Addr)
	return api.server.ListenAndServe()
}

// Stop gracefully shuts down the API server
func (api *APIServer) Stop() error {
	log.Println("Stopping API server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return api.server.Shutdown(ctx)
}

// corsMiddleware adds CORS headers to all responses
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		// Handle preflight OPTIONS request
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// respondJSON sends a JSON response
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}

// respondError sends an error response
func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}

// ===========================
// ENDPOINT HANDLERS
// ===========================

// getActiveStoppages returns equipment that is currently stopped (stoppage_end_time IS NULL).
// This is the correct source for the dashboard badge count.
// GET /api/downtime/active
func (api *APIServer) getActiveStoppages(w http.ResponseWriter, r *http.Request) {
	events, err := api.db.GetActiveStoppages()
	if err != nil {
		log.Printf("Error fetching active stoppages: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to fetch active stoppages")
		return
	}

	// Ensure we return empty array [] instead of null when no events
	if events == nil {
		events = []*models.DowntimeEvent{}
	}

	respondJSON(w, http.StatusOK, events)
}

// getPendingAcknowledgment returns stoppages that ended without an operator reason.
// These are closed events that lasted >= 10 minutes but were never acknowledged via HMI.
// GET /api/downtime/pending
func (api *APIServer) getPendingAcknowledgment(w http.ResponseWriter, r *http.Request) {
	const hmiThresholdSeconds = 600 // 10 minutes
	events, err := api.db.GetPendingAcknowledgment(hmiThresholdSeconds)
	if err != nil {
		log.Printf("Error fetching pending acknowledgments: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to fetch pending acknowledgments")
		return
	}

	if events == nil {
		events = []*models.DowntimeEvent{}
	}

	respondJSON(w, http.StatusOK, events)
}

// getDowntimeReasons returns all available downtime reasons organized by category
// GET /api/downtime/reasons
func (api *APIServer) getDowntimeReasons(w http.ResponseWriter, r *http.Request) {
	reasonsByCategory, err := api.db.GetAllReasons()
	if err != nil {
		log.Printf("Error fetching downtime reasons: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to fetch reasons")
		return
	}

	respondJSON(w, http.StatusOK, reasonsByCategory)
}

// acknowledgeStoppage allows an operator to provide a reason for a stoppage
// POST /api/downtime/acknowledge
func (api *APIServer) acknowledgeStoppage(w http.ResponseWriter, r *http.Request) {
	var ack models.ReasonAcknowledgment

	// Parse request body
	if err := json.NewDecoder(r.Body).Decode(&ack); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate required fields
	if ack.EventID == 0 {
		respondError(w, http.StatusBadRequest, "event_id is required")
		return
	}
	if ack.ReasonCategory == "" || ack.ReasonDetail == "" {
		respondError(w, http.StatusBadRequest, "reason_category and reason_detail are required")
		return
	}
	if ack.OperatorName == "" {
		respondError(w, http.StatusBadRequest, "operator_name is required")
		return
	}

	// Update the database
	err := api.db.AcknowledgeDowntimeEvent(&ack)

	if err != nil {
		log.Printf("Error acknowledging downtime event %d: %v", ack.EventID, err)
		respondError(w, http.StatusInternalServerError, "Failed to acknowledge event")
		return
	}

	log.Printf("✅ Downtime event #%d acknowledged by %s: %s - %s",
		ack.EventID, ack.OperatorName, ack.ReasonCategory, ack.ReasonDetail)

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":  true,
		"event_id": ack.EventID,
		"message":  "Stoppage reason recorded successfully",
	})
}

// getRecentDowntime returns recent downtime history with optional filters
// GET /api/downtime/recent?hours=24&equipment=VP1&status=all
func (api *APIServer) getRecentDowntime(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	hoursStr := r.URL.Query().Get("hours")
	hours := 24 // default to last 24 hours
	if hoursStr != "" {
		if h, err := strconv.Atoi(hoursStr); err == nil && h > 0 {
			hours = h
		}
	}

	equipment := r.URL.Query().Get("equipment") // optional: "VP1", "VP2", or empty for all

	// Get recent downtime
	events, err := api.db.GetRecentDowntime(hours, equipment)
	if err != nil {
		log.Printf("Error fetching recent downtime: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to fetch recent downtime")
		return
	}

	// Ensure we return empty array [] instead of null when no events
	if events == nil {
		events = []*models.DowntimeEvent{}
	}

	respondJSON(w, http.StatusOK, events)
}

// getShiftSummary returns downtime statistics for the current shift
// GET /api/downtime/summary/shift
func (api *APIServer) getShiftSummary(w http.ResponseWriter, r *http.Request) {
	// Determine current shift
	now := time.Now()
	shiftDate := now.Format("2006-01-02")

	// If before 7 AM, this is still the previous day's night shift
	if now.Hour() < 7 {
		shiftDate = now.Add(-24 * time.Hour).Format("2006-01-02")
	}

	// Determine shift type (7 AM - 7 PM = Day, else Night)
	shiftType := "Night Shift"
	if now.Hour() >= 7 && now.Hour() < 19 {
		shiftType = "Day Shift"
	}

	// Query database for shift statistics
	summary, err := api.getShiftStatistics(shiftDate, shiftType)
	if err != nil {
		log.Printf("Error fetching shift summary: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to fetch shift summary")
		return
	}

	respondJSON(w, http.StatusOK, summary)
}

// getShiftStatistics calculates downtime statistics for a specific shift
func (api *APIServer) getShiftStatistics(shiftDate, shiftType string) (map[string]interface{}, error) {
	query := `
		SELECT 
			equipment_name,
			COUNT(*) as stoppage_count,
			SUM(COALESCE(duration_seconds, 0)) as total_downtime_seconds,
			AVG(COALESCE(duration_seconds, 0)) as avg_duration_seconds,
			SUM(CASE WHEN acknowledged THEN 1 ELSE 0 END) as acknowledged_count
		FROM downtime_events
		WHERE shift_date = ? AND shift_type = ?
		GROUP BY equipment_name
	`

	rows, err := api.db.DB.Query(api.db.Rebind(query), shiftDate, shiftType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	equipmentStats := make(map[string]interface{})

	for rows.Next() {
		var equipment string
		var stoppageCount, totalDowntime, acknowledgedCount int
		var avgDuration float64

		err = rows.Scan(&equipment, &stoppageCount, &totalDowntime, &avgDuration, &acknowledgedCount)
		if err != nil {
			return nil, err
		}

		equipmentStats[equipment] = map[string]interface{}{
			"stoppage_count":         stoppageCount,
			"total_downtime_seconds": totalDowntime,
			"total_downtime_minutes": totalDowntime / 60,
			"avg_duration_seconds":   avgDuration,
			"acknowledged_count":     acknowledgedCount,
			"unacknowledged_count":   stoppageCount - acknowledgedCount,
			"acknowledgment_rate":    float64(acknowledgedCount) / float64(stoppageCount) * 100,
		}
	}

	return map[string]interface{}{
		"shift_date":      shiftDate,
		"shift_type":      shiftType,
		"equipment_stats": equipmentStats,
		"generated_at":    time.Now().Format(time.RFC3339),
	}, nil
}

// getDowntimeEventsByDate returns downtime events for a specific date
// GET /api/downtime/events?date=YYYY-MM-DD&limit=50
func (api *APIServer) getDowntimeEventsByDate(w http.ResponseWriter, r *http.Request) {
	date := r.URL.Query().Get("date")
	if date == "" {
		respondError(w, http.StatusBadRequest, "date parameter required (YYYY-MM-DD)")
		return
	}

	limitStr := r.URL.Query().Get("limit")
	limit := 50 // default
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	events, err := api.db.GetDowntimeEventsByDate(date, limit)
	if err != nil {
		log.Printf("Error fetching downtime events for date %s: %v", date, err)
		respondError(w, http.StatusInternalServerError, "Failed to fetch downtime events")
		return
	}

	if events == nil {
		events = []*models.DowntimeEvent{}
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"date":         date,
		"total_events": len(events),
		"events":       events,
	})
}

// healthCheck returns the API server health status
// GET /api/health
func (api *APIServer) healthCheck(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"status":  "healthy",
		"service": "downtime_tracker",
		"time":    time.Now().Format(time.RFC3339),
	})
}

// ─── HMPS daily production report handlers ────────────────────────────────────

// getHMPSReportDaily returns the stored production snapshot for a single date.
// GET /api/reports/daily?date=YYYY-MM-DD
func (api *APIServer) getHMPSReportDaily(w http.ResponseWriter, r *http.Request) {
	date := r.URL.Query().Get("date")
	if date == "" {
		respondError(w, http.StatusBadRequest, "date parameter required (YYYY-MM-DD)")
		return
	}

	row, err := api.db.GetHMPSReport(date)
	if err != nil {
		log.Printf("[API] GetHMPSReport error: %v", err)
		respondError(w, http.StatusInternalServerError, "database error")
		return
	}
	if row == nil {
		respondError(w, http.StatusNotFound, "no report found for "+date)
		return
	}

	respondJSON(w, http.StatusOK, hmpsReportToJSON(row))
}

// getHMPSReportsRange returns stored production snapshots between two dates inclusive.
// GET /api/reports/range?start=YYYY-MM-DD&end=YYYY-MM-DD
func (api *APIServer) getHMPSReportsRange(w http.ResponseWriter, r *http.Request) {
	start := r.URL.Query().Get("start")
	end := r.URL.Query().Get("end")
	if start == "" || end == "" {
		respondError(w, http.StatusBadRequest, "start and end parameters required (YYYY-MM-DD)")
		return
	}

	rows, err := api.db.GetHMPSReportsRange(start, end)
	if err != nil {
		log.Printf("[API] GetHMPSReportsRange error: %v", err)
		respondError(w, http.StatusInternalServerError, "database error")
		return
	}

	reports := make([]map[string]interface{}, 0, len(rows))
	for i := range rows {
		reports = append(reports, hmpsReportToJSON(&rows[i]))
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{"reports": reports})
}

// hmpsReportToJSON converts an HMPSReportRow into the JSON shape the analytics JS expects.
func hmpsReportToJSON(r *database.HMPSReportRow) map[string]interface{} {
	dsEff := 0.0
	if tot := r.DSRunningSeconds + r.DSIdleSeconds + r.DSDownSeconds; tot > 0 {
		dsEff = float64(r.DSRunningSeconds) / float64(tot) * 100.0
	}
	nsEff := 0.0
	if tot := r.NSRunningSeconds + r.NSIdleSeconds + r.NSDownSeconds; tot > 0 {
		nsEff = float64(r.NSRunningSeconds) / float64(tot) * 100.0
	}
	totalRun := r.DSRunningSeconds + r.NSRunningSeconds
	totalAll := r.DSRunningSeconds + r.DSIdleSeconds + r.DSDownSeconds +
		r.NSRunningSeconds + r.NSIdleSeconds + r.NSDownSeconds
	totalEff := 0.0
	if totalAll > 0 {
		totalEff = float64(totalRun) / float64(totalAll) * 100.0
	}

	return map[string]interface{}{"date": r.ProductionDate, "production_date": r.ProductionDate,
		"shift_day_index":  r.ShiftDayIndex,
		"recipe_name":      r.RecipeName,
		"recorded_at":      r.RecordedAt,
		"snapshot_trigger": r.SnapshotTrigger,
		"day_shift": map[string]interface{}{
			"cases":              r.DSCases,
			"pouch_infeed":       r.DSPouchInfeed,
			"running_seconds":    r.DSRunningSeconds,
			"idle_seconds":       r.DSIdleSeconds,
			"down_seconds":       r.DSDownSeconds,
			"rate_per_hour":      r.DSRatePerHour,
			"efficiency_percent": dsEff,
		},
		"night_shift": map[string]interface{}{
			"cases":              r.NSCases,
			"pouch_infeed":       r.NSPouchInfeed,
			"running_seconds":    r.NSRunningSeconds,
			"idle_seconds":       r.NSIdleSeconds,
			"down_seconds":       r.NSDownSeconds,
			"rate_per_hour":      r.NSRatePerHour,
			"efficiency_percent": nsEff,
		},
		"total": map[string]interface{}{
			"cases":              r.DSCases + r.NSCases,
			"pouch_infeed":       r.DSPouchInfeed + r.NSPouchInfeed,
			"running_seconds":    totalRun,
			"efficiency_percent": totalEff,
		},
	}
}
