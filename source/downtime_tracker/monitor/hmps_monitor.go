package monitor

import (
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"downtime_tracker/database"
	"downtime_tracker/models"
)

// faultEntry holds the mapped metadata for one FAULTS.F[n] bit.
type faultEntry struct {
	TagName      string // e.g. "FAULTS.F[1]"
	Message      string // human-readable alarm text
	Category     string // e.g. "Safety", "Motion and Servo"
	PriorityRank int    // 1 = highest fault priority; 4 = warning (excluded from primary reason)
	Enabled      bool
}

// hmpsCapture tracks the post-stop reason-assignment window for one HMPS equipment instance.
type hmpsCapture struct {
	EventID      int64
	WindowExpiry time.Time
	ReasonLocked bool
}

// handleHMPSMessage is the HMPS-specific NATS message handler.
// It is called instead of the PCH01 path when DowntimeMode == "hmps_auto_reason".
// The PCH01 code path (checkHMIAcknowledgment, processTagValue) is NOT called from here.
func (sm *StoppageMonitor) handleHMPSMessage(plcData PLCData) {
	sm.extractShiftContext(plcData.Tags)

	equipName := sm.config.MachineID
	if equipName == "" {
		equipName = "HMPS"
	}

	cycleStopped := getBoolFromTags(plcData.Tags, "CYCLE_STOPPED")
	now := time.Now()

	sm.mu.RLock()
	state, exists := sm.equipmentState[equipName]
	sm.mu.RUnlock()
	if !exists {
		return
	}

	sm.mu.RLock()
	isFirstUpdate := state.LastUpdateTime.IsZero()
	prevStopped := state.IsStopped
	sm.mu.RUnlock()

	if isFirstUpdate {
		if cycleStopped {
			existing, err := sm.db.GetOpenStoppageForEquipment(equipName)
			if err != nil {
				log.Printf("[HMPS] Error checking existing stoppage on startup: %v", err)
			} else if existing == nil {
				sm.handleHMPSStoppageStart(equipName, state, now, plcData.Tags)
			} else {
				sm.mu.Lock()
				state.IsStopped = true
				state.StoppageStartTime = existing.StoppageStartTime
				state.OpenEventID = existing.ID
				sm.mu.Unlock()
				log.Printf("[HMPS] Restored existing stoppage on startup (event #%d)", existing.ID)
			}
		} else {
			log.Printf("[HMPS] First update: machine running")
		}
	} else {
		if cycleStopped && !prevStopped {
			sm.handleHMPSStoppageStart(equipName, state, now, plcData.Tags)
		} else if !cycleStopped && prevStopped {
			sm.handleHMPSStoppageEnd(equipName, state, now)
		}
	}

	// While in a capture window, try to assign a reason on every message.
	sm.mu.RLock()
	captureState := sm.hmpsCaptureState[equipName]
	sm.mu.RUnlock()
	if captureState != nil && !captureState.ReasonLocked {
		sm.tryLockHMPSReason(equipName, captureState.EventID, plcData.Tags, now)
	}

	sm.mu.Lock()
	state.LastUpdateTime = now
	state.IsStopped = cycleStopped
	sm.mu.Unlock()

	// Save the pre-transition tags before overwriting latestHMPSTags.
	// On the first Day-shift message the PLC has already zeroed its scalar mirrors
	// (HMPS_DS_CASES_PACKED etc.), so the snapshot must read from prevHMPSTags which
	// still holds the completed-day data from the last Night-shift message.
	sm.mu.Lock()
	sm.prevHMPSTags = sm.latestHMPSTags // capture previous before overwriting
	sm.latestHMPSTags = plcData.Tags
	sm.mu.Unlock()

	// Detect Night(2)→Day(1) shift transition and save the production-day snapshot.
	// The scalar mirror tags (HMPS_DS_CASES_PACKED, HMPS_NS_CASES_PACKED, etc.) are
	// still populated in prevHMPSTags (the last Night-shift message). Calendar array
	// tags are not published in the NATS payload so logHMPSCalendarSnapshot is unused.
	currentShiftCode := int(getInt64FromTags(plcData.Tags, "HMPS_CURRENT_SHIFT"))
	if sm.lastHMPSShiftCode == 2 && currentShiftCode == 1 {
		sm.mu.RLock()
		snapshotTags := sm.prevHMPSTags
		sm.mu.RUnlock()
		if snapshotTags == nil {
			log.Printf("[HMPS] Night→Day transition: no pre-transition tags available, skipping daily snapshot")
		} else {
			log.Printf("[HMPS] Night→Day transition detected — saving daily snapshot from pre-transition scalar tags")
			go sm.logHMPSShiftSnapshot(snapshotTags, "night_to_day_scalar")
		}
	}
	if currentShiftCode != 0 {
		sm.lastHMPSShiftCode = currentShiftCode
	}
}

// handleHMPSStoppageStart opens a downtime event and begins the reason-capture window.
func (sm *StoppageMonitor) handleHMPSStoppageStart(equipName string, state *EquipmentState, startTime time.Time, tags map[string]interface{}) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if state.IsStopped {
		log.Printf("[HMPS] Warning: already stopped, ignoring duplicate start for %s", equipName)
		return
	}

	event := &models.DowntimeEvent{
		EquipmentName:     equipName,
		MachineID:         equipName,
		StoppageStartTime: startTime,
		Status:            "open",
		Acknowledged:      false,
	}

	if sm.currentShiftDay >= 0 {
		event.ShiftDay = &sm.currentShiftDay
		event.ShiftType = &sm.currentShiftType
		shiftDate := sm.calculateShiftDate(startTime)
		event.ShiftDate = &shiftDate
	}

	eventID, err := sm.db.InsertDowntimeEvent(event)
	if err != nil {
		log.Printf("[HMPS] Error creating stoppage event: %v", err)
		return
	}

	state.IsStopped = true
	state.StoppageStartTime = startTime
	state.OpenEventID = eventID

	log.Printf("[HMPS] STOPPAGE STARTED: %s at %s (Event ID: %d, Shift: %s)",
		equipName, startTime.Format("15:04:05"), eventID, sm.currentShiftType)

	// Attempt immediate reason assignment from the tags present at stop time.
	// If no qualifying fault is active, open a 5-second capture window.
	reason, category := sm.selectBestHMPSFault(tags)
	if reason != "" {
		if err := sm.db.UpdateEventWithHMIData(eventID, category, reason, "system", "hmps_auto"); err != nil {
			log.Printf("[HMPS] Error assigning immediate reason for event %d: %v", eventID, err)
		} else {
			log.Printf("[HMPS] Reason locked immediately for event %d: category=%q reason=%q", eventID, category, reason)
		}
		sm.hmpsCaptureState[equipName] = &hmpsCapture{
			EventID:      eventID,
			WindowExpiry: startTime,
			ReasonLocked: true,
		}
	} else {
		windowExpiry := startTime.Add(5 * time.Second)
		sm.hmpsCaptureState[equipName] = &hmpsCapture{
			EventID:      eventID,
			WindowExpiry: windowExpiry,
			ReasonLocked: false,
		}
		log.Printf("[HMPS] No active fault at stop time for event %d — capture window open until %s",
			eventID, windowExpiry.Format("15:04:05.000"))
	}
}

// handleHMPSStoppageEnd closes an HMPS downtime event.
// There is no HMI threshold or acknowledgment wait — all HMPS events are closed automatically.
func (sm *StoppageMonitor) handleHMPSStoppageEnd(equipName string, state *EquipmentState, endTime time.Time) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if !state.IsStopped {
		log.Printf("[HMPS] Warning: %s not stopped, ignoring end event", equipName)
		return
	}

	duration := endTime.Sub(state.StoppageStartTime)
	durationSeconds := int(duration.Seconds())

	// Delete sub-minimum stoppages (preserves the same anti-flutter protection as PCH01).
	if durationSeconds < sm.config.MinStoppageDuration {
		log.Printf("[HMPS] Ignoring short stoppage (%d s < %d s minimum), deleting event %d",
			durationSeconds, sm.config.MinStoppageDuration, state.OpenEventID)
		_ = sm.db.DeleteDowntimeEvent(state.OpenEventID)
		delete(sm.hmpsCaptureState, equipName)
		state.IsStopped = false
		state.OpenEventID = 0
		return
	}

	// If the capture window is still open when the machine restarts, fall back to Unknown Stop.
	if capture, ok := sm.hmpsCaptureState[equipName]; ok && !capture.ReasonLocked {
		if err := sm.db.UpdateEventWithHMIData(capture.EventID, "Unknown", "Unknown Stop", "system", "hmps_auto"); err != nil {
			log.Printf("[HMPS] Error assigning Unknown Stop fallback for event %d: %v", capture.EventID, err)
		} else {
			log.Printf("[HMPS] Capture window closed by machine restart — assigned Unknown Stop to event %d", capture.EventID)
		}
		capture.ReasonLocked = true
	}

	if err := sm.db.UpdateDowntimeEventEnd(state.OpenEventID, endTime, durationSeconds); err != nil {
		log.Printf("[HMPS] Error closing stoppage event %d: %v", state.OpenEventID, err)
	} else {
		log.Printf("[HMPS] STOPPAGE ENDED: %s at %s (Duration: %d s / %.1f min)",
			equipName, endTime.Format("15:04:05"), durationSeconds, duration.Minutes())
	}

	delete(sm.hmpsCaptureState, equipName)
	state.IsStopped = false
	state.OpenEventID = 0
}

// tryLockHMPSReason attempts to assign a reason during the post-stop capture window.
// Called on every NATS message cycle while the capture window is still open.
func (sm *StoppageMonitor) tryLockHMPSReason(equipName string, eventID int64, tags map[string]interface{}, now time.Time) {
	sm.mu.RLock()
	capture := sm.hmpsCaptureState[equipName]
	if capture == nil || capture.ReasonLocked {
		sm.mu.RUnlock()
		return
	}
	windowExpired := now.After(capture.WindowExpiry)
	sm.mu.RUnlock()

	reason, category := sm.selectBestHMPSFault(tags)

	if reason != "" {
		if err := sm.db.UpdateEventWithHMIData(eventID, category, reason, "system", "hmps_auto"); err != nil {
			log.Printf("[HMPS] Error assigning capture-window reason for event %d: %v", eventID, err)
			return
		}
		log.Printf("[HMPS] Reason locked in capture window for event %d: category=%q reason=%q", eventID, category, reason)
		sm.mu.Lock()
		capture.ReasonLocked = true
		sm.mu.Unlock()
		return
	}

	if windowExpired {
		if err := sm.db.UpdateEventWithHMIData(eventID, "Unknown", "Unknown Stop", "system", "hmps_auto"); err != nil {
			log.Printf("[HMPS] Error assigning Unknown Stop after window expiry for event %d: %v", eventID, err)
			return
		}
		log.Printf("[HMPS] Capture window expired for event %d — assigned Unknown Stop", eventID)
		sm.mu.Lock()
		capture.ReasonLocked = true
		sm.mu.Unlock()
	}
}

// selectBestHMPSFault scans the active FAULTS.F[n] bits in the tag map and returns
// the message and category of the highest-priority (lowest priority_rank) non-warning fault.
// Warning-level entries (priority_rank >= 4) are never selected.
// Returns ("", "") when no qualifying fault is active.
func (sm *StoppageMonitor) selectBestHMPSFault(tags map[string]interface{}) (reason, category string) {
	if len(sm.faultMap) == 0 {
		return "", ""
	}

	bestRank := -1
	for tagName, entry := range sm.faultMap {
		if !entry.Enabled {
			continue
		}
		if entry.PriorityRank >= 4 { // 4 = warning — excluded from primary downtime reason
			continue
		}
		if getBoolFromTags(tags, tagName) {
			if bestRank == -1 || entry.PriorityRank < bestRank {
				bestRank = entry.PriorityRank
				reason = entry.Message
				category = entry.Category
			}
		}
	}
	return reason, category
}

// loadHMPSFaultMap reads HMPS_category_mapping.csv and builds a tag-name → faultEntry map.
// Expected columns: alarm_index, source_tag, candidate_nodeid, message, category, priority_rank, enabled, notes
func loadHMPSFaultMap(path string) (map[string]faultEntry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.FieldsPerRecord = -1

	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}

	idx := make(map[string]int, len(header))
	for i, col := range header {
		idx[strings.ToLower(strings.TrimSpace(col))] = i
	}

	for _, col := range []string{"source_tag", "message", "category", "priority_rank", "enabled"} {
		if _, ok := idx[col]; !ok {
			return nil, fmt.Errorf("HMPS fault CSV missing required column %q", col)
		}
	}

	result := make(map[string]faultEntry)
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read row: %w", err)
		}

		tagName := strings.TrimSpace(safeGetCSV(rec, idx["source_tag"]))
		if tagName == "" {
			continue
		}

		priorityRank, err := strconv.Atoi(strings.TrimSpace(safeGetCSV(rec, idx["priority_rank"])))
		if err != nil {
			continue
		}

		enabled := strings.EqualFold(strings.TrimSpace(safeGetCSV(rec, idx["enabled"])), "true")

		result[tagName] = faultEntry{
			TagName:      tagName,
			Message:      strings.TrimSpace(safeGetCSV(rec, idx["message"])),
			Category:     strings.TrimSpace(safeGetCSV(rec, idx["category"])),
			PriorityRank: priorityRank,
			Enabled:      enabled,
		}
	}

	return result, nil
}

// getBoolFromTags returns true if the named tag value is boolean true or numeric 1.
func getBoolFromTags(tags map[string]interface{}, name string) bool {
	v, ok := tags[name]
	if !ok {
		return false
	}
	switch typed := v.(type) {
	case bool:
		return typed
	case float64:
		return typed == 1.0
	case int:
		return typed == 1
	case int64:
		return typed == 1
	default:
		return false
	}
}

// getInt64FromTags returns the int64 value of a numeric tag, or 0 if absent/wrong type.
func getInt64FromTags(tags map[string]interface{}, name string) int64 {
	v, ok := tags[name]
	if !ok {
		return 0
	}
	switch typed := v.(type) {
	case float64:
		return int64(typed)
	case int64:
		return typed
	case int:
		return int64(typed)
	}
	return 0
}

// getFloat64FromTags returns the float64 value of a numeric tag, or 0 if absent/wrong type.
func getFloat64FromTags(tags map[string]interface{}, name string) float64 {
	v, ok := tags[name]
	if !ok {
		return 0
	}
	switch typed := v.(type) {
	case float64:
		return typed
	case int64:
		return float64(typed)
	case int:
		return float64(typed)
	}
	return 0
}

// recipeCodeToName converts an HMPS_CURRENT_RECIPE code to a human-readable name.
func recipeCodeToName(code int64) string {
	switch code {
	case 1:
		return "Jelly"
	case 2:
		return "Gravy"
	case 4:
		return "Soup"
	case 8:
		return "Pate"
	default:
		return "Unknown"
	}
}

// logHMPSShiftSnapshot writes the end-of-production-day snapshot to hmps_daily_reports.
// Called when Night(2)→Day(1) shift transition is detected (07:00 boundary).
// Uses the tags from the last message received before the transition — they still hold
// the completed production-day totals before the PLC resets its arrays.
func (sm *StoppageMonitor) logHMPSShiftSnapshot(tags map[string]interface{}, trigger string) {
	// Production date = the day the preceding day shift started.
	// Subtract 8 hours from "now" so a 07:00 transition always lands on yesterday.
	localTZ := time.FixedZone("GMT+2", 2*60*60)
	now := time.Now().In(localTZ)
	prodDate := now.Add(-8 * time.Hour).Format("2006-01-02")

	row := database.HMPSReportRow{
		ProductionDate:   prodDate,
		ShiftDayIndex:    int(getInt64FromTags(tags, "HMPS_SHIFT_DAY")),
		RecipeName:       recipeCodeToName(getInt64FromTags(tags, "HMPS_CURRENT_RECIPE")),
		DSCases:          getInt64FromTags(tags, "HMPS_DS_CASES_PACKED"),
		DSPouchInfeed:    getInt64FromTags(tags, "HMPS_DS_POUCH_INFEED"),
		DSRunningSeconds: getInt64FromTags(tags, "HMPS_DS_RUNNING_TIME"),
		DSIdleSeconds:    getInt64FromTags(tags, "HMPS_DS_IDLE_TIME"),
		DSDownSeconds:    getInt64FromTags(tags, "HMPS_DS_DOWN_TIME"),
		DSRatePerHour:    getFloat64FromTags(tags, "HMPS_DS_CASE_RATE"),
		NSCases:          getInt64FromTags(tags, "HMPS_NS_CASES_PACKED"),
		NSPouchInfeed:    getInt64FromTags(tags, "HMPS_NS_POUCH_INFEED"),
		NSRunningSeconds: getInt64FromTags(tags, "HMPS_NS_RUNNING_TIME"),
		NSIdleSeconds:    getInt64FromTags(tags, "HMPS_NS_IDLE_TIME"),
		NSDownSeconds:    getInt64FromTags(tags, "HMPS_NS_DOWN_TIME"),
		NSRatePerHour:    getFloat64FromTags(tags, "HMPS_NS_CASE_RATE"),
		RecordedAt:       now.Format(time.RFC3339),
		SnapshotTrigger:  trigger,
	}

	if err := sm.db.UpsertHMPSReport(row); err != nil {
		log.Printf("[HMPS] daily snapshot DB write error for %s: %v", prodDate, err)
		return
	}
	log.Printf("[HMPS] daily snapshot saved for %s (trigger=%s, DS cases=%d, NS cases=%d)",
		prodDate, trigger, row.DSCases, row.NSCases)
}

// logHMPSSnapshotToFile writes a production-day snapshot to a local log file.
// Used by the test ticker (snapshot_test_interval_minutes > 0) so the snapshot
// logic can be verified without writing to the production PostgreSQL database.
func (sm *StoppageMonitor) logHMPSSnapshotToFile(tags map[string]interface{}) {
	localTZ := time.FixedZone("GMT+2", 2*60*60)
	now := time.Now().In(localTZ)
	prodDate := now.Add(-8 * time.Hour).Format("2006-01-02")

	shiftDay := getInt64FromTags(tags, "HMPS_SHIFT_DAY")
	recipe := recipeCodeToName(getInt64FromTags(tags, "HMPS_CURRENT_RECIPE"))
	dsCases := getInt64FromTags(tags, "HMPS_DS_CASES_PACKED")
	dsPouches := getInt64FromTags(tags, "HMPS_DS_POUCH_INFEED")
	dsRun := getInt64FromTags(tags, "HMPS_DS_RUNNING_TIME")
	dsIdle := getInt64FromTags(tags, "HMPS_DS_IDLE_TIME")
	dsDown := getInt64FromTags(tags, "HMPS_DS_DOWN_TIME")
	dsRate := getFloat64FromTags(tags, "HMPS_DS_CASE_RATE")
	nsCases := getInt64FromTags(tags, "HMPS_NS_CASES_PACKED")
	nsPouches := getInt64FromTags(tags, "HMPS_NS_POUCH_INFEED")
	nsRun := getInt64FromTags(tags, "HMPS_NS_RUNNING_TIME")
	nsIdle := getInt64FromTags(tags, "HMPS_NS_IDLE_TIME")
	nsDown := getInt64FromTags(tags, "HMPS_NS_DOWN_TIME")
	nsRate := getFloat64FromTags(tags, "HMPS_NS_CASE_RATE")

	line := fmt.Sprintf(
		"[%s] prod_date=%s slot=%d recipe=%s | DS: cases=%d pouches=%d run=%ds idle=%ds down=%ds rate=%.1f/hr | NS: cases=%d pouches=%d run=%ds idle=%ds down=%ds rate=%.1f/hr\n",
		now.Format("2006-01-02 15:04:05"),
		prodDate, shiftDay, recipe,
		dsCases, dsPouches, dsRun, dsIdle, dsDown, dsRate,
		nsCases, nsPouches, nsRun, nsIdle, nsDown, nsRate,
	)

	if err := os.MkdirAll("./logs", 0755); err != nil {
		log.Printf("[HMPS] TEST snapshot: failed to create logs dir: %v", err)
		return
	}

	f, err := os.OpenFile("./logs/hmps_snapshot_test.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Printf("[HMPS] TEST snapshot: failed to open log file: %v", err)
		return
	}
	defer f.Close()

	if _, err := fmt.Fprint(f, line); err != nil {
		log.Printf("[HMPS] TEST snapshot: failed to write log file: %v", err)
		return
	}
	log.Printf("[HMPS] TEST snapshot written to ./logs/hmps_snapshot_test.log (DS cases=%d, NS cases=%d, DS runtime=%ds)",
		dsCases, nsCases, dsRun)
}

// safeGetCSV returns a CSV field safely, returning "" if the index is out of range.
func safeGetCSV(rec []string, i int) string {
	if i < 0 || i >= len(rec) {
		return ""
	}
	return rec[i]
}
