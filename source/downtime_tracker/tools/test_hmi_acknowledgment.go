package main

import (
	"encoding/json"
	"log"
	"time"

	"github.com/nats-io/nats.go"
)

// PLCData represents the structure of PLC data messages
type PLCData struct {
	Timestamp string                 `json:"timestamp"`
	PLC       string                 `json:"plc"`
	Topic     string                 `json:"topic"`
	Tags      map[string]interface{} `json:"tags"`
}

func main() {
	// Connect to NATS
	nc, err := nats.Connect("nats://10.109.10.8:4222")
	if err != nil {
		log.Fatalf("Failed to connect to NATS: %v", err)
	}
	defer nc.Close()

	log.Println("Connected to NATS server")
	log.Println("Starting HMI acknowledgment simulation test...")
	log.Println()

	// Test Scenario: Supply to Pouch Machine > No Packaging
	// Category: 2, Reason: 10

	// Step 1: Create stoppage (VP1_Stopped = 1)
	log.Println("Step 1: Simulating VP1 stoppage...")
	publishMessage(nc, map[string]interface{}{
		"VP1_Stopped":               true,
		"VP1_Running":               false,
		"VP2_Stopped":               false,
		"VP2_Running":               true,
		"VP1_DownTime_Category":     0,
		"VP1_Downtime_Reason":       0,
		"VP1_Downtime_Acknowledged": false,
		"VP1_HMI_Popup_Trigger":     false,
		"VP2_DownTime_Category":     0,
		"VP2_Downtime_Reason":       0,
		"VP2_Downtime_Acknowledged": false,
		"VP2_HMI_Popup_Trigger":     false,
	})
	log.Println("✅ VP1 stoppage message sent")
	log.Println("   Watch Downtime Tracker logs for: '🛑 STOPPAGE STARTED'")
	log.Println()

	// Wait for backend to process
	time.Sleep(3 * time.Second)

	// Step 2: After 10 minutes, trigger would be set (simulating timer)
	log.Println("Step 2: Simulating 10-minute timer trigger...")
	publishMessage(nc, map[string]interface{}{
		"VP1_Stopped":               true,
		"VP1_Running":               false,
		"VP2_Stopped":               false,
		"VP2_Running":               true,
		"VP1_DownTime_Category":     0,
		"VP1_Downtime_Reason":       0,
		"VP1_Downtime_Acknowledged": false,
		"VP1_HMI_Popup_Trigger":     true, // PLC sets this after 10 minutes
		"VP2_DownTime_Category":     0,
		"VP2_Downtime_Reason":       0,
		"VP2_Downtime_Acknowledged": false,
		"VP2_HMI_Popup_Trigger":     false,
	})
	log.Println("✅ HMI popup trigger set")
	log.Println("   (In real scenario, HMI would display popup now)")
	log.Println()

	time.Sleep(2 * time.Second)

	// Step 3: Operator selects category and reason on HMI
	log.Println("Step 3: Simulating operator selecting category and reason...")
	publishMessage(nc, map[string]interface{}{
		"VP1_Stopped":               true,
		"VP1_Running":               false,
		"VP2_Stopped":               false,
		"VP2_Running":               true,
		"VP1_DownTime_Category":     2,  // Supply to Pouch Machine
		"VP1_Downtime_Reason":       10, // No Packaging
		"VP1_Downtime_Acknowledged": false,
		"VP1_HMI_Popup_Trigger":     true,
		"VP2_DownTime_Category":     0,
		"VP2_Downtime_Reason":       0,
		"VP2_Downtime_Acknowledged": false,
		"VP2_HMI_Popup_Trigger":     false,
	})
	log.Println("✅ Category = 2 (Supply to Pouch Machine)")
	log.Println("✅ Reason = 10 (No Packaging)")
	log.Println()

	time.Sleep(2 * time.Second)

	// Step 4: Operator presses Submit - HMI sets acknowledged flag
	log.Println("Step 4: Simulating operator pressing Submit button...")
	publishMessage(nc, map[string]interface{}{
		"VP1_Stopped":               true,
		"VP1_Running":               false,
		"VP2_Stopped":               false,
		"VP2_Running":               true,
		"VP1_DownTime_Category":     2,     // Supply to Pouch Machine
		"VP1_Downtime_Reason":       10,    // No Packaging
		"VP1_Downtime_Acknowledged": true,  // HMI sets this when Submit pressed
		"VP1_HMI_Popup_Trigger":     false, // PLC clears trigger after acknowledgment
		"VP2_DownTime_Category":     0,
		"VP2_Downtime_Reason":       0,
		"VP2_Downtime_Acknowledged": false,
		"VP2_HMI_Popup_Trigger":     false,
	})
	log.Println("✅ Acknowledged = true")
	log.Println()
	log.Println("🔍 WATCH DOWNTIME TRACKER LOGS FOR:")
	log.Println("   '✅ HMI ACKNOWLEDGMENT: VP1 - Event #XXX acknowledged as 'Supply to Pouch Machine > No Packaging' by Operator'")
	log.Println()

	time.Sleep(3 * time.Second)

	// Wait 30 seconds for minimum stoppage duration
	log.Println("⏳ Waiting 30 seconds (minimum stoppage duration threshold)...")
	for i := 30; i > 0; i-- {
		if i%5 == 0 || i <= 3 {
			log.Printf("   %d seconds remaining...", i)
		}
		time.Sleep(1 * time.Second)
	}
	log.Println("✅ 30-second threshold met - event will be persisted")
	log.Println()

	// Step 5: Machine restarts - all HMI tags reset
	log.Println("Step 5: Simulating machine restart (tags reset)...")
	publishMessage(nc, map[string]interface{}{
		"VP1_Stopped":               false, // Machine running again
		"VP1_Running":               true,
		"VP2_Stopped":               false,
		"VP2_Running":               true,
		"VP1_DownTime_Category":     0, // PLC resets all HMI tags
		"VP1_Downtime_Reason":       0,
		"VP1_Downtime_Acknowledged": false,
		"VP1_HMI_Popup_Trigger":     false,
		"VP2_DownTime_Category":     0,
		"VP2_Downtime_Reason":       0,
		"VP2_Downtime_Acknowledged": false,
		"VP2_HMI_Popup_Trigger":     false,
	})
	log.Println("✅ VP1 restarted, all HMI tags reset to 0/false")
	log.Println("   Watch Downtime Tracker logs for: '▶️ STOPPAGE ENDED'")
	log.Println()

	time.Sleep(2 * time.Second)

	log.Println("═══════════════════════════════════════════════════════════")
	log.Println("TEST COMPLETE!")
	log.Println("═══════════════════════════════════════════════════════════")
	log.Println()
	log.Println("Next Steps:")
	log.Println("1. Check Downtime Tracker logs for HMI acknowledgment message")
	log.Println("2. Query database to verify event was recorded correctly:")
	log.Println()
	log.Println("   cd downtime_tracker/data")
	log.Println("   # Using DB Browser for SQLite or API:")
	log.Println("   curl http://localhost:8083/api/downtime/history?limit=1")
	log.Println()
	log.Println("3. Expected database fields:")
	log.Println("   - acknowledgment_source: 'hmi'")
	log.Println("   - reason_category: 'Supply to Pouch Machine'")
	log.Println("   - reason_detail: 'No Packaging'")
	log.Println("   - operator_name: 'Operator'")
	log.Println()
	log.Println("4. Check Dashboard at http://localhost:8081")
	log.Println("   - Go to Downtime Tracking page")
	log.Println("   - Should see closed event with correct category/reason")
	log.Println()
}

func publishMessage(nc *nats.Conn, tags map[string]interface{}) {
	msg := PLCData{
		Timestamp: time.Now().Format(time.RFC3339),
		PLC:       "PCH01",
		Topic:     "PCH01",
		Tags:      tags,
	}

	data, err := json.Marshal(msg)
	if err != nil {
		log.Printf("Error marshaling message: %v", err)
		return
	}

	if err := nc.Publish("plc.PCH01", data); err != nil {
		log.Printf("Error publishing message: %v", err)
		return
	}

	// Small delay to ensure message is sent
	time.Sleep(100 * time.Millisecond)
}
