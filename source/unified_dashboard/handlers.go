package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"
)

// Handlers holds application state
type Handlers struct {
	agg *Aggregator
}

// NewHandlers creates a new handlers instance
func NewHandlers(agg *Aggregator) *Handlers {
	return &Handlers{
		agg: agg,
	}
}

// healthCheck returns the service health status
func (h *Handlers) healthCheck(w http.ResponseWriter, r *http.Request) {
	resp := HealthCheckResponse{
		Status:    "ok",
		Timestamp: time.Now().UTC(),
		Database:  "ok",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// listMachines returns all machines with current status
func (h *Handlers) listMachines(w http.ResponseWriter, r *http.Request) {
	resp := MachineListResponse{
		Machines: []MachineStatus{},
	}

	for _, machine := range Config.Machines {
		status := MachineStatus{
			Machine:     machine,
			Status:      "OFFLINE",
			LastUpdated: time.Now().UTC().Format(time.RFC3339),
		}

		// Try to get dashboard data to populate status
		if dashboard, err := h.agg.GetMachineDashboard(&machine); err == nil && dashboard != nil {
			status.Status = dashboard.Status
			status.CurrentRate = dashboard.Rate
			status.RateLabel = machine.Unit
		}

		resp.Machines = append(resp.Machines, status)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}

// getMachineDashboard returns real-time dashboard data for a machine
func (h *Handlers) getMachineDashboard(w http.ResponseWriter, r *http.Request) {
	machineID := r.PathValue("id")
	machine := GetMachine(machineID)
	if machine == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "machine not found"})
		return
	}

	dashboard, err := h.agg.GetMachineDashboard(machine)
	if err != nil {
		log.Printf("Error getting dashboard for %s: %v", machineID, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(dashboard)
}

// getMachineReporting returns one shift's summary and stops: the shift given
// by ?date=YYYY-MM-DD&shift=DAY|NIGHT, or the current shift without them.
func (h *Handlers) getMachineReporting(w http.ResponseWriter, r *http.Request) {
	machineID := r.PathValue("id")

	machine := GetMachine(machineID)
	if machine == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "machine not found"})
		return
	}

	query := r.URL.Query()
	shift, err := parseShift(query.Get("date"), query.Get("shift"), time.Now(), plantLocation())
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	reporting, err := h.agg.GetMachineReporting(machine, shift)
	if err != nil {
		log.Printf("Error getting reporting for %s: %v", machineID, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(reporting)
}

// getMachineAnalytics returns MTBF, OEE, and fault trends
func (h *Handlers) getMachineAnalytics(w http.ResponseWriter, r *http.Request) {
	machineID := r.PathValue("id")
	daysStr := r.URL.Query().Get("days")
	days := 30
	if d, err := strconv.Atoi(daysStr); err == nil && d > 0 && d <= 365 {
		days = d
	}

	machine := GetMachine(machineID)
	if machine == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "machine not found"})
		return
	}

	analytics, err := h.agg.GetMachineAnalytics(machine, days)
	if err != nil {
		log.Printf("Error getting analytics for %s: %v", machineID, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(analytics)
}

// getMachineMaintenance returns maintenance data and equipment health
func (h *Handlers) getMachineMaintenance(w http.ResponseWriter, r *http.Request) {
	machineID := r.PathValue("id")

	machine := GetMachine(machineID)
	if machine == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "machine not found"})
		return
	}

	maintenance, err := h.agg.GetMaintenance(machine)
	if err != nil {
		log.Printf("Error getting maintenance for %s: %v", machineID, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(maintenance)
}

// getConfig returns the current configuration (for debugging)
func (h *Handlers) getConfig(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(Config)
}

// getWaterUtilities returns a read-only snapshot of the MN02 water tags.
func (h *Handlers) getWaterUtilities(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	reading := waterTags.snapshot()
	reading.Lines = mixingLines()
	json.NewEncoder(w).Encode(reading)
}

// RegisterHandlers registers all HTTP handlers
func (h *Handlers) RegisterHandlers() *http.ServeMux {
	mux := http.NewServeMux()

	// API endpoints
	mux.HandleFunc("GET /api/health", h.healthCheck)
	mux.HandleFunc("GET /api/machines", h.listMachines)
	mux.HandleFunc("GET /api/machines/{id}/dashboard", h.getMachineDashboard)
	mux.HandleFunc("GET /api/machines/{id}/reporting", h.getMachineReporting)
	mux.HandleFunc("GET /api/machines/{id}/analytics", h.getMachineAnalytics)
	mux.HandleFunc("GET /api/machines/{id}/maintenance", h.getMachineMaintenance)
	mux.HandleFunc("GET /api/config", h.getConfig)
	mux.HandleFunc("GET /api/utilities/water", h.getWaterUtilities)

	// Static files (web UI)
	fs := http.FileServer(http.Dir("web"))
	mux.Handle("GET /", fs)

	return mux
}
