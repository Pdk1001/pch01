package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"production_monitor/api"
	"production_monitor/config"
	"production_monitor/database"

	"github.com/nats-io/nats.go"
)

// PLCData represents incoming PLC data from NATS
type PLCData struct {
	PLC       string                 `json:"plc"`
	Timestamp string                 `json:"timestamp"`
	Tags      map[string]interface{} `json:"tags"` // Changed from "data" to "tags" to match PLC monitor output
}

// ProductionMonitor manages production data collection and processing
type ProductionMonitor struct {
	natsConn         *nats.Conn
	db               *database.DB
	config           *config.ProductionConfig
	lastShiftDay     int
	lastSnapshot     time.Time
	snapshotInterval time.Duration
	verbose          bool
}

func main() {
	var (
		natsURL    = flag.String("nats", "nats://localhost:4222", "NATS server URL")
		dbPath     = flag.String("db", "production_v2.db", "SQLite database path")
		configPath = flag.String("config", "../plc_data/PCH01.csv", "Path to PCH01.csv configuration")
		apiPort    = flag.String("port", "8082", "API server port")
		verbose    = flag.Bool("verbose", false, "Enable verbose logging")
	)
	flag.Parse()

	// Load production configuration
	cfg, err := config.LoadProductionConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	log.Printf("📋 Loaded configuration with %d production tags from %s", len(cfg.ProductionTags), *configPath)
	if *verbose {
		log.Printf("Production tags: %v", cfg.ProductionTags)
	}

	// Initialize database
	db, err := database.New(*dbPath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()
	log.Printf("📊 Database initialized at %s", *dbPath)

	// Connect to NATS
	nc, err := nats.Connect(*natsURL)
	if err != nil {
		log.Fatalf("Failed to connect to NATS: %v", err)
	}
	defer nc.Close()
	log.Printf("🔌 Connected to NATS at %s", *natsURL)

	// Create production monitor
	monitor := &ProductionMonitor{
		natsConn:         nc,
		db:               db,
		config:           cfg,
		lastShiftDay:     -1,
		snapshotInterval: 5 * time.Minute,
		verbose:          *verbose,
	}

	// Subscribe to PCH01 data
	subject := "plc.PCH01"
	_, err = nc.Subscribe(subject, monitor.handlePLCData)
	if err != nil {
		log.Fatalf("Failed to subscribe to %s: %v", subject, err)
	}
	log.Printf("📡 Subscribed to %s for production monitoring", subject)

	// Start periodic tasks
	go monitor.startPeriodicTasks()

	// Start API server
	apiServer := api.NewServer(db)
	mux := http.NewServeMux()
	apiServer.RegisterRoutes(mux)

	httpServer := &http.Server{
		Addr:    ":" + *apiPort,
		Handler: mux,
	}

	go func() {
		log.Printf("🌐 API server starting on port %s", *apiPort)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start API server: %v", err)
		}
	}()

	log.Printf("🚀 Production Monitor started")
	log.Printf("   📡 NATS subscription: plc.PCH01")
	log.Printf("   🌐 API endpoints: http://localhost:%s/api/...", *apiPort)

	// Wait for interrupt signal
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	<-c
	log.Printf("👋 Shutting down Production Monitor...")
}

// handlePLCData processes incoming PLC data messages
func (pm *ProductionMonitor) handlePLCData(msg *nats.Msg) {
	// Debug: Log raw message
	if pm.verbose {
		log.Printf("🔍 Raw NATS message: %s", string(msg.Data))
	}

	var plcData PLCData
	if err := json.Unmarshal(msg.Data, &plcData); err != nil {
		if pm.verbose {
			log.Printf("❌ Failed to unmarshal PLC data: %v", err)
		}
		return
	}

	// Debug: Show parsed structure
	if pm.verbose {
		log.Printf("🔍 Parsed PLCData - PLC: %s, Timestamp: %s, Tags: %d items", plcData.PLC, plcData.Timestamp, len(plcData.Tags))
		for k, v := range plcData.Tags {
			log.Printf("   Tag %s: %v", k, v)
		}
	}

	// Only process PCH01 data
	if plcData.PLC != "PCH01" {
		return
	}

	if pm.verbose {
		log.Printf("📥 Received PCH01 data with %d tags at %s", len(plcData.Tags), plcData.Timestamp)
	}

	// Process production data
	pm.processProductionData(plcData)
}

// processProductionData extracts and processes production-related data
func (pm *ProductionMonitor) processProductionData(plcData PLCData) {
	// Check if Shift_Day tag exists (required for production processing)
	shiftDayVal, hasShiftDay := plcData.Tags[pm.config.ShiftDayTag]
	if !hasShiftDay {
		if pm.verbose {
			log.Printf("⚠️ Shift_Day tag not found in data - skipping production processing")
		}
		return
	}

	shiftDayStr := fmt.Sprintf("%v", shiftDayVal)
	shiftDay, err := strconv.Atoi(shiftDayStr)
	if err != nil {
		if pm.verbose {
			log.Printf("❌ Invalid Shift_Day value: %s", shiftDayStr)
		}
		return
	}

	// Check for Shift_Day change (indicates new production day at 07:00)
	if pm.lastShiftDay != -1 && shiftDay > pm.lastShiftDay {
		log.Printf("🔄 SHIFT CHANGE DETECTED: %d -> %d (07:00 boundary)", pm.lastShiftDay, shiftDay)

		// Wait 10 seconds for PLC to finalize previous day's arrays
		log.Printf("⏳ Waiting 10 seconds for PLC to finalize arrays...")
		time.Sleep(10 * time.Second)

		// Generate report for COMPLETED day (previous index = new Shift_Day - 1)
		completedIndex := shiftDay - 1
		pm.generateDailyProductionReport(completedIndex, plcData)
	}
	pm.lastShiftDay = shiftDay

	// Save production snapshot every 5 minutes
	now := time.Now()
	if now.Sub(pm.lastSnapshot) >= pm.snapshotInterval {
		pm.saveProductionSnapshot(plcData, shiftDay)
		pm.lastSnapshot = now
	}
}

// saveProductionSnapshot saves current production data to database
func (pm *ProductionMonitor) saveProductionSnapshot(plcData PLCData, shiftDay int) {
	currentProduction := &database.CurrentProduction{
		Timestamp:     time.Now(),
		ShiftDayIndex: shiftDay,
	}

	// Extract production values from PLC data
	pm.extractProductionValues(plcData.Tags, currentProduction)

	// Save to database
	if err := pm.db.InsertCurrentProduction(currentProduction); err != nil {
		log.Printf("❌ Failed to save production snapshot: %v", err)
		return
	}

	log.Printf("📊 PRODUCTION SNAPSHOT: Saved data for Shift_Day %d (VP1: %s, VP2: %s)",
		shiftDay,
		pm.getEquipmentStatus("VP1", currentProduction.VP1_Running, currentProduction.VP1_Stopped),
		pm.getEquipmentStatus("VP2", currentProduction.VP2_Running, currentProduction.VP2_Stopped))

	if pm.verbose {
		log.Printf("   VP1 Day: %d pouches, %ds runtime | Night: %d pouches, %ds runtime",
			currentProduction.VP1_DayShiftPouches, currentProduction.VP1_DayShiftRuntime,
			currentProduction.VP1_NightShiftPouches, currentProduction.VP1_NightShiftRuntime)
		log.Printf("   VP2 Day: %d pouches | Night: %d pouches",
			currentProduction.VP2_DayShiftPouches, currentProduction.VP2_NightShiftPouches)
	}
}

// extractProductionValues extracts production values from raw PLC data
func (pm *ProductionMonitor) extractProductionValues(data map[string]interface{}, cp *database.CurrentProduction) {
	// Current Shift_Day index for accessing array tags
	currentIndex := cp.ShiftDayIndex

	// VP1 Day Shift - Use Array Tags (milliseconds converted to seconds)
	if val, exists := data[fmt.Sprintf("VP1_DS_Running_Time[%d]", currentIndex)]; exists {
		valStr := fmt.Sprintf("%v", val)
		if runtimeMs, err := strconv.Atoi(valStr); err == nil {
			cp.VP1_DayShiftRuntime = runtimeMs / 1000 // Convert milliseconds to seconds
		}
	}

	if val, exists := data[fmt.Sprintf("VP1_DS_Stopped_Time[%d]", currentIndex)]; exists {
		valStr := fmt.Sprintf("%v", val)
		if downtimeMs, err := strconv.Atoi(valStr); err == nil {
			cp.VP1_DayShiftDowntime = downtimeMs / 1000 // Convert milliseconds to seconds
		}
	}

	if val, exists := data[fmt.Sprintf("VP1_DS_Total_Pouch_Count[%d]", currentIndex)]; exists {
		valStr := fmt.Sprintf("%v", val)
		if count, err := strconv.Atoi(valStr); err == nil {
			cp.VP1_DayShiftPouches = count
		}
	}

	// VP1 Night Shift - Use Array Tags (milliseconds converted to seconds)
	if val, exists := data[fmt.Sprintf("VP1_NS_Running_Time[%d]", currentIndex)]; exists {
		valStr := fmt.Sprintf("%v", val)
		if runtimeMs, err := strconv.Atoi(valStr); err == nil {
			cp.VP1_NightShiftRuntime = runtimeMs / 1000 // Convert milliseconds to seconds
		}
	}

	if val, exists := data[fmt.Sprintf("VP1_NS_Stopped_Time[%d]", currentIndex)]; exists {
		valStr := fmt.Sprintf("%v", val)
		if downtimeMs, err := strconv.Atoi(valStr); err == nil {
			cp.VP1_NightShiftDowntime = downtimeMs / 1000 // Convert milliseconds to seconds
		}
	}

	if val, exists := data[fmt.Sprintf("VP1_NS_Total_Pouch_Count[%d]", currentIndex)]; exists {
		valStr := fmt.Sprintf("%v", val)
		if count, err := strconv.Atoi(valStr); err == nil {
			cp.VP1_NightShiftPouches = count
		}
	}

	// VP2 Day Shift - Timer tags for runtime/downtime (milliseconds -> seconds), Array tags for pouches
	if val, exists := data["VP2_DS_Running_Timer.ACC"]; exists {
		valStr := fmt.Sprintf("%v", val)
		if runtimeMs, err := strconv.Atoi(valStr); err == nil {
			cp.VP2_DayShiftRuntime = runtimeMs / 1000 // Convert milliseconds to seconds
		}
	}

	if val, exists := data["VP2_DS_Stopped_Timer.ACC"]; exists {
		valStr := fmt.Sprintf("%v", val)
		if downtimeMs, err := strconv.Atoi(valStr); err == nil {
			cp.VP2_DayShiftDowntime = downtimeMs / 1000 // Convert milliseconds to seconds
		}
	}

	if val, exists := data[fmt.Sprintf("VP2_DS_Total_Pouch_Count[%d]", currentIndex)]; exists {
		valStr := fmt.Sprintf("%v", val)
		if count, err := strconv.Atoi(valStr); err == nil {
			cp.VP2_DayShiftPouches = count
		}
	}

	// VP2 Night Shift - Timer tags for runtime/downtime (milliseconds -> seconds), Array tags for pouches
	if val, exists := data["VP2_NS_Running_Timer.ACC"]; exists {
		valStr := fmt.Sprintf("%v", val)
		if runtimeMs, err := strconv.Atoi(valStr); err == nil {
			cp.VP2_NightShiftRuntime = runtimeMs / 1000 // Convert milliseconds to seconds
		}
	}

	if val, exists := data["VP2_NS_Stopped_Timer.ACC"]; exists {
		valStr := fmt.Sprintf("%v", val)
		if downtimeMs, err := strconv.Atoi(valStr); err == nil {
			cp.VP2_NightShiftDowntime = downtimeMs / 1000 // Convert milliseconds to seconds
		}
	}

	if val, exists := data[fmt.Sprintf("VP2_NS_Total_Pouch_Count[%d]", currentIndex)]; exists {
		valStr := fmt.Sprintf("%v", val)
		if count, err := strconv.Atoi(valStr); err == nil {
			cp.VP2_NightShiftPouches = count
		}
	}

	// Equipment states (these are current states, not historical)
	cp.VP1_Running = pm.getBoolValue(data, "VP1_Running")
	cp.VP1_Stopped = pm.getBoolValue(data, "VP1_Stopped")
	cp.VP2_Running = pm.getBoolValue(data, "VP2_Running")
	cp.VP2_Stopped = pm.getBoolValue(data, "VP2_Stopped")
}

// getBoolValue safely extracts boolean values from string data
func (pm *ProductionMonitor) getBoolValue(data map[string]interface{}, key string) bool {
	val, exists := data[key]
	if !exists {
		return false
	}

	// Handle various boolean representations
	switch v := val.(type) {
	case bool:
		return v
	case string:
		v = strings.ToLower(strings.TrimSpace(v))
		return v == "1" || v == "true" || v == "on"
	case int, int64, float64:
		return fmt.Sprintf("%v", v) == "1"
	default:
		valStr := strings.ToLower(strings.TrimSpace(fmt.Sprintf("%v", val)))
		return valStr == "1" || valStr == "true" || valStr == "on"
	}
}

// getArrayValue extracts integer values from array tags (e.g., "VP1_DS_Running_Time[3]")
func (pm *ProductionMonitor) getArrayValue(tags map[string]interface{}, baseTag string, index int) int {
	tagName := fmt.Sprintf("%s[%d]", baseTag, index)
	if val, exists := tags[tagName]; exists {
		valStr := fmt.Sprintf("%v", val)
		if intVal, err := strconv.Atoi(valStr); err == nil {
			return intVal
		}
	}
	return 0
}

// getTimerValue extracts integer values from timer tags (e.g., "VP2_DS_Running_Timer.ACC")
func (pm *ProductionMonitor) getTimerValue(tags map[string]interface{}, tagName string) int {
	if val, exists := tags[tagName]; exists {
		valStr := fmt.Sprintf("%v", val)
		if intVal, err := strconv.Atoi(valStr); err == nil {
			return intVal
		}
	}
	return 0
}

// getEquipmentStatus returns human-readable equipment status
func (pm *ProductionMonitor) getEquipmentStatus(equipment string, running, stopped bool) string {
	if running && !stopped {
		return "Running"
	} else if stopped && !running {
		return "Stopped"
	} else if running && stopped {
		return "Error" // Both states shouldn't be true
	}
	return "Unknown"
}

// generateDailyProductionReport generates a complete production report for the completed day
func (pm *ProductionMonitor) generateDailyProductionReport(completedIndex int, plcData PLCData) {
	log.Printf("📈 GENERATING DAILY REPORT for Shift_Day %d (using finalized array values)", completedIndex)

	// Create production day report using the completed index from arrays
	productionDay := &database.ProductionDay{
		Date:          time.Now().AddDate(0, 0, -1).Format("2006-01-02"), // Previous day
		ShiftDayIndex: completedIndex,
	}

	// Extract VP1 data from arrays using completed index
	// VP1 arrays are in milliseconds, need to convert to seconds
	productionDay.VP1_DayShiftRuntime = pm.getArrayValue(plcData.Tags, "VP1_DS_Running_Time", completedIndex) / 1000
	productionDay.VP1_DayShiftDowntime = pm.getArrayValue(plcData.Tags, "VP1_DS_Stopped_Time", completedIndex) / 1000
	productionDay.VP1_DayShiftPouches = pm.getArrayValue(plcData.Tags, "VP1_DS_Total_Pouch_Count", completedIndex)

	productionDay.VP1_NightShiftRuntime = pm.getArrayValue(plcData.Tags, "VP1_NS_Running_Time", completedIndex) / 1000
	productionDay.VP1_NightShiftDowntime = pm.getArrayValue(plcData.Tags, "VP1_NS_Stopped_Time", completedIndex) / 1000
	productionDay.VP1_NightShiftPouches = pm.getArrayValue(plcData.Tags, "VP1_NS_Total_Pouch_Count", completedIndex)

	// Extract VP2 pouch counts from arrays
	productionDay.VP2_DayShiftPouches = pm.getArrayValue(plcData.Tags, "VP2_DS_Total_Pouch_Count", completedIndex)
	productionDay.VP2_NightShiftPouches = pm.getArrayValue(plcData.Tags, "VP2_NS_Total_Pouch_Count", completedIndex)

	// Extract VP2 runtime/downtime from arrays (milliseconds converted to seconds)
	productionDay.VP2_DayShiftRuntime = pm.getArrayValue(plcData.Tags, "VP2_DS_Running_Time", completedIndex) / 1000
	productionDay.VP2_DayShiftDowntime = pm.getArrayValue(plcData.Tags, "VP2_DS_Stopped_Time", completedIndex) / 1000
	productionDay.VP2_NightShiftRuntime = pm.getArrayValue(plcData.Tags, "VP2_NS_Running_Time", completedIndex) / 1000
	productionDay.VP2_NightShiftDowntime = pm.getArrayValue(plcData.Tags, "VP2_NS_Stopped_Time", completedIndex) / 1000

	// Calculate totals
	productionDay.TotalRuntime = productionDay.VP1_DayShiftRuntime + productionDay.VP1_NightShiftRuntime +
		productionDay.VP2_DayShiftRuntime + productionDay.VP2_NightShiftRuntime
	productionDay.TotalDowntime = productionDay.VP1_DayShiftDowntime + productionDay.VP1_NightShiftDowntime +
		productionDay.VP2_DayShiftDowntime + productionDay.VP2_NightShiftDowntime
	productionDay.TotalPouches = productionDay.VP1_DayShiftPouches + productionDay.VP1_NightShiftPouches +
		productionDay.VP2_DayShiftPouches + productionDay.VP2_NightShiftPouches

	// Calculate efficiency (runtime / total time)
	totalSeconds := productionDay.TotalRuntime + productionDay.TotalDowntime
	if totalSeconds > 0 {
		productionDay.EfficiencyPercent = (float64(productionDay.TotalRuntime) / float64(totalSeconds)) * 100
	}

	// Calculate production rate (pouches per hour)
	if productionDay.TotalRuntime > 0 {
		productionDay.PouchesPerHour = float64(productionDay.TotalPouches) / (float64(productionDay.TotalRuntime) / 3600)
	}

	// Save to database
	if err := pm.db.InsertProductionDay(productionDay); err != nil {
		log.Printf("❌ Failed to save production day report: %v", err)
		return
	}

	// Log summary
	log.Printf("✅ DAILY REPORT SAVED:")
	log.Printf("   Date: %s | Index: %d | Efficiency: %.1f%% | Total Pouches: %d",
		productionDay.Date, productionDay.ShiftDayIndex, productionDay.EfficiencyPercent, productionDay.TotalPouches)
	log.Printf("   VP1 Runtime: %ds (Day: %ds, Night: %ds) | Pouches: %d",
		productionDay.VP1_DayShiftRuntime+productionDay.VP1_NightShiftRuntime,
		productionDay.VP1_DayShiftRuntime, productionDay.VP1_NightShiftRuntime,
		productionDay.VP1_DayShiftPouches+productionDay.VP1_NightShiftPouches)
	log.Printf("   VP2 Runtime: %ds (Day: %ds, Night: %ds) | Pouches: %d",
		productionDay.VP2_DayShiftRuntime+productionDay.VP2_NightShiftRuntime,
		productionDay.VP2_DayShiftRuntime, productionDay.VP2_NightShiftRuntime,
		productionDay.VP2_DayShiftPouches+productionDay.VP2_NightShiftPouches)
	log.Printf("   Production Rate: %.1f pouches/hour", productionDay.PouchesPerHour)

	// Cleanup old snapshots
	if err := pm.db.CleanupCurrentProduction(); err != nil {
		log.Printf("⚠️ Failed to cleanup old production snapshots: %v", err)
	}
}

// startPeriodicTasks starts background maintenance tasks
func (pm *ProductionMonitor) startPeriodicTasks() {
	// Cleanup old data every hour
	cleanupTicker := time.NewTicker(1 * time.Hour)
	defer cleanupTicker.Stop()

	// Status report every 30 minutes
	statusTicker := time.NewTicker(30 * time.Minute)
	defer statusTicker.Stop()

	for {
		select {
		case <-cleanupTicker.C:
			if err := pm.db.CleanupCurrentProduction(); err != nil {
				log.Printf("⚠️ Cleanup failed: %v", err)
			}

		case <-statusTicker.C:
			pm.printStatusReport()
		}
	}
}

// printStatusReport prints current production monitor status
func (pm *ProductionMonitor) printStatusReport() {
	currentData, err := pm.db.GetCurrentProduction()
	if err != nil || currentData == nil {
		log.Printf("📊 STATUS: No production data available")
		return
	}

	log.Printf("📊 STATUS: Shift_Day %d | VP1: %s | VP2: %s | Last update: %v",
		currentData.ShiftDayIndex,
		pm.getEquipmentStatus("VP1", currentData.VP1_Running, currentData.VP1_Stopped),
		pm.getEquipmentStatus("VP2", currentData.VP2_Running, currentData.VP2_Stopped),
		currentData.Timestamp.Format("15:04:05"))
}
