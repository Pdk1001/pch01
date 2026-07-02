package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"sync"
	"syscall"
	"time"

	"alarm_manager/database"

	"github.com/nats-io/nats.go"
)

// GMT+2 timezone for local time conversion
var localTimezone *time.Location

func init() {
	// Create GMT+2 timezone
	localTimezone = time.FixedZone("GMT+2", 2*60*60) // 2 hours * 60 minutes * 60 seconds
}

// Convert UTC time to local GMT+2 time
func toLocalTime(t time.Time) time.Time {
	return t.In(localTimezone)
}

type AlarmConfig struct {
	TopicName      string `csv:"topic_name"`
	TagName        string `csv:"tag_name"`
	AlarmType      string `csv:"alarm_type"`
	AlarmCondition string `csv:"alarm_condition"`
	AlarmValue     string `csv:"alarm_value"`
	DelaySeconds   int    `csv:"delay_seconds"`
	Priority       string `csv:"priority"`
	Message        string `csv:"message"`
	Enabled        bool   `csv:"enabled"`
}

type PLCData struct {
	Timestamp time.Time              `json:"timestamp"`
	PLC       string                 `json:"plc"`
	Tags      map[string]interface{} `json:"tags"`
}

type StateTracker struct {
	LastValue       interface{}
	LastChange      time.Time
	CurrentState    bool // true for active/high, false for inactive/low
	TotalDuration   time.Duration
	OccurrenceCount int
	OnTime          time.Time // Time when state went high/active
	OffTime         time.Time // Time when state went low/inactive

	// Scratch pad for complete event logging
	PendingEvent *PendingStateEvent
}

type PendingStateEvent struct {
	Date      string
	TopicName string
	TagName   string
	Message   string
	OnTime    time.Time
}

type StateTransitionLog struct {
	Date     string `csv:"date"`
	Time     string `csv:"time"`
	PLC      string `csv:"plc"`
	TagName  string `csv:"tag_name"`
	Event    string `csv:"event"` // "ON" or "OFF"
	Message  string `csv:"message"`
	OnTime   string `csv:"on_time"`
	OffTime  string `csv:"off_time"`
	Duration string `csv:"duration"`
}

type AlarmManager struct {
	natsConn      *nats.Conn
	db            *database.DB
	alarmConfigs  map[string][]AlarmConfig // keyed by topic_name
	stateTrackers map[string]*StateTracker // key format: "topic_name:tag_name"
	verbose       bool
	logMutex      sync.Mutex
	logDir        string
	dbPath        string
	// Production data tracking
	lastShiftDay           int           // Track Shift_Day changes for report generation
	lastProductionSave     time.Time     // Track when we last saved production data
	productionSaveInterval time.Duration // How often to save production snapshots
}

func main() {
	var (
		natsURL   = flag.String("nats", "nats://10.109.10.8:4222", "NATS server URL")
		configDir = flag.String("config", "../alarm_config", "Alarm configuration directory")
		logDir    = flag.String("logs", "./logs", "Directory for state transition logs")
		dbPath    = flag.String("db", "./alarm_data.db", "SQLite database file path")
		verbose   = flag.Bool("verbose", true, "Enable verbose logging")
	)
	flag.Parse()

	log.Printf("Starting Alarm Manager...")
	log.Printf("NATS URL: %s", *natsURL)
	log.Printf("Config Directory: %s", *configDir)
	log.Printf("Log Directory: %s", *logDir)
	log.Printf("Database Path: %s", *dbPath)

	am := &AlarmManager{
		alarmConfigs:           make(map[string][]AlarmConfig),
		stateTrackers:          make(map[string]*StateTracker),
		verbose:                *verbose,
		logDir:                 *logDir,
		dbPath:                 *dbPath,
		lastShiftDay:           0,               // Will be set on first PLC data
		lastProductionSave:     time.Now(),      // Initialize to now
		productionSaveInterval: 5 * time.Minute, // Save production data every 5 minutes
	}

	// Create logs directory if it doesn't exist
	if err := os.MkdirAll(*logDir, 0755); err != nil {
		log.Fatalf("Failed to create logs directory: %v", err)
	}

	// Initialize database
	if err := am.initDatabase(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer am.db.Close()

	// Load alarm configurations
	if err := am.loadAlarmConfigs(*configDir); err != nil {
		log.Fatalf("Failed to load alarm configs: %v", err)
	}

	// Connect to NATS
	if err := am.connectNATS(*natsURL); err != nil {
		log.Fatalf("Failed to connect to NATS: %v", err)
	}
	defer am.natsConn.Close()

	log.Printf("Alarm Manager started successfully. Monitoring %d topics for alarms.", len(am.alarmConfigs))

	// Set up signal handling for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Wait for interrupt signal
	sig := <-sigChan
	log.Printf("Received signal %v, shutting down gracefully...", sig)

	// Perform graceful shutdown
	if am.natsConn != nil {
		log.Printf("Closing NATS connection...")
		am.natsConn.Close()
	}

	if am.db != nil {
		log.Printf("Closing database connection...")
		am.db.Close()
	}

	log.Printf("Alarm Manager stopped.")
}

func (am *AlarmManager) initDatabase() error {
	var err error
	am.db, err = database.New(am.dbPath)
	if err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}

	log.Printf("Database initialized successfully at %s", am.dbPath)
	return nil
}

func (am *AlarmManager) loadAlarmConfigs(configDir string) error {
	files, err := filepath.Glob(filepath.Join(configDir, "*_alarms.csv"))
	if err != nil {
		return fmt.Errorf("error reading config directory: %v", err)
	}

	if len(files) == 0 {
		return fmt.Errorf("no alarm configuration files found in %s", configDir)
	}

	for _, file := range files {
		configs, err := am.loadAlarmConfigFile(file)
		if err != nil {
			log.Printf("Error loading %s: %v", file, err)
			continue
		}

		for _, config := range configs {
			if config.Enabled {
				am.alarmConfigs[config.TopicName] = append(am.alarmConfigs[config.TopicName], config)
			}
		}

		if am.verbose {
			log.Printf("Loaded %d alarm configs from %s", len(configs), file)
		}
	}

	return nil
}

func (am *AlarmManager) loadAlarmConfigFile(filename string) ([]AlarmConfig, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	if len(records) < 2 {
		return nil, fmt.Errorf("file must have header and at least one data row")
	}

	var configs []AlarmConfig
	for i, record := range records[1:] { // Skip header
		if len(record) < 9 {
			log.Printf("Warning: Row %d in %s has insufficient columns, skipping", i+2, filename)
			continue
		}

		delaySeconds, err := strconv.Atoi(record[5])
		if err != nil {
			log.Printf("Warning: Invalid delay_seconds in row %d: %v", i+2, err)
			delaySeconds = 0
		}

		enabled, err := strconv.ParseBool(record[8])
		if err != nil {
			log.Printf("Warning: Invalid enabled value in row %d: %v", i+2, err)
			enabled = false
		}

		config := AlarmConfig{
			TopicName:      record[0],
			TagName:        record[1],
			AlarmType:      record[2],
			AlarmCondition: record[3],
			AlarmValue:     record[4],
			DelaySeconds:   delaySeconds,
			Priority:       record[6],
			Message:        record[7],
			Enabled:        enabled,
		}
		configs = append(configs, config)
	}

	return configs, nil
}

func (am *AlarmManager) connectNATS(url string) error {
	nc, err := nats.Connect(url)
	if err != nil {
		return err
	}
	am.natsConn = nc

	// Subscribe to all topics that have alarm configurations
	for topicName := range am.alarmConfigs {
		subject := fmt.Sprintf("plc.%s", topicName)
		_, err := nc.Subscribe(subject, am.handlePLCData)
		if err != nil {
			return fmt.Errorf("failed to subscribe to %s: %v", subject, err)
		}

		if am.verbose {
			log.Printf("Subscribed to %s for alarm monitoring", subject)
		}
	}

	return nil
}

func (am *AlarmManager) handlePLCData(msg *nats.Msg) {
	var data PLCData
	if err := json.Unmarshal(msg.Data, &data); err != nil {
		log.Printf("Error unmarshaling PLC data: %v", err)
		return
	}

	if am.verbose {
		log.Printf("Received PLC data from %s with %d tags", data.PLC, len(data.Tags))
	}

	// Get alarm configs for this topic
	configs, exists := am.alarmConfigs[data.PLC]
	if !exists {
		return
	}

	// Process each alarm configuration
	for _, config := range configs {
		tagValue, exists := data.Tags[config.TagName]
		if !exists {
			if am.verbose {
				log.Printf("Tag %s not found in PLC data", config.TagName)
			}
			continue
		}

		// Track state transitions for all digital alarm tags
		if config.AlarmType == "digital_high" || config.AlarmType == "digital_low" {
			am.trackStateDuration(config, tagValue, data.Timestamp)
		}

		if am.shouldAlarm(config, tagValue) {
			am.processAlarm(config, tagValue, data.Timestamp)
		}
	}

	// Handle production data collection for PCH01
	if data.PLC == "PCH01" {
		am.handleProductionData(data)
	}
}

func (am *AlarmManager) shouldAlarm(config AlarmConfig, tagValue interface{}) bool {
	switch config.AlarmType {
	case "digital_low":
		if val, ok := tagValue.(float64); ok {
			return val == 0
		} else if val, ok := tagValue.(bool); ok {
			return !val
		}
	case "digital_high":
		if val, ok := tagValue.(float64); ok {
			return val == 1
		} else if val, ok := tagValue.(bool); ok {
			return val
		}
	case "analog_high":
		if val, ok := tagValue.(float64); ok {
			threshold, err := strconv.ParseFloat(config.AlarmValue, 64)
			if err == nil {
				return val > threshold
			}
		}
	case "analog_low":
		if val, ok := tagValue.(float64); ok {
			threshold, err := strconv.ParseFloat(config.AlarmValue, 64)
			if err == nil {
				return val < threshold
			}
		}
	}
	return false
}

func (am *AlarmManager) trackStateDuration(config AlarmConfig, tagValue interface{}, timestamp time.Time) {
	key := fmt.Sprintf("%s:%s", config.TopicName, config.TagName)

	// Get or create state tracker
	tracker, exists := am.stateTrackers[key]
	if !exists {
		// Initialize tracker - determine initial state
		currentState := am.getStateFromValue(tagValue)
		tracker = &StateTracker{
			LastChange:   timestamp,
			LastValue:    tagValue,
			CurrentState: currentState,
		}

		// If starting in high/active state, store pending event (no logging yet)
		if currentState {
			localTime := toLocalTime(timestamp)
			tracker.PendingEvent = &PendingStateEvent{
				Date:      localTime.Format("2006-01-02"),
				TopicName: config.TopicName,
				TagName:   config.TagName,
				Message:   config.Message,
				OnTime:    timestamp,
			}
			log.Printf("🔄 STATE ON [%s]: %s went HIGH at %s (stored in memory)", config.TopicName, config.TagName, localTime.Format("15:04:05"))
		}

		am.stateTrackers[key] = tracker
		return
	}

	// Convert tag value to boolean state
	currentState := am.getStateFromValue(tagValue)
	previousState := tracker.CurrentState

	if currentState != previousState {
		// State changed
		if currentState {
			// Going HIGH/ACTIVE (Store in memory, no logging yet)
			localTime := toLocalTime(timestamp)
			tracker.PendingEvent = &PendingStateEvent{
				Date:      localTime.Format("2006-01-02"),
				TopicName: config.TopicName,
				TagName:   config.TagName,
				Message:   config.Message,
				OnTime:    timestamp,
			}
			log.Printf("🔄 STATE ON [%s]: %s went HIGH at %s (stored in memory)", config.TopicName, config.TagName, localTime.Format("15:04:05"))

		} else {
			// Going LOW/INACTIVE - Write complete event to CSV
			if tracker.PendingEvent != nil {
				offTime := timestamp
				duration := offTime.Sub(tracker.PendingEvent.OnTime)

				if duration > 0 {
					tracker.TotalDuration += duration
					tracker.OccurrenceCount++

					log.Printf("🕒 COMPLETE EVENT [%s]: %s was HIGH for %v (Occurrence #%d, Total: %v)",
						config.TopicName, config.TagName, duration.Round(time.Second),
						tracker.OccurrenceCount, tracker.TotalDuration.Round(time.Second))

					// Log complete event with all details
					am.logCompleteStateEvent(tracker.PendingEvent, offTime, duration)
				}

				// Clear pending event
				tracker.PendingEvent = nil
			}
		}

		// Update tracker
		tracker.LastValue = tagValue
		tracker.LastChange = timestamp
		tracker.CurrentState = currentState
	}
}

func (am *AlarmManager) getStateFromValue(tagValue interface{}) bool {
	if val, ok := tagValue.(float64); ok {
		return val == 1
	} else if val, ok := tagValue.(bool); ok {
		return val
	}
	return false
}

func (am *AlarmManager) logCompleteStateEvent(pendingEvent *PendingStateEvent, offTime time.Time, duration time.Duration) {
	am.logMutex.Lock()
	defer am.logMutex.Unlock()

	// Convert times to local timezone
	localOnTime := toLocalTime(pendingEvent.OnTime)
	localOffTime := toLocalTime(offTime)

	// Write to database first
	stateTransition := &database.StateTransition{
		Date:            pendingEvent.Date,
		PLC:             pendingEvent.TopicName,
		TagName:         pendingEvent.TagName,
		Message:         pendingEvent.Message,
		OnTime:          pendingEvent.OnTime,
		OffTime:         offTime,
		DurationSeconds: duration.Seconds(),
	}

	if err := am.db.InsertStateTransition(stateTransition); err != nil {
		log.Printf("Error writing to database: %v", err)
	} else if am.verbose {
		log.Printf("💾 DATABASE: %s %s event stored in database (ID: %d)",
			pendingEvent.TopicName, pendingEvent.TagName, stateTransition.ID)
	}

	// Continue with CSV logging for backward compatibility
	// Create log file path - one file per PLC per day
	logFileName := fmt.Sprintf("%s_state_transitions_%s.csv", pendingEvent.TopicName, pendingEvent.Date)
	logFilePath := filepath.Join(am.logDir, logFileName)

	// Check if file exists to determine if we need to write headers
	fileExists := true
	if _, err := os.Stat(logFilePath); os.IsNotExist(err) {
		fileExists = false
	}

	// Open file in append mode
	file, err := os.OpenFile(logFilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Printf("Error opening log file %s: %v", logFilePath, err)
		return
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header if new file
	if !fileExists {
		header := []string{"date", "on_time", "off_time", "duration_seconds", "plc", "tag_name", "message"}
		if err := writer.Write(header); err != nil {
			log.Printf("Error writing header to log file: %v", err)
			return
		}
	}

	// Create complete record
	record := []string{
		pendingEvent.Date,
		localOnTime.Format("15:04:05"),
		localOffTime.Format("15:04:05"),
		fmt.Sprintf("%.2f", duration.Seconds()),
		pendingEvent.TopicName,
		pendingEvent.TagName,
		pendingEvent.Message,
	}

	if err := writer.Write(record); err != nil {
		log.Printf("Error writing to log file: %v", err)
		return
	}

	if am.verbose {
		log.Printf("📝 CSV LOG: %s %s complete event logged to %s", pendingEvent.TopicName, pendingEvent.TagName, logFileName)
	}
}

func (am *AlarmManager) reportCurrentDurations() {
	for key, tracker := range am.stateTrackers {
		if tracker.CurrentState {
			currentDuration := time.Since(tracker.LastChange)
			log.Printf("📊 CURRENT STATE [%s]: Active for %v (Total: %v, Occurrences: %d)",
				key, currentDuration.Round(time.Second),
				tracker.TotalDuration.Round(time.Second), tracker.OccurrenceCount)
		}
	}
}

func (am *AlarmManager) processAlarm(config AlarmConfig, tagValue interface{}, timestamp time.Time) {
	log.Printf("🚨 ALARM [%s]: %s", config.Priority, config.Message)
	log.Printf("   Topic: %s | Tag: %s | Value: %v | Time: %s",
		config.TopicName, config.TagName, tagValue, toLocalTime(timestamp).Format("15:04:05"))

	// Create alarm record for database
	alarm := &database.Alarm{
		PLC:       config.TopicName,
		TagName:   config.TagName,
		AlarmType: config.AlarmType,
		Priority:  config.Priority,
		Message:   config.Message,
		Value:     fmt.Sprintf("%v", tagValue),
		AlarmTime: timestamp,
		IsActive:  true,
	}

	// Insert alarm into database
	if err := am.db.InsertAlarm(alarm); err != nil {
		log.Printf("Error writing alarm to database: %v", err)
	} else if am.verbose {
		log.Printf("💾 ALARM DATABASE: Alarm ID %d stored for %s:%s",
			alarm.ID, config.TopicName, config.TagName)
	}

	// Publish alarm notification to NATS for real-time updates
	am.publishAlarmNotification(alarm)

	// TODO: Add email notifications, etc.
	// TODO: Implement alarm delay logic
}

func (am *AlarmManager) publishAlarmNotification(alarm *database.Alarm) {
	// Create alarm notification message
	notification := map[string]interface{}{
		"type":       "new_alarm",
		"id":         alarm.ID,
		"plc":        alarm.PLC,
		"tag_name":   alarm.TagName,
		"alarm_type": alarm.AlarmType,
		"priority":   alarm.Priority,
		"message":    alarm.Message,
		"value":      alarm.Value,
		"alarm_time": alarm.AlarmTime,
		"is_active":  alarm.IsActive,
		"created_at": alarm.CreatedAt,
	}

	// Publish to NATS alarm notifications topic
	notificationData, err := json.Marshal(notification)
	if err != nil {
		log.Printf("Error marshaling alarm notification: %v", err)
		return
	}

	subject := "alarm.notification"
	err = am.natsConn.Publish(subject, notificationData)
	if err != nil {
		log.Printf("Error publishing alarm notification to NATS: %v", err)
	} else if am.verbose {
		log.Printf("📡 ALARM BROADCAST: Published notification for alarm ID %d to %s", alarm.ID, subject)
	}
}

// handleProductionData processes production data from PCH01 PLC
func (am *AlarmManager) handleProductionData(data PLCData) {
	// Check if we should save production snapshot (every 5 minutes)
	now := time.Now()
	if now.Sub(am.lastProductionSave) >= am.productionSaveInterval {
		am.saveCurrentProduction(data, now)
		am.lastProductionSave = now
	}

	// Check for Shift_Day changes (report generation at 07:00)
	if shiftDay, exists := data.Tags["Shift_Day"]; exists {
		if currentShiftDay, ok := shiftDay.(float64); ok {
			shiftDayInt := int(currentShiftDay)

			// Detect shift day change (report generation trigger)
			if am.lastShiftDay != 0 && am.lastShiftDay != shiftDayInt {
				log.Printf("🕐 SHIFT CHANGE DETECTED: Shift_Day changed from %d to %d - generating production report", am.lastShiftDay, shiftDayInt)
				am.generateDailyProductionReport(am.lastShiftDay, data, now)
			}

			am.lastShiftDay = shiftDayInt
		}
	}
}

// saveCurrentProduction stores a production snapshot for real-time monitoring
func (am *AlarmManager) saveCurrentProduction(data PLCData, timestamp time.Time) {
	// Get current Shift_Day
	shiftDayValue, exists := data.Tags["Shift_Day"]
	if !exists {
		return
	}
	shiftDay, ok := shiftDayValue.(float64)
	if !ok {
		return
	}
	shiftDayInt := int(shiftDay)

	// Build current production snapshot
	currentProd := &database.CurrentProduction{
		Timestamp:     timestamp,
		ShiftDayIndex: shiftDayInt,
	}

	// VP1 Day Shift Data
	if val, exists := data.Tags[fmt.Sprintf("VP1_DS_Running_Time[%d]", shiftDayInt)]; exists {
		if runtime, ok := val.(float64); ok {
			currentProd.VP1_DayShiftRuntime = int(runtime)
		}
	}
	if val, exists := data.Tags[fmt.Sprintf("VP1_DS_Stopped_Time[%d]", shiftDayInt)]; exists {
		if downtime, ok := val.(float64); ok {
			currentProd.VP1_DayShiftDowntime = int(downtime)
		}
	}
	if val, exists := data.Tags[fmt.Sprintf("VP1_DS_Total_Pouch_Count[%d]", shiftDayInt)]; exists {
		if pouches, ok := val.(float64); ok {
			currentProd.VP1_DayShiftPouches = int(pouches)
		}
	}

	// VP1 Night Shift Data
	if val, exists := data.Tags[fmt.Sprintf("VP1_NS_Running_Time[%d]", shiftDayInt)]; exists {
		if runtime, ok := val.(float64); ok {
			currentProd.VP1_NightShiftRuntime = int(runtime)
		}
	}
	if val, exists := data.Tags[fmt.Sprintf("VP1_NS_Stopped_Time[%d]", shiftDayInt)]; exists {
		if downtime, ok := val.(float64); ok {
			currentProd.VP1_NightShiftDowntime = int(downtime)
		}
	}
	if val, exists := data.Tags[fmt.Sprintf("VP1_NS_Total_Pouch_Count[%d]", shiftDayInt)]; exists {
		if pouches, ok := val.(float64); ok {
			currentProd.VP1_NightShiftPouches = int(pouches)
		}
	}

	// VP2 Day Shift Data (using VP2_Status_Time arrays)
	if val, exists := data.Tags["VP2_Status_Time[0].ACC"]; exists {
		if runtime, ok := val.(float64); ok {
			currentProd.VP2_DayShiftRuntime = int(runtime / 1000) // Convert milliseconds to seconds
		}
	}
	if val, exists := data.Tags["VP2_Status_Time[1].ACC"]; exists {
		if downtime, ok := val.(float64); ok {
			currentProd.VP2_DayShiftDowntime = int(downtime / 1000) // Convert milliseconds to seconds
		}
	}
	if val, exists := data.Tags[fmt.Sprintf("VP2_DS_Total_Pouch_Count[%d]", shiftDayInt)]; exists {
		if pouches, ok := val.(float64); ok {
			currentProd.VP2_DayShiftPouches = int(pouches)
		}
	}

	// VP2 Night Shift Data (using VP2_Status_Time arrays)
	if val, exists := data.Tags["VP2_Status_Time[6].ACC"]; exists {
		if runtime, ok := val.(float64); ok {
			currentProd.VP2_NightShiftRuntime = int(runtime / 1000) // Convert milliseconds to seconds
		}
	}
	if val, exists := data.Tags["VP2_Status_Time[7].ACC"]; exists {
		if downtime, ok := val.(float64); ok {
			currentProd.VP2_NightShiftDowntime = int(downtime / 1000) // Convert milliseconds to seconds
		}
	}
	if val, exists := data.Tags[fmt.Sprintf("VP2_NS_Total_Pouch_Count[%d]", shiftDayInt)]; exists {
		if pouches, ok := val.(float64); ok {
			currentProd.VP2_NightShiftPouches = int(pouches)
		}
	}

	// Current Equipment States
	if val, exists := data.Tags["VP1_Running"]; exists {
		if state, ok := val.(float64); ok {
			currentProd.VP1_Running = state == 1
		} else if state, ok := val.(bool); ok {
			currentProd.VP1_Running = state
		}
	}
	if val, exists := data.Tags["VP1_Stopped"]; exists {
		if state, ok := val.(float64); ok {
			currentProd.VP1_Stopped = state == 1
		} else if state, ok := val.(bool); ok {
			currentProd.VP1_Stopped = state
		}
	}
	if val, exists := data.Tags["VP2_Running"]; exists {
		if state, ok := val.(float64); ok {
			currentProd.VP2_Running = state == 1
		} else if state, ok := val.(bool); ok {
			currentProd.VP2_Running = state
		}
	}
	if val, exists := data.Tags["VP2_Stopped"]; exists {
		if state, ok := val.(float64); ok {
			currentProd.VP2_Stopped = state == 1
		} else if state, ok := val.(bool); ok {
			currentProd.VP2_Stopped = state
		}
	}

	// Save to database
	if err := am.db.InsertCurrentProduction(currentProd); err != nil {
		log.Printf("Error saving current production data: %v", err)
	} else if am.verbose {
		log.Printf("📊 PRODUCTION SNAPSHOT: Saved current data for Shift_Day %d", shiftDayInt)
	}
}

// generateDailyProductionReport creates a completed production day record
func (am *AlarmManager) generateDailyProductionReport(completedShiftDay int, data PLCData, timestamp time.Time) {
	// Calculate the date for the completed production day
	// Since shift changes at 07:00, subtract time to get previous calendar date
	reportDate := timestamp.Add(-12 * time.Hour).Format("2006-01-02")

	// Build production day record using completed shift day data
	prodDay := &database.ProductionDay{
		Date:          reportDate,
		ShiftDayIndex: completedShiftDay,
		CreatedAt:     timestamp,
	}

	// VP1 Day Shift Totals (final values)
	if val, exists := data.Tags[fmt.Sprintf("VP1_DS_Running_Time[%d]", completedShiftDay)]; exists {
		if runtime, ok := val.(float64); ok {
			prodDay.VP1_DayShiftRuntime = int(runtime)
		}
	}
	if val, exists := data.Tags[fmt.Sprintf("VP1_DS_Stopped_Time[%d]", completedShiftDay)]; exists {
		if downtime, ok := val.(float64); ok {
			prodDay.VP1_DayShiftDowntime = int(downtime)
		}
	}
	if val, exists := data.Tags[fmt.Sprintf("VP1_DS_Total_Pouch_Count[%d]", completedShiftDay)]; exists {
		if pouches, ok := val.(float64); ok {
			prodDay.VP1_DayShiftPouches = int(pouches)
		}
	}

	// VP1 Night Shift Totals (final values)
	if val, exists := data.Tags[fmt.Sprintf("VP1_NS_Running_Time[%d]", completedShiftDay)]; exists {
		if runtime, ok := val.(float64); ok {
			prodDay.VP1_NightShiftRuntime = int(runtime)
		}
	}
	if val, exists := data.Tags[fmt.Sprintf("VP1_NS_Stopped_Time[%d]", completedShiftDay)]; exists {
		if downtime, ok := val.(float64); ok {
			prodDay.VP1_NightShiftDowntime = int(downtime)
		}
	}
	if val, exists := data.Tags[fmt.Sprintf("VP1_NS_Total_Pouch_Count[%d]", completedShiftDay)]; exists {
		if pouches, ok := val.(float64); ok {
			prodDay.VP1_NightShiftPouches = int(pouches)
		}
	}

	// VP2 Production Totals (final values)
	if val, exists := data.Tags[fmt.Sprintf("VP2_DS_Total_Pouch_Count[%d]", completedShiftDay)]; exists {
		if pouches, ok := val.(float64); ok {
			prodDay.VP2_DayShiftPouches = int(pouches)
		}
	}
	if val, exists := data.Tags[fmt.Sprintf("VP2_NS_Total_Pouch_Count[%d]", completedShiftDay)]; exists {
		if pouches, ok := val.(float64); ok {
			prodDay.VP2_NightShiftPouches = int(pouches)
		}
	}

	// Calculate totals and efficiency
	prodDay.TotalRuntime = prodDay.VP1_DayShiftRuntime + prodDay.VP1_NightShiftRuntime
	prodDay.TotalDowntime = prodDay.VP1_DayShiftDowntime + prodDay.VP1_NightShiftDowntime
	prodDay.TotalPouches = prodDay.VP1_DayShiftPouches + prodDay.VP1_NightShiftPouches +
		prodDay.VP2_DayShiftPouches + prodDay.VP2_NightShiftPouches

	// Calculate efficiency (runtime out of 24 hours = 86400 seconds)
	if prodDay.TotalRuntime > 0 {
		prodDay.EfficiencyPercent = (float64(prodDay.TotalRuntime) / 86400.0) * 100.0
	}

	// Calculate production rate (pouches per hour)
	if prodDay.TotalRuntime > 0 {
		runtimeHours := float64(prodDay.TotalRuntime) / 3600.0
		prodDay.PouchesPerHour = float64(prodDay.TotalPouches) / runtimeHours
	}

	// Save completed production day
	if err := am.db.InsertProductionDay(prodDay); err != nil {
		log.Printf("Error saving production day report: %v", err)
	} else {
		log.Printf("📊 PRODUCTION REPORT GENERATED: %s (Shift_Day %d) - %d pouches, %.1f%% efficiency",
			reportDate, completedShiftDay, prodDay.TotalPouches, prodDay.EfficiencyPercent)
	}

	// Cleanup old current production snapshots to save space
	if err := am.db.CleanupCurrentProduction(); err != nil {
		log.Printf("Warning: Failed to cleanup old production snapshots: %v", err)
	}
}
