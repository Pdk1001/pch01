package main

import (
	"encoding/json"
	"testing"
	"time"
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

func TestHandleNATSMessageAcceptsSingleMachineTopic(t *testing.T) {
	// Filler and HMPS publishers send no machine field.
	aggregator := NewAggregator("")
	payload, err := json.Marshal(map[string]interface{}{
		"topic": "plc.Filler820",
		"tags":  map[string]interface{}{},
	})
	if err != nil {
		t.Fatalf("Failed to marshal test payload: %v", err)
	}

	aggregator.handleNATSMessage("filler820", payload)
	if aggregator.getNATSMetrics("filler820") == nil {
		t.Fatal("Expected payload without a machine field to be accepted")
	}
}

func TestHandleNATSMessageMatchesMachineCaseInsensitively(t *testing.T) {
	aggregator := NewAggregator("")
	payload, err := json.Marshal(map[string]interface{}{
		"machine": "VP1",
		"tags":    map[string]interface{}{},
	})
	if err != nil {
		t.Fatalf("Failed to marshal test payload: %v", err)
	}

	aggregator.handleNATSMessage("vp1", payload)
	if aggregator.getNATSMetrics("vp1") == nil {
		t.Fatal("Expected VP1 payload to be accepted for vp1")
	}
}

func natsTags(values map[string]interface{}) map[string]interface{} {
	tags := map[string]interface{}{}
	for name, value := range values {
		tags[name] = map[string]interface{}{"value": value}
	}
	return tags
}

func TestFillerStatus(t *testing.T) {
	cases := []struct {
		name string
		tags map[string]interface{}
		want string
	}{
		{"running", map[string]interface{}{"SEQ_RUN": true, "SEQ_FLT_GEN": true}, "RUNNING"},
		{"held", map[string]interface{}{"SEQ_HELD": true}, "HELD"},
		// Filler 820 on 2026-12-08: ready with a latched general fault.
		{"faulted in ready", map[string]interface{}{"SEQ_READY": true, "SEQ_FLT_GEN": true}, "FAULT"},
		{"stopped", map[string]interface{}{"SEQ_STOPPED": true}, "STOPPED"},
		{"ready", map[string]interface{}{"SEQ_READY": true}, "READY"},
		{"nothing set", map[string]interface{}{"SEQ_RUN": false}, "UNKNOWN"},
	}
	for _, c := range cases {
		if got := fillerStatus(natsTags(c.tags)); got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got, c.want)
		}
	}
}

func TestExtractHMPSMetricsDayShift(t *testing.T) {
	// Values from the HMPS.L5K export of 2026-12-08 11:33.
	tags := natsTags(map[string]interface{}{
		"HMPS_MACHINE_STATE":      1.0,
		"HMPS_CURRENT_SHIFT":      1.0,
		"HMPS_CURRENT_CASE_RATE":  355.31,
		"HMPS_DS_CASES_PACKED":    1326.0,
		"HMPS_NS_CASES_PACKED":    0.0,
		"HMPS_TOTAL_CASE_COUNTER": 1346075.0,
		"HMPS_DS_RUNNING_TIME":    13435.0,
		"HMPS_DS_DOWN_TIME":       1460.0,
		"HMPS_DS_IDLE_TIME":       885.0,
	})
	resp := extractHMPSMetrics(tags, &DashboardResponse{}, map[string]interface{}{})

	if resp.Status != "RUNNING" || resp.ProducedShift != 1326 || resp.TotalCounter != 1346075 {
		t.Fatalf("unexpected status/counts: %+v", resp)
	}
	if resp.Runtime != 223 || resp.Downtime != 24 {
		t.Fatalf("expected 223 min running and 24 min down, got %d and %d", resp.Runtime, resp.Downtime)
	}
	if resp.Efficiency < 85.1 || resp.Efficiency > 85.2 {
		t.Fatalf("expected efficiency about 85.1%%, got %.2f", resp.Efficiency)
	}
	if !resp.ShiftDataAvailable {
		t.Fatal("expected shift data to be available when the shift time tags are present")
	}
}

func TestExtractHMPSMetricsWithoutShiftTags(t *testing.T) {
	tags := natsTags(map[string]interface{}{"HMPS_MACHINE_STATE": 1.0})
	resp := extractHMPSMetrics(tags, &DashboardResponse{}, map[string]interface{}{})
	if resp.ShiftDataAvailable {
		t.Fatal("expected no shift data without the shift time tags")
	}
}

func TestFillerNATSResponseHasNoShiftDataBeforeEnrichment(t *testing.T) {
	// CAN_PRODUCTION_COUNT is a lifetime count, so a filler message on its own
	// must not be presented as this shift's production.
	aggregator := NewAggregator("")
	payload, err := json.Marshal(map[string]interface{}{
		"tags": natsTags(map[string]interface{}{"SEQ_RUN": true, "CAN_PRODUCTION_COUNT": 170270.0}),
	})
	if err != nil {
		t.Fatalf("Failed to marshal test payload: %v", err)
	}
	aggregator.handleNATSMessage("filler_rebuilt", payload)
	resp := aggregator.extractMetricsFromNATS("filler_rebuilt", &Machine{ID: "filler_rebuilt"})
	if resp == nil || resp.ShiftDataAvailable {
		t.Fatalf("expected a live response without shift data, got %+v", resp)
	}
}

func TestExtractHMPSMetricsNightShiftAndFallbackState(t *testing.T) {
	tags := natsTags(map[string]interface{}{
		"CYCLE_RUNNING":        true,
		"PRODUCTION_RUNNING":   false,
		"HMPS_CURRENT_SHIFT":   2.0,
		"HMPS_DS_CASES_PACKED": 999.0,
		"HMPS_NS_CASES_PACKED": 42.0,
	})
	resp := extractHMPSMetrics(tags, &DashboardResponse{}, map[string]interface{}{})
	if resp.Status != "IDLE" {
		t.Fatalf("expected IDLE without HMPS_MACHINE_STATE, got %s", resp.Status)
	}
	if resp.ProducedShift != 42 {
		t.Fatalf("expected night shift cases 42, got %d", resp.ProducedShift)
	}
}

func TestGetNATSMetricsIgnoresOldMessage(t *testing.T) {
	aggregator := NewAggregator("")
	payload, err := json.Marshal(map[string]interface{}{"tags": map[string]interface{}{}})
	if err != nil {
		t.Fatalf("Failed to marshal test payload: %v", err)
	}

	aggregator.handleNATSMessage("filler820", payload)
	aggregator.natsSeen["filler820"] = time.Now().Add(-natsLiveWindow - time.Second)
	if aggregator.getNATSMetrics("filler820") != nil {
		t.Fatal("Expected a message older than the live window to be ignored")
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

// TestCurrentPlantShift checks the 07:00 / 19:00 plant shift boundaries.
func TestCurrentPlantShift(t *testing.T) {
	loc := time.FixedZone("SAST", 2*60*60)
	cases := []struct {
		now       time.Time
		wantType  string
		wantStart time.Time
	}{
		{time.Date(2026, 12, 17, 6, 59, 0, 0, loc), "NIGHT", time.Date(2026, 12, 16, 19, 0, 0, 0, loc)},
		{time.Date(2026, 12, 17, 7, 0, 0, 0, loc), "DAY", time.Date(2026, 12, 17, 7, 0, 0, 0, loc)},
		{time.Date(2026, 12, 17, 18, 59, 0, 0, loc), "DAY", time.Date(2026, 12, 17, 7, 0, 0, 0, loc)},
		{time.Date(2026, 12, 17, 23, 30, 0, 0, loc), "NIGHT", time.Date(2026, 12, 17, 19, 0, 0, 0, loc)},
		// 04:30 UTC is 06:30 SAST: still the night shift.
		{time.Date(2026, 12, 17, 4, 30, 0, 0, time.UTC), "NIGHT", time.Date(2026, 12, 16, 19, 0, 0, 0, loc)},
	}
	for _, c := range cases {
		gotType, gotStart := currentPlantShift(c.now, loc)
		if gotType != c.wantType || !gotStart.Equal(c.wantStart) {
			t.Errorf("currentPlantShift(%v) = %s %v, want %s %v", c.now, gotType, gotStart, c.wantType, c.wantStart)
		}
	}
}

// TestPeriodTotals checks that availability and MTBF are null without data
// and computed from recorded time when there is some.
func TestPeriodTotals(t *testing.T) {
	if (periodTotals{}).availability() != nil || (periodTotals{}).mtbfHours() != nil {
		t.Fatal("empty period must give null availability and MTBF")
	}
	noStops := periodTotals{runningSeconds: 3600, ok: true}
	if noStops.mtbfHours() != nil {
		t.Fatal("a period without stops must give null MTBF")
	}
	p := periodTotals{runningSeconds: 9 * 3600, downSeconds: 3600, stops: 3, ok: true}
	if a := p.availability(); a == nil || *a != 90 {
		t.Fatalf("availability = %v, want 90", a)
	}
	if m := p.mtbfHours(); m == nil || *m != 3 {
		t.Fatalf("MTBF = %v, want 3 hours", m)
	}
}

func TestMTBFTrend(t *testing.T) {
	f := func(v float64) *float64 { return &v }
	cases := []struct {
		cur, prev *float64
		want      string
	}{
		{nil, f(2), ""},
		{f(2), nil, ""},
		{f(2.5), f(2), "↑ improving"},
		{f(1.5), f(2), "↓ declining"},
		{f(2.1), f(2), "→ stable"},
	}
	for _, c := range cases {
		if got := mtbfTrend(c.cur, c.prev); got != c.want {
			t.Errorf("mtbfTrend = %q, want %q", got, c.want)
		}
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

func TestPerHour(t *testing.T) {
	// 21,929 pouches in 5 h 20 min of running is about 4,112 pouches/hr,
	// the live VP rate's scale; the old fallback reported ~68.5 (per minute).
	if got := perHour(21929, 5*3600+20*60); got < 4111 || got > 4112 {
		t.Fatalf("perHour = %.1f, want ~4111.7", got)
	}
	if got := perHour(100, 0); got != 0 {
		t.Fatalf("perHour without running time = %v, want 0", got)
	}
	if got := perHour(0, 3600); got != 0 {
		t.Fatalf("perHour without count = %v, want 0", got)
	}
}

func TestTagLabel(t *testing.T) {
	formats := map[string]string{"0": "265x165x60 High", "1": "220x165x60 High"}
	tags := map[string]interface{}{
		// Publishers send {value, quality}; getTagValue reads that form.
		"HMPS_CURRENT_PRODUCT": map[string]interface{}{"value": float64(1), "quality": "Good"},
		"RECIPE_INDICATOR":     map[string]interface{}{"value": float64(4), "quality": "Good"},
	}
	if got := tagLabel(tags, "HMPS_CURRENT_PRODUCT", formats, "Recipe"); got != "220x165x60 High" {
		t.Fatalf("carton format = %q, want 220x165x60 High", got)
	}
	if got := tagLabel(tags, "RECIPE_INDICATOR", map[string]string{"1": "Jelly"}, "Product"); got != "Product 4" {
		t.Fatalf("unnamed product = %q, want Product 4", got)
	}
	if got := tagLabel(tags, "MISSING", formats, "Recipe"); got != "" {
		t.Fatalf("missing tag = %q, want empty", got)
	}
}

func TestProductionDayStart(t *testing.T) {
	loc := time.FixedZone("SAST", 2*60*60)
	cases := []struct{ now, want time.Time }{
		{time.Date(2026, 12, 17, 15, 30, 0, 0, loc), time.Date(2026, 12, 17, 7, 0, 0, 0, loc)},
		{time.Date(2026, 12, 18, 3, 0, 0, 0, loc), time.Date(2026, 12, 17, 7, 0, 0, 0, loc)},
		{time.Date(2026, 12, 17, 7, 0, 0, 0, loc), time.Date(2026, 12, 17, 7, 0, 0, 0, loc)},
		{time.Date(2027, 1, 1, 6, 59, 0, 0, loc), time.Date(2026, 12, 31, 7, 0, 0, 0, loc)},
	}
	for _, c := range cases {
		if got := productionDayStart(c.now, loc); !got.Equal(c.want) {
			t.Errorf("productionDayStart(%s) = %s, want %s", c.now, got, c.want)
		}
	}
}

func TestParseShift(t *testing.T) {
	loc := time.FixedZone("SAST", 2*60*60)
	now := time.Date(2026, 12, 18, 7, 30, 0, 0, loc)
	at := func(d, h int) time.Time { return time.Date(2026, 12, d, h, 0, 0, 0, loc) }
	cases := []struct {
		date, shift string
		wantType    string
		wantStart   time.Time
	}{
		{"", "", "DAY", at(18, 7)},
		{"2026-12-17", "night", "NIGHT", at(17, 19)},
		{"2026-12-17", "DAY", "DAY", at(17, 7)},
		{"2026-12-18", "DAY", "DAY", at(18, 7)},
	}
	for _, c := range cases {
		got, err := parseShift(c.date, c.shift, now, loc)
		if err != nil {
			t.Fatalf("parseShift(%q, %q): %v", c.date, c.shift, err)
		}
		if got.Type != c.wantType || !got.Start.Equal(c.wantStart) || !got.End.Equal(c.wantStart.Add(12*time.Hour)) {
			t.Errorf("parseShift(%q, %q) = %+v, want %s from %s", c.date, c.shift, got, c.wantType, c.wantStart)
		}
	}
	if got, _ := parseShift("2026-12-17", "NIGHT", now, loc); got.Date(loc) != "2026-12-17" {
		t.Errorf("night shift date = %s, want the date it starts on", got.Date(loc))
	}
	for _, bad := range [][2]string{
		{"2026-12-18", "NIGHT"}, // not started yet
		{"2026-12-19", "DAY"},
		{"18/12/2026", "DAY"},
		{"2026-12-17", ""},
		{"", "DAY"},
		{"2026-12-17", "EVENING"},
	} {
		if _, err := parseShift(bad[0], bad[1], now, loc); err == nil {
			t.Errorf("parseShift(%q, %q) succeeded, want an error", bad[0], bad[1])
		}
	}
}

func TestPeriodTotalsPlus(t *testing.T) {
	none := periodTotals{}
	live := periodTotals{runningSeconds: 7200, downSeconds: 1800, stops: 4, ok: true}
	sum := none.plus(live)
	if !sum.ok || sum.stops != 4 || sum.runningSeconds != 7200 {
		t.Fatalf("plus = %+v, want the live totals", sum)
	}
	if a := sum.availability(); a == nil || *a != 80 {
		t.Fatalf("availability = %v, want 80", a)
	}
	if m := sum.mtbfHours(); m == nil || *m != 0.5 {
		t.Fatalf("mtbf = %v, want 0.5", m)
	}
}
