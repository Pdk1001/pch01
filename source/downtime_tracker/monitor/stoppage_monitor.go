package monitor

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/nats-io/nats.go"

	"downtime_tracker/config"
	"downtime_tracker/database"
	"downtime_tracker/models"
)

// StoppageMonitor monitors PLC tags for equipment stoppages
type StoppageMonitor struct {
	config   *config.Config
	db       *database.Database
	natsConn *nats.Conn

	// Track current state of each equipment
	equipmentState map[string]*EquipmentState
	mu             sync.RWMutex

	// Store last seen shift info
	currentShiftDay  int
	currentShiftType string

	// HMPS auto-reason fields (only populated when DowntimeMode == "hmps_auto_reason")
	faultMap          map[string]faultEntry   // FAULTS.F[n] tag → priority/category/message
	hmpsCaptureState  map[string]*hmpsCapture // per-equipment post-stop reason capture state
	lastHMPSShiftCode int                     // previous HMPS_CURRENT_SHIFT value for transition detection
	prevHMPSTags      map[string]interface{}  // tags from the previous NATS message (kept for reference)
	latestHMPSTags    map[string]interface{}  // most recently received HMPS tags (used for calendar snapshot)
}

// EquipmentState tracks the current stoppage state of equipment
type EquipmentState struct {
	Name              string
	IsStopped         bool
	StoppageStartTime time.Time
	OpenEventID       int64 // Database ID of open stoppage event
	LastTagValue      float64
	LastUpdateTime    time.Time
}

// PLCData represents the JSON structure from NATS messages
type PLCData struct {
	Tags      map[string]interface{} `json:"tags"`
	Timestamp string                 `json:"timestamp"`
}

// NewStoppageMonitor creates a new stoppage monitor
func NewStoppageMonitor(cfg *config.Config, db *database.Database) (*StoppageMonitor, error) {
	// Connect to NATS
	log.Printf("Connecting to NATS server at %s...", cfg.NATSUrl)
	nc, err := nats.Connect(cfg.NATSUrl,
		nats.ReconnectWait(5*time.Second),
		nats.MaxReconnects(-1),
		nats.DisconnectErrHandler(func(nc *nats.Conn, err error) {
			if err != nil {
				log.Printf("NATS disconnected: %v", err)
			}
		}),
		nats.ReconnectHandler(func(nc *nats.Conn) {
			log.Printf("NATS reconnected to %s", nc.ConnectedUrl())
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to NATS: %w", err)
	}

	log.Printf("Connected to NATS server")

	sm := &StoppageMonitor{
		config:         cfg,
		db:             db,
		natsConn:       nc,
		equipmentState: make(map[string]*EquipmentState),
	}

	if cfg.DowntimeMode == "hmps_auto_reason" {
		// HMPS mode: single equipment, tracked by MachineID.
		// MonitoredTags is not used in this mode.
		equipName := cfg.MachineID
		if equipName == "" {
			equipName = "HMPS"
		}
		sm.equipmentState[equipName] = &EquipmentState{
			Name:      equipName,
			IsStopped: false,
		}
		sm.hmpsCaptureState = make(map[string]*hmpsCapture)
		log.Printf("[HMPS] Mode: hmps_auto_reason — monitoring CYCLE_STOPPED for equipment %s", equipName)

		if cfg.HMPSFaultConfig != "" {
			faultMap, err := loadHMPSFaultMap(cfg.HMPSFaultConfig)
			if err != nil {
				log.Printf("[HMPS] Warning: failed to load fault map from %s: %v", cfg.HMPSFaultConfig, err)
			} else {
				sm.faultMap = faultMap
				log.Printf("[HMPS] Loaded %d fault map entries from %s", len(faultMap), cfg.HMPSFaultConfig)
			}
		}
	} else {
		// PCH01 HMI-assisted mode: existing behavior — initialize state from MonitoredTags.
		for _, tagName := range cfg.MonitoredTags {
			equipmentName := sm.extractEquipmentName(tagName)
			sm.equipmentState[equipmentName] = &EquipmentState{
				Name:      equipmentName,
				IsStopped: false,
				// Don't set LastUpdateTime - leave it as zero value to detect first message
			}
			log.Printf("Initialized monitoring for %s (tag: %s)", equipmentName, tagName)
		}
	}

	return sm, nil
}

// Start begins monitoring PLC tags
func (sm *StoppageMonitor) Start() error {
	// Subscribe to PLC topic
	log.Printf("Subscribing to NATS topic: %s", sm.config.NATSTopic)

	_, err := sm.natsConn.Subscribe(sm.config.NATSTopic, func(msg *nats.Msg) {
		sm.handleNATSMessage(msg)
	})

	if err != nil {
		return fmt.Errorf("failed to subscribe to topic: %w", err)
	}

	// In HMPS mode: start a periodic snapshot ticker when a test interval is configured.
	// This fires logHMPSShiftSnapshot on the configured interval so the DB write can be
	// verified without waiting for the real Night→Day shift boundary.
	// Set snapshot_test_interval_minutes = 0 in production config to disable.
	if sm.config.DowntimeMode == "hmps_auto_reason" && sm.config.SnapshotTestIntervalMinutes > 0 {
		interval := time.Duration(sm.config.SnapshotTestIntervalMinutes) * time.Minute
		log.Printf("[HMPS] TEST MODE: snapshot ticker active — will fire every %v (snapshot_test_interval_minutes=%d)",
			interval, sm.config.SnapshotTestIntervalMinutes)
		go func() {
			ticker := time.NewTicker(interval)
			defer ticker.Stop()
			for range ticker.C {
				sm.mu.RLock()
				tags := sm.latestHMPSTags
				sm.mu.RUnlock()
				if tags == nil {
					log.Printf("[HMPS] TEST snapshot: no tags received yet, skipping")
					continue
				}
				log.Printf("[HMPS] TEST snapshot: firing periodic snapshot (interval=%v)", interval)
				sm.logHMPSSnapshotToFile(tags) // writes to ./logs/hmps_snapshot_test.log, not the DB
			}
		}()
	}

	log.Printf("Stoppage monitoring started - watching %d equipment", len(sm.equipmentState))
	return nil
}

// unwrapTagValues flattens wrapped tag payloads in place. Current publishers
// send each tag as {"value": v, "quality": "Good", "timestamp": ...}; older
// ones sent the bare value. A wrapped tag whose quality is not "Good" (any
// case) is removed, so it reads as absent rather than as a stale value.
func unwrapTagValues(tags map[string]interface{}) {
	for name, raw := range tags {
		wrapped, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		value, hasValue := wrapped["value"]
		if !hasValue {
			continue
		}
		if q, ok := wrapped["quality"].(string); ok && !strings.EqualFold(q, "Good") {
			delete(tags, name)
			continue
		}
		tags[name] = value
	}
}

// handleNATSMessage processes incoming NATS messages
func (sm *StoppageMonitor) handleNATSMessage(msg *nats.Msg) {
	// Parse PLC data
	var plcData PLCData
	if err := json.Unmarshal(msg.Data, &plcData); err != nil {
		log.Printf("Warning: Failed to parse NATS message: %v", err)
		return
	}
	unwrapTagValues(plcData.Tags)

	// Route to HMPS auto-reason path when configured.
	// The PCH01 HMI-assisted path below is NOT executed for HMPS.
	if sm.config.DowntimeMode == "hmps_auto_reason" {
		sm.handleHMPSMessage(plcData)
		return
	}

	// ── PCH01 HMI-assisted path (unchanged) ──────────────────────────────────
	// Extract shift information
	sm.extractShiftContext(plcData.Tags)

	// Check for HMI acknowledgments (VP1 and VP2)
	sm.checkHMIAcknowledgment("VP1", plcData.Tags)
	sm.checkHMIAcknowledgment("VP2", plcData.Tags)

	// Check each monitored tag
	for _, tagName := range sm.config.MonitoredTags {
		if value, ok := plcData.Tags[tagName]; ok {
			sm.processTagValue(tagName, value)
		}
	}
}

// processTagValue handles a tag value update
func (sm *StoppageMonitor) processTagValue(tagName string, value interface{}) {
	equipmentName := sm.extractEquipmentName(tagName)

	sm.mu.Lock()
	state, exists := sm.equipmentState[equipmentName]
	if !exists {
		sm.mu.Unlock()
		return
	}

	// Check if this is first time seeing this tag (LastUpdateTime is zero value)
	isFirstUpdate := state.LastUpdateTime.IsZero()
	sm.mu.Unlock()

	// Convert value to float64
	var tagValue float64
	switch v := value.(type) {
	case float64:
		tagValue = v
	case int:
		tagValue = float64(v)
	case bool:
		if v {
			tagValue = 1.0
		} else {
			tagValue = 0.0
		}
	default:
		log.Printf("Warning: Unexpected tag value type for %s: %T", tagName, value)
		return
	}

	now := time.Now()

	// On first update, check if equipment is already stopped and create event if needed
	if isFirstUpdate && tagValue == 1.0 {
		log.Printf("🔍 First update for %s: value=%.0f (stopped)", equipmentName, tagValue)
		// Check database for existing open stoppage
		existingStoppage, err := sm.db.GetOpenStoppageForEquipment(equipmentName)
		if err != nil {
			log.Printf("Error checking for existing stoppage: %v", err)
		} else if existingStoppage == nil {
			// No existing stoppage in DB, but equipment is stopped - create event
			log.Printf("⚠️ Detected %s already stopped on startup - creating stoppage event", equipmentName)
			sm.handleStoppageStart(equipmentName, state, now)
		} else {
			// Existing stoppage found, restore state
			sm.mu.Lock()
			state.IsStopped = true
			state.StoppageStartTime = existingStoppage.StoppageStartTime
			state.OpenEventID = existingStoppage.ID
			sm.mu.Unlock()
			log.Printf("✅ Restored existing stoppage for %s (event #%d)", equipmentName, existingStoppage.ID)
		}
	} else if isFirstUpdate {
		log.Printf("🔍 First update for %s: value=%.0f (running)", equipmentName, tagValue)
	} else {
		// Normal operation - detect transitions
		if tagValue == 1.0 && state.LastTagValue == 0.0 {
			// HIGH transition - stoppage started
			sm.handleStoppageStart(equipmentName, state, now)
		} else if tagValue == 0.0 && state.LastTagValue == 1.0 {
			// LOW transition - stoppage ended
			sm.handleStoppageEnd(equipmentName, state, now)
		}
	}

	// Update state
	sm.mu.Lock()
	state.LastTagValue = tagValue
	state.LastUpdateTime = now
	sm.mu.Unlock()
}

// handleStoppageStart creates a new downtime event when equipment stops
func (sm *StoppageMonitor) handleStoppageStart(equipmentName string, state *EquipmentState, startTime time.Time) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	// Check if already stopped (shouldn't happen, but safety check)
	if state.IsStopped {
		log.Printf("Warning: %s already marked as stopped, ignoring duplicate start", equipmentName)
		return
	}

	// Create downtime event
	event := &models.DowntimeEvent{
		EquipmentName:     equipmentName,
		MachineID:         sm.config.MachineID,
		StoppageStartTime: startTime,
		Status:            "open",
		Acknowledged:      false,
	}

	// Add shift context if available
	if sm.currentShiftDay >= 0 {
		event.ShiftDay = &sm.currentShiftDay
		event.ShiftType = &sm.currentShiftType
		shiftDate := sm.calculateShiftDate(startTime)
		event.ShiftDate = &shiftDate
	}

	// Insert into database
	eventID, err := sm.db.InsertDowntimeEvent(event)
	if err != nil {
		log.Printf("Error: Failed to create downtime event for %s: %v", equipmentName, err)
		return
	}

	// Update state
	state.IsStopped = true
	state.StoppageStartTime = startTime
	state.OpenEventID = eventID

	log.Printf("🛑 STOPPAGE STARTED: %s at %s (Event ID: %d, Shift: %s)",
		equipmentName, startTime.Format("15:04:05"), eventID, sm.currentShiftType)
}

// handleStoppageEnd updates the downtime event when equipment restarts
func (sm *StoppageMonitor) handleStoppageEnd(equipmentName string, state *EquipmentState, endTime time.Time) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	// Check if actually stopped
	if !state.IsStopped {
		log.Printf("Warning: %s not marked as stopped, ignoring end event", equipmentName)
		return
	}

	// Calculate duration
	duration := endTime.Sub(state.StoppageStartTime)
	durationSeconds := int(duration.Seconds())

	// Check minimum duration - delete if too short
	if durationSeconds < sm.config.MinStoppageDuration {
		log.Printf("⚡ IGNORED: %s stoppage too short (%d seconds < %d minimum), deleting event %d",
			equipmentName, durationSeconds, sm.config.MinStoppageDuration, state.OpenEventID)

		// Delete the short stoppage from database
		err := sm.db.DeleteDowntimeEvent(state.OpenEventID)
		if err != nil {
			log.Printf("Error: Failed to delete short stoppage event %d: %v", state.OpenEventID, err)
		}

		// Reset state without logging as a valid stoppage
		state.IsStopped = false
		state.OpenEventID = 0
		return
	}

	// Check if stoppage requires HMI acknowledgment (>=10 minutes)
	if durationSeconds >= sm.config.HMIThresholdDuration {
		// Long stoppage - update with end time but keep open for HMI acknowledgment
		err := sm.db.UpdateDowntimeEventEnd(state.OpenEventID, endTime, durationSeconds)
		if err != nil {
			log.Printf("Error: Failed to update downtime event for %s: %v", equipmentName, err)
			return
		}
		log.Printf("✅ STOPPAGE ENDED: %s at %s (Duration: %d seconds / %.1f minutes) - REQUIRES HMI REASON",
			equipmentName, endTime.Format("15:04:05"), durationSeconds, duration.Minutes())
	} else {
		// Short stoppage - auto-close without requiring reason
		err := sm.db.UpdateDowntimeEventEnd(state.OpenEventID, endTime, durationSeconds)
		if err != nil {
			log.Printf("Error: Failed to update downtime event for %s: %v", equipmentName, err)
			return
		}

		// Auto-acknowledge short stoppages
		err = sm.db.UpdateEventWithHMIData(state.OpenEventID,
			"Short Stoppage",
			"Auto-closed (< 10 minutes)",
			"System",
			"auto")
		if err != nil {
			log.Printf("Error: Failed to auto-close short stoppage: %v", err)
		} else {
			log.Printf("✅ STOPPAGE ENDED: %s at %s (Duration: %d seconds / %.1f minutes) - Auto-closed (no reason required)",
				equipmentName, endTime.Format("15:04:05"), durationSeconds, duration.Minutes())
		}
	}

	// Update state
	state.IsStopped = false
	state.OpenEventID = 0
}

// extractShiftContext extracts shift information from PLC tags
func (sm *StoppageMonitor) extractShiftContext(tags map[string]interface{}) {
	// Extract Shift_Day tag
	if shiftDay, ok := tags["Shift_Day"]; ok {
		switch v := shiftDay.(type) {
		case float64:
			sm.currentShiftDay = int(v)
		case int:
			sm.currentShiftDay = v
		}
	}

	// Determine shift type based on time (simplified - you may have a tag for this)
	// Day Shift: 07:00 - 19:00
	// Night Shift: 19:00 - 07:00
	now := time.Now()
	hour := now.Hour()
	if hour >= 7 && hour < 19 {
		sm.currentShiftType = "Day Shift"
	} else {
		sm.currentShiftType = "Night Shift"
	}
}

// calculateShiftDate calculates the shift date (day the shift started)
func (sm *StoppageMonitor) calculateShiftDate(t time.Time) string {
	// If it's before 7 AM, the shift started the previous day
	if t.Hour() < 7 {
		t = t.AddDate(0, 0, -1)
	}
	return t.Format("2006-01-02")
}

// checkHMIAcknowledgment checks if operator has acknowledged a stoppage via HMI
func (sm *StoppageMonitor) checkHMIAcknowledgment(equipment string, tags map[string]interface{}) {
	// Check if acknowledged flag is set
	ackTagName := fmt.Sprintf("%s_Downtime_Acknowledged", equipment)
	ackValue, ackExists := tags[ackTagName]

	if !ackExists {
		return // Tag not in message
	}

	// Convert to bool
	var acknowledged bool
	switch v := ackValue.(type) {
	case bool:
		acknowledged = v
	case float64:
		acknowledged = v == 1.0
	case int:
		acknowledged = v == 1
	default:
		return
	}

	if !acknowledged {
		return // Not acknowledged yet
	}

	// Get the current open event for this equipment
	sm.mu.RLock()
	state, exists := sm.equipmentState[equipment]
	if !exists || !state.IsStopped || state.OpenEventID == 0 {
		sm.mu.RUnlock()
		return // No open stoppage to acknowledge
	}
	eventID := state.OpenEventID
	sm.mu.RUnlock()

	// Read category and reason codes from tags
	categoryTagName := fmt.Sprintf("%s_DownTime_Category", equipment)
	reasonTagName := fmt.Sprintf("%s_Downtime_Reason", equipment)

	categoryCode := getIntFromTag(tags, categoryTagName)
	reasonCode := getIntFromTag(tags, reasonTagName)

	if categoryCode == 0 || reasonCode == 0 {
		log.Printf("Warning: %s acknowledged but category (%d) or reason (%d) is zero", equipment, categoryCode, reasonCode)
		return
	}

	// Map codes to text
	categoryText := mapCategoryCode(categoryCode)

	// Get reason text from database
	reasonCategory, reasonText, err := sm.db.GetReasonByCode(reasonCode)
	if err != nil {
		log.Printf("Error: Failed to map reason code %d: %v", reasonCode, err)
		return
	}

	// Verify category matches
	if reasonCategory != categoryText {
		log.Printf("Warning: Category mismatch for %s - tag says '%s' but reason belongs to '%s'",
			equipment, categoryText, reasonCategory)
	}

	// Update event in database
	operator := "Operator" // Hardcoded for Phase 1
	err = sm.db.UpdateEventWithHMIData(eventID, categoryText, reasonText, operator, "hmi")
	if err != nil {
		log.Printf("Error: Failed to update event %d with HMI data: %v", eventID, err)
		return
	}

	log.Printf("✅ HMI ACKNOWLEDGMENT: %s - Event #%d acknowledged as '%s > %s' by %s",
		equipment, eventID, categoryText, reasonText, operator)
}

// getIntFromTag safely extracts an integer value from a tag
func getIntFromTag(tags map[string]interface{}, tagName string) int {
	value, exists := tags[tagName]
	if !exists {
		return 0
	}

	switch v := value.(type) {
	case float64:
		return int(v)
	case int:
		return v
	case int64:
		return int(v)
	default:
		return 0
	}
}

// mapCategoryCode maps category integer codes to category names
func mapCategoryCode(code int) string {
	switch code {
	case 1:
		return "Pouch Machine"
	case 2:
		return "Supply to Pouch Machine"
	case 3:
		return "Post Pouch Machine"
	case 4:
		return "Support Systems"
	default:
		return "Unknown"
	}
}

// extractEquipmentName extracts equipment name from tag name
// e.g., "VP1_Stopped" -> "VP1"
func (sm *StoppageMonitor) extractEquipmentName(tagName string) string {
	// Simple extraction - take everything before "_Stopped"
	if len(tagName) > 8 && tagName[len(tagName)-8:] == "_Stopped" {
		return tagName[:len(tagName)-8]
	}
	return tagName
}

// Stop gracefully shuts down the monitor
func (sm *StoppageMonitor) Stop() {
	log.Println("Stopping stoppage monitor...")

	if sm.natsConn != nil {
		sm.natsConn.Close()
	}

	log.Println("Stoppage monitor stopped")
}

// GetEquipmentState returns current state of all equipment (for debugging/status)
func (sm *StoppageMonitor) GetEquipmentState() map[string]*EquipmentState {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	// Return copy to avoid race conditions
	stateCopy := make(map[string]*EquipmentState)
	for k, v := range sm.equipmentState {
		stateCopy[k] = v
	}
	return stateCopy
}
