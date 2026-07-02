package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"production_monitor/config"
	"production_monitor/database"
)

// Simulate PCH01 production data for testing
func main() {
	fmt.Println("🧪 TESTING PRODUCTION MONITOR WITH MOCK DATA")
	fmt.Println(strings.Repeat("=", 50))

	// Load configuration
	cfg, err := config.LoadProductionConfig("../plc_data/PCH01.csv")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	fmt.Printf("✅ Loaded %d production tags\n", len(cfg.ProductionTags))

	// Initialize database
	db, err := database.New("test_production.db")
	if err != nil {
		log.Fatalf("Failed to init database: %v", err)
	}
	defer db.Close()
	fmt.Println("✅ Database initialized")

	// Create mock production data for Shift_Day 3
	shiftDay := 3
	mockData := map[string]string{
		"Shift_Day":   fmt.Sprintf("%d", shiftDay),
		"VP1_Running": "1",
		"VP2_Running": "1",
		"VP1_Stopped": "0",
		"VP2_Stopped": "0",
		fmt.Sprintf("VP1_DS_Running_Time[%d]", shiftDay):      "38400", // 10.67 hours in seconds
		fmt.Sprintf("VP1_NS_Running_Time[%d]", shiftDay):      "40320", // 11.2 hours in seconds
		fmt.Sprintf("VP1_DS_Total_Pouch_Count[%d]", shiftDay): "12500",
		fmt.Sprintf("VP1_NS_Total_Pouch_Count[%d]", shiftDay): "13200",
		fmt.Sprintf("VP2_DS_Total_Pouch_Count[%d]", shiftDay): "11800",
		fmt.Sprintf("VP2_NS_Total_Pouch_Count[%d]", shiftDay): "12100",
	}

	fmt.Printf("📊 Mock data for Shift_Day %d:\n", shiftDay)
	for key, value := range mockData {
		fmt.Printf("   %s: %s\n", key, value)
	}

	// Process production data (simulate what the main handler does)
	currentProduction := &database.CurrentProduction{
		Timestamp:     time.Now(),
		ShiftDayIndex: shiftDay,
	}

	// Extract production values (simulate extractProductionValues function)
	if val := mockData[fmt.Sprintf("VP1_DS_Running_Time[%d]", shiftDay)]; val != "" {
		if runtime, err := strconv.Atoi(val); err == nil {
			currentProduction.VP1_DayShiftRuntime = runtime
		}
	}
	if val := mockData[fmt.Sprintf("VP1_NS_Running_Time[%d]", shiftDay)]; val != "" {
		if runtime, err := strconv.Atoi(val); err == nil {
			currentProduction.VP1_NightShiftRuntime = runtime
		}
	}
	if val := mockData[fmt.Sprintf("VP1_DS_Total_Pouch_Count[%d]", shiftDay)]; val != "" {
		if count, err := strconv.Atoi(val); err == nil {
			currentProduction.VP1_DayShiftPouches = count
		}
	}
	if val := mockData[fmt.Sprintf("VP1_NS_Total_Pouch_Count[%d]", shiftDay)]; val != "" {
		if count, err := strconv.Atoi(val); err == nil {
			currentProduction.VP1_NightShiftPouches = count
		}
	}
	if val := mockData[fmt.Sprintf("VP2_DS_Total_Pouch_Count[%d]", shiftDay)]; val != "" {
		if count, err := strconv.Atoi(val); err == nil {
			currentProduction.VP2_DayShiftPouches = count
		}
	}
	if val := mockData[fmt.Sprintf("VP2_NS_Total_Pouch_Count[%d]", shiftDay)]; val != "" {
		if count, err := strconv.Atoi(val); err == nil {
			currentProduction.VP2_NightShiftPouches = count
		}
	}

	// Calculate downtime (12 hours per shift)
	daySeconds := 12 * 60 * 60
	currentProduction.VP1_DayShiftDowntime = daySeconds - currentProduction.VP1_DayShiftRuntime
	currentProduction.VP1_NightShiftDowntime = daySeconds - currentProduction.VP1_NightShiftRuntime

	// Equipment states
	currentProduction.VP1_Running = mockData["VP1_Running"] == "1"
	currentProduction.VP2_Running = mockData["VP2_Running"] == "1"
	currentProduction.VP1_Stopped = mockData["VP1_Stopped"] == "1"
	currentProduction.VP2_Stopped = mockData["VP2_Stopped"] == "1"

	// Save production snapshot
	if err := db.InsertCurrentProduction(currentProduction); err != nil {
		log.Fatalf("Failed to save production: %v", err)
	}
	fmt.Println("✅ Production snapshot saved")

	// Generate daily production report (simulate shift change)
	productionDay := &database.ProductionDay{
		Date:                   time.Now().Format("2006-01-02"),
		ShiftDayIndex:          shiftDay,
		VP1_DayShiftRuntime:    currentProduction.VP1_DayShiftRuntime,
		VP1_DayShiftDowntime:   currentProduction.VP1_DayShiftDowntime,
		VP1_DayShiftPouches:    currentProduction.VP1_DayShiftPouches,
		VP1_NightShiftRuntime:  currentProduction.VP1_NightShiftRuntime,
		VP1_NightShiftDowntime: currentProduction.VP1_NightShiftDowntime,
		VP1_NightShiftPouches:  currentProduction.VP1_NightShiftPouches,
		VP2_DayShiftPouches:    currentProduction.VP2_DayShiftPouches,
		VP2_NightShiftPouches:  currentProduction.VP2_NightShiftPouches,
	}

	// Calculate totals and efficiency
	productionDay.TotalRuntime = productionDay.VP1_DayShiftRuntime + productionDay.VP1_NightShiftRuntime
	productionDay.TotalDowntime = productionDay.VP1_DayShiftDowntime + productionDay.VP1_NightShiftDowntime
	productionDay.TotalPouches = productionDay.VP1_DayShiftPouches + productionDay.VP1_NightShiftPouches +
		productionDay.VP2_DayShiftPouches + productionDay.VP2_NightShiftPouches

	// Calculate efficiency (runtime / 24 hours)
	totalDaySeconds := 24 * 60 * 60
	if totalDaySeconds > 0 {
		productionDay.EfficiencyPercent = (float64(productionDay.TotalRuntime) / float64(totalDaySeconds)) * 100
	}

	// Calculate production rate (pouches per hour)
	if productionDay.TotalRuntime > 0 {
		productionDay.PouchesPerHour = float64(productionDay.TotalPouches) / (float64(productionDay.TotalRuntime) / 3600)
	}

	// Save production day report
	if err := db.InsertProductionDay(productionDay); err != nil {
		log.Fatalf("Failed to save production day: %v", err)
	}

	fmt.Println("✅ Daily production report saved")
	fmt.Println("\n📈 PRODUCTION SUMMARY:")
	fmt.Printf("   Date: %s | Shift_Day: %d\n", productionDay.Date, productionDay.ShiftDayIndex)
	fmt.Printf("   Total Runtime: %d seconds (%.1f hours)\n", productionDay.TotalRuntime, float64(productionDay.TotalRuntime)/3600)
	fmt.Printf("   Total Downtime: %d seconds (%.1f hours)\n", productionDay.TotalDowntime, float64(productionDay.TotalDowntime)/3600)
	fmt.Printf("   Efficiency: %.1f%%\n", productionDay.EfficiencyPercent)
	fmt.Printf("   Total Pouches: %d\n", productionDay.TotalPouches)
	fmt.Printf("   Production Rate: %.1f pouches/hour\n", productionDay.PouchesPerHour)
	fmt.Printf("   VP1 (Day): %d pouches in %.1f hours\n", productionDay.VP1_DayShiftPouches, float64(productionDay.VP1_DayShiftRuntime)/3600)
	fmt.Printf("   VP1 (Night): %d pouches in %.1f hours\n", productionDay.VP1_NightShiftPouches, float64(productionDay.VP1_NightShiftRuntime)/3600)
	fmt.Printf("   VP2 (Day): %d pouches\n", productionDay.VP2_DayShiftPouches)
	fmt.Printf("   VP2 (Night): %d pouches\n", productionDay.VP2_NightShiftPouches)

	// Test data retrieval
	fmt.Println("\n🔍 TESTING DATA RETRIEVAL:")

	// Get current production
	current, err := db.GetCurrentProduction()
	if err != nil {
		log.Printf("Error getting current production: %v", err)
	} else if current != nil {
		fmt.Printf("✅ Current production retrieved: Shift_Day %d at %s\n", current.ShiftDayIndex, current.Timestamp.Format("15:04:05"))
	}

	// Get production days
	today := time.Now().Format("2006-01-02")
	days, err := db.GetProductionDays(today, today)
	if err != nil {
		log.Printf("Error getting production days: %v", err)
	} else {
		fmt.Printf("✅ Retrieved %d production day records\n", len(days))
	}

	fmt.Println("\n🎉 PRODUCTION MONITOR TEST COMPLETED SUCCESSFULLY!")
}
