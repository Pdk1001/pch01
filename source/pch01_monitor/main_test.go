package main

import (
	"testing"
	"time"
)

// Sample tags mirror the real plc.PCH01 payload captured 2026-09-15 (day shift, Shift_Day=2).
func sampleTags() map[string]interface{} {
	return map[string]interface{}{
		"Shift_Day":          float64(2),
		"Morning_Shift_Flag": true,
		"VP1_Running":        false,
		"VP1_Stopped":        true,
		"VP2_Running":        false,
		"VP2_Stopped":        true,
		// VP1 day shift, index 2 (arrays, ms)
		"VP1_DS_Running_Time[2]":      float64(2524338),
		"VP1_DS_Stopped_Time[2]":      float64(900796),
		"VP1_DS_Total_Pouch_Count[2]": float64(1564),
		// VP2 day shift uses TIMER .ACC (ms) + array for pouches
		"VP2_DS_Running_Timer.ACC":    float64(2790369),
		"VP2_DS_Stopped_Timer.ACC":    float64(633097),
		"VP2_DS_Total_Pouch_Count[2]": float64(3433),
	}
}

func TestDecodeSnapshotDayShift(t *testing.T) {
	msg := &NATSMessage{
		PLC:       "PCH01",
		Timestamp: time.Date(2026, 9, 15, 8, 0, 0, 0, time.UTC),
		Tags:      sampleTags(),
	}
	snap := decodeSnapshot(msg, []string{"VP1", "VP2"})

	if snap.ShiftDay != 2 {
		t.Errorf("ShiftDay = %d, want 2", snap.ShiftDay)
	}
	if !snap.DayShift {
		t.Errorf("DayShift = false, want true (Morning_Shift_Flag)")
	}

	vp1 := snap.Machines["VP1"]
	if vp1.Stopped != true || vp1.Running != false {
		t.Errorf("VP1 state wrong: running=%v stopped=%v", vp1.Running, vp1.Stopped)
	}
	if vp1.RuntimeS != 2524 { // 2524338 ms / 1000
		t.Errorf("VP1 RuntimeS = %d, want 2524 (array/1000)", vp1.RuntimeS)
	}
	if vp1.DowntimeS != 900 { // 900796 ms / 1000
		t.Errorf("VP1 DowntimeS = %d, want 900", vp1.DowntimeS)
	}
	if vp1.Pouches != 1564 {
		t.Errorf("VP1 Pouches = %d, want 1564", vp1.Pouches)
	}

	vp2 := snap.Machines["VP2"]
	if vp2.RuntimeS != 2790 { // VP2 uses timer .ACC, 2790369/1000
		t.Errorf("VP2 RuntimeS = %d, want 2790 (timer .ACC/1000)", vp2.RuntimeS)
	}
	if vp2.DowntimeS != 633 { // 633097/1000
		t.Errorf("VP2 DowntimeS = %d, want 633", vp2.DowntimeS)
	}
	if vp2.Pouches != 3433 {
		t.Errorf("VP2 Pouches = %d, want 3433", vp2.Pouches)
	}
}

func TestDecodeCurrentPublisherPayload(t *testing.T) {
	msg := &NATSMessage{
		Machine:   "vp1",
		Timestamp: time.Date(2026, 10, 12, 12, 0, 0, 0, time.FixedZone("SAST", 2*60*60)),
		Tags: map[string]interface{}{
			"VP1_Running":          map[string]interface{}{"value": true},
			"VP1_Stopped":          map[string]interface{}{"value": false},
			"VP1_Production_Count": map[string]interface{}{"value": float64(1200)},
			"VP1_DS_Running_Timer": map[string]interface{}{"value": float64(7200000)},
			"VP1_DS_Stopped_Timer": map[string]interface{}{"value": float64(1800000)},
		},
	}

	snap := decodeSnapshot(msg, []string{"VP1"})
	vp1 := snap.Machines["VP1"]
	if !vp1.Running || vp1.Stopped {
		t.Fatalf("current VP1 status decoded incorrectly: running=%v stopped=%v", vp1.Running, vp1.Stopped)
	}
	if vp1.Pouches != 1200 || vp1.RuntimeS != 7200 || vp1.DowntimeS != 1800 {
		t.Fatalf("current VP1 payload decoded incorrectly: %+v", vp1)
	}
}

func TestDecodeSnapshotNightShift(t *testing.T) {
	tags := sampleTags()
	tags["Morning_Shift_Flag"] = false // night shift
	tags["VP1_NS_Running_Time[2]"] = float64(5000000)
	tags["VP1_NS_Total_Pouch_Count[2]"] = float64(999)
	msg := &NATSMessage{PLC: "PCH01", Timestamp: time.Now(), Tags: tags}
	snap := decodeSnapshot(msg, []string{"VP1", "VP2"})
	if snap.DayShift {
		t.Errorf("DayShift = true, want false")
	}
	if got := snap.Machines["VP1"].RuntimeS; got != 5000 {
		t.Errorf("VP1 NS RuntimeS = %d, want 5000", got)
	}
	if got := snap.Machines["VP1"].Pouches; got != 999 {
		t.Errorf("VP1 NS Pouches = %d, want 999", got)
	}
}

func TestStatusText(t *testing.T) {
	if s := statusText(true, false); s != "Running" {
		t.Errorf("got %s", s)
	}
	if s := statusText(false, true); s != "Stopped" {
		t.Errorf("got %s", s)
	}
	if s := statusText(true, true); s != "Error" {
		t.Errorf("got %s", s)
	}
	if s := statusText(false, false); s != "Unknown" {
		t.Errorf("got %s", s)
	}
}

func TestShiftFor(t *testing.T) {
	loc := time.UTC
	// 08:00 → DAY starting 07:00
	st, start := shiftFor(time.Date(2026, 9, 15, 8, 0, 0, 0, loc), 7, 19)
	if st != ShiftDay || start.Hour() != 7 {
		t.Errorf("08:00 -> %v %v, want DAY 07:00", st, start)
	}
	// 20:00 → NIGHT starting 19:00 same day
	st, start = shiftFor(time.Date(2026, 9, 15, 20, 0, 0, 0, loc), 7, 19)
	if st != ShiftNight || start.Hour() != 19 || start.Day() != 15 {
		t.Errorf("20:00 -> %v %v, want NIGHT 19:00 day15", st, start)
	}
	// 02:00 → NIGHT starting 19:00 PREVIOUS day
	st, start = shiftFor(time.Date(2026, 9, 15, 2, 0, 0, 0, loc), 7, 19)
	if st != ShiftNight || start.Hour() != 19 || start.Day() != 14 {
		t.Errorf("02:00 -> %v %v, want NIGHT 19:00 day14", st, start)
	}
}
