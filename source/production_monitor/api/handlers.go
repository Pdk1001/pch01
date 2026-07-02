package api

import (
	"encoding/json"
	"log"
	"net/http"
	"production_monitor/database"
	"strconv"
)

// Server represents the API server
type Server struct {
	db *database.DB
}

// NewServer creates a new API server
func NewServer(db *database.DB) *Server {
	return &Server{db: db}
}

// RegisterRoutes registers all API routes
func (s *Server) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/production/current", s.handleGetCurrent)
	mux.HandleFunc("/api/production/snapshots", s.handleGetSnapshots)
	mux.HandleFunc("/api/production/days", s.handleGetDays)
	mux.HandleFunc("/api/health", s.handleHealth)
}

// handleGetCurrent returns the most recent production snapshot
func (s *Server) handleGetCurrent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	current, err := s.db.GetCurrentProduction()
	if err != nil {
		log.Printf("API Error: Failed to get current production: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if current == nil {
		http.Error(w, "No production data available", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(current)
}

// handleGetSnapshots returns recent production snapshots
func (s *Server) handleGetSnapshots(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse hours parameter (default: 24)
	hoursStr := r.URL.Query().Get("hours")
	hours := 24 // default
	if hoursStr != "" {
		if h, err := strconv.Atoi(hoursStr); err == nil && h > 0 {
			hours = h
		}
	}

	// Limit maximum hours to prevent excessive queries
	if hours > 168 { // 7 days max
		hours = 168
	}

	snapshots, err := s.db.GetRecentSnapshots(hours)
	if err != nil {
		log.Printf("API Error: Failed to get snapshots: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if snapshots == nil {
		snapshots = []*database.CurrentProduction{} // Return empty array instead of null
	}

	response := map[string]interface{}{
		"hours":     hours,
		"count":     len(snapshots),
		"snapshots": snapshots,
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(response)
}

// handleGetDays returns recent daily production reports
func (s *Server) handleGetDays(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse limit parameter (default: 30)
	limitStr := r.URL.Query().Get("limit")
	limit := 30 // default
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	// Limit maximum to prevent excessive queries
	if limit > 365 { // 1 year max
		limit = 365
	}

	days, err := s.db.GetRecentProductionDays(limit)
	if err != nil {
		log.Printf("API Error: Failed to get production days: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if days == nil {
		days = []*database.ProductionDay{} // Return empty array instead of null
	}

	response := map[string]interface{}{
		"limit": limit,
		"count": len(days),
		"days":  days,
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(response)
}

// handleHealth returns API health status
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Check database connectivity
	shiftDay, err := s.db.GetLatestShiftDayIndex()
	if err != nil {
		http.Error(w, "Database unavailable", http.StatusServiceUnavailable)
		return
	}

	status := map[string]interface{}{
		"status":          "ok",
		"service":         "production_monitor",
		"version":         "2.0",
		"database":        "connected",
		"latest_shift_day": shiftDay,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}
