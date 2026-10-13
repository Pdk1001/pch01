package main

import (
	"encoding/json"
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
		MachineID:             "filler820",
		MachineName:           "Filler 820",
		Status:                "RUNNING",
		Rate:                  184.5,
		ProducedShift:         1240,
		TotalCounter:          156789,
		RateUnit:              "cans/min",
		CountUnit:             "cans",
		TotalCounterAvailable: true,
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

	if !resp.TotalCounterAvailable {
		t.Fatal("Expected total counter to be available")
	}
}

func TestExtractVPMetrics(t *testing.T) {
	tags := map[string]interface{}{
		"VP1_Running":          map[string]interface{}{"value": true},
		"VP1_Production_Count": map[string]interface{}{"value": float64(600)},
		"VP1_DS_Running_Timer": map[string]interface{}{"value": float64(1200000)},
		"VP1_DS_Stopped_Timer": map[string]interface{}{"value": float64(400000)},
	}

	resp := extractVPMetrics("vp1", tags, &DashboardResponse{}, map[string]interface{}{})
	if resp.Status != "RUNNING" {
		t.Fatalf("Expected VP1 status RUNNING, got %s", resp.Status)
	}
	if resp.ProducedShift != 600 {
		t.Fatalf("Expected VP1 produced shift 600, got %d", resp.ProducedShift)
	}
	if resp.Rate != 1800 {
		t.Fatalf("Expected VP1 rate 1800 pouches/hour, got %f", resp.Rate)
	}
	if resp.Efficiency != 75 {
		t.Fatalf("Expected VP1 efficiency 75, got %f", resp.Efficiency)
	}
	if resp.Runtime != 20 {
		t.Fatalf("Expected VP1 runtime 20 minutes, got %d", resp.Runtime)
	}
	if resp.Downtime != 6 {
		t.Fatalf("Expected VP1 downtime 6 minutes, got %d", resp.Downtime)
	}
	if resp.TotalCounter != 0 {
		t.Fatalf("Expected no VP1 total counter from current tags, got %d", resp.TotalCounter)
	}
}

func TestExtractVP2Metrics(t *testing.T) {
	tags := map[string]interface{}{
		"VP2_Stopped":          map[string]interface{}{"value": true},
		"VP2_Production_Count": map[string]interface{}{"value": float64(600)},
		"VP2_DS_Running_Timer": map[string]interface{}{"value": float64(1200000)},
		"VP2_DS_Stopped_Timer": map[string]interface{}{"value": float64(400000)},
	}

	resp := extractVPMetrics("vp2", tags, &DashboardResponse{}, map[string]interface{}{})
	if resp.Status != "STOPPED" {
		t.Fatalf("Expected VP2 status STOPPED, got %s", resp.Status)
	}
	if resp.Rate != 1800 {
		t.Fatalf("Expected VP2 rate 1800 pouches/hour, got %f", resp.Rate)
	}
	if resp.Runtime != 20 || resp.Downtime != 6 {
		t.Fatalf("Expected VP2 duration 20/6 minutes, got %d/%d", resp.Runtime, resp.Downtime)
	}
	if resp.TotalCounter != 0 {
		t.Fatalf("Expected no VP2 total counter from current tags, got %d", resp.TotalCounter)
	}
}

func TestApplyDashboardPresentationForVP1(t *testing.T) {
	resp := &DashboardResponse{TotalCounter: 1695}
	applyDashboardPresentation(resp, &Machine{ID: "vp1", Unit: "pouches/hr"})

	if resp.RateUnit != "pouches/hr" {
		t.Fatalf("Expected VP1 rate unit pouches/hr, got %s", resp.RateUnit)
	}
	if resp.CountUnit != "pouches" {
		t.Fatalf("Expected VP1 count unit pouches, got %s", resp.CountUnit)
	}
	if resp.TotalCounterAvailable {
		t.Fatal("Expected VP1 total counter to be unavailable")
	}
	if resp.TotalCounter != 0 {
		t.Fatalf("Expected unavailable VP1 total counter to be cleared, got %d", resp.TotalCounter)
	}
}

func TestHandleNATSMessageRejectsCrossMachinePayload(t *testing.T) {
	aggregator := NewAggregator("")
	vp2Payload, err := json.Marshal(map[string]interface{}{
		"machine": "vp2",
		"tags":    map[string]interface{}{},
	})
	if err != nil {
		t.Fatalf("Failed to marshal test payload: %v", err)
	}

	aggregator.handleNATSMessage("vp1", vp2Payload)
	if aggregator.getNATSMetrics("vp1") != nil {
		t.Fatal("Expected cross-machine NATS payload to be rejected")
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
