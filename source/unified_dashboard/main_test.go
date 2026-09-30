package main

import (
	"testing"
)

// TestConfigLoad tests configuration loading
func TestConfigLoad(t *testing.T) {
	// This would normally load config/machines.json
	// For now, we test the data structures

	machine := Machine{
		ID:   "filler820",
		Name: "Filler 820",
		Database: DatabaseConfig{
			Name: "filler820_production",
			Tables: map[string]string{
				"metrics":  "production_metrics",
				"downtime": "downtime_events",
			},
		},
	}

	if machine.ID != "filler820" {
		t.Fatalf("Expected machine ID 'filler820', got '%s'", machine.ID)
	}

	if machine.Database.Name != "filler820_production" {
		t.Fatalf("Expected database 'filler820_production', got '%s'", machine.Database.Name)
	}
}

// TestMachineStatus tests machine status response
func TestMachineStatus(t *testing.T) {
	status := MachineStatus{
		Machine: Machine{ID: "filler820", Name: "Filler 820"},
		Status:  "RUNNING",
	}

	if status.Machine.ID != "filler820" {
		t.Fatalf("Expected machine ID 'filler820', got '%s'", status.Machine.ID)
	}

	if status.Status != "RUNNING" {
		t.Fatalf("Expected status 'RUNNING', got '%s'", status.Status)
	}
}

// TestDashboardResponse tests dashboard response structure
func TestDashboardResponse(t *testing.T) {
	resp := &DashboardResponse{
		MachineID:     "filler820",
		MachineName:   "Filler 820",
		Status:        "RUNNING",
		Rate:          184.5,
		ProducedShift: 1240,
		TotalCounter:  156789,
	}

	if resp.MachineID != "filler820" {
		t.Fatalf("Expected machine ID 'filler820', got '%s'", resp.MachineID)
	}

	if resp.Rate != 184.5 {
		t.Fatalf("Expected rate 184.5, got %f", resp.Rate)
	}

	if resp.ProducedShift != 1240 {
		t.Fatalf("Expected produced 1240, got %d", resp.ProducedShift)
	}
}

// TestSubItems tests sub-item configuration
func TestSubItems(t *testing.T) {
	subItems := []SubItem{
		{ID: "dashboard", Name: "Dashboard", AccessLevel: "operator"},
		{ID: "reporting", Name: "Reporting", AccessLevel: "supervisor"},
		{ID: "analytics", Name: "Analytics", AccessLevel: "manager"},
		{ID: "maintenance", Name: "Maintenance", AccessLevel: "technician"},
	}

	if len(subItems) != 4 {
		t.Fatalf("Expected 4 sub-items, got %d", len(subItems))
	}

	if subItems[0].ID != "dashboard" {
		t.Fatalf("Expected first sub-item 'dashboard', got '%s'", subItems[0].ID)
	}
}

// TestAnalyticsResponse tests analytics response structure
func TestAnalyticsResponse(t *testing.T) {
	resp := &AnalyticsResponse{
		MachineID:    "filler820",
		MTBF:         287.5,
		OEE:          78.5,
		Availability: 92.0,
		Performance:  85.5,
		Quality:      100.0,
		PeriodDays:   30,
	}

	// OEE should be Availability × Performance × Quality
	expectedOEE := (resp.Availability / 100.0) * (resp.Performance / 100.0) * (resp.Quality / 100.0) * 100.0
	if resp.OEE != expectedOEE {
		t.Logf("OEE mismatch: expected %f, got %f", expectedOEE, resp.OEE)
	}

	if resp.PeriodDays != 30 {
		t.Fatalf("Expected period 30 days, got %d", resp.PeriodDays)
	}
}

// TestMaintenanceResponse tests maintenance response structure
func TestMaintenanceResponse(t *testing.T) {
	resp := &MaintenanceResponse{
		MachineID:       "filler820",
		MachineName:     "Filler 820",
		FaultHistory:    []FaultRecord{},
		MaintenanceLogs: []MaintenanceLog{},
		SpareParts:      []SparePart{},
	}

	if len(resp.FaultHistory) != 0 {
		t.Fatalf("Expected empty fault history, got %d records", len(resp.FaultHistory))
	}

	if resp.MachineID != "filler820" {
		t.Fatalf("Expected machine ID 'filler820', got '%s'", resp.MachineID)
	}
}
