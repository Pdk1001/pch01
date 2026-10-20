package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/nats-io/nats.go"
)

// FlowmeterData represents a message from the publisher
type FlowmeterData struct {
	Timestamp   string            `json:"timestamp"`
	PLCName     string            `json:"plc_name"`
	PLCEndpoint string            `json:"plc_endpoint"`
	Flowmeters  map[string]interface{} `json:"flowmeters"`
}

func main() {
	// Connect to NATS
	nc, err := nats.Connect("nats://localhost:4222")
	if err != nil {
		log.Fatalf("Failed to connect to NATS: %v", err)
	}
	defer nc.Close()

	log.Println("✓ Connected to NATS broker")

	// Subscribe to flowmeter topic
	topic := "plc.utilities.flowmeters"
	messageCount := 0
	errorCount := 0

	log.Printf("📊 Subscribing to topic: %s\n", topic)
	log.Println("Press Ctrl+C to stop...\n")

	sub, err := nc.Subscribe(topic, func(msg *nats.Msg) {
		messageCount++
		
		// Parse JSON message
		var data FlowmeterData
		if err := json.Unmarshal(msg.Data, &data); err != nil {
			errorCount++
			log.Printf("❌ Message #%d - Failed to parse JSON: %v", messageCount, err)
			return
		}

		// Display message details
		fmt.Printf("┌─────────────────────────────────────────────────────────────────┐\n")
		fmt.Printf("│ 📨 Message #%d Received                                        │\n", messageCount)
		fmt.Printf("├─────────────────────────────────────────────────────────────────┤\n")
		fmt.Printf("│ Timestamp: %s\n", data.Timestamp)
		fmt.Printf("│ PLC: %s (%s)\n", data.PLCName, data.PLCEndpoint)
		fmt.Printf("│ Tags received: %d\n", len(data.Flowmeters))
		fmt.Printf("│\n")

		// Show a few sample tags
		count := 0
		for key, value := range data.Flowmeters {
			if count < 5 {
				fmt.Printf("│ %s = %v\n", key, value)
				count++
			}
		}
		if len(data.Flowmeters) > 5 {
			fmt.Printf("│ ... and %d more tags\n", len(data.Flowmeters)-5)
		}
		fmt.Printf("└─────────────────────────────────────────────────────────────────┘\n\n")
	})

	if err != nil {
		log.Fatalf("Failed to subscribe: %v", err)
	}
	defer sub.Unsubscribe()

	// Signal handling
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	// Wait for signal
	<-sigCh

	fmt.Printf("\n╔═════════════════════════════════════════════════════════════════╗\n")
	fmt.Printf("║ Subscriber Summary                                              ║\n")
	fmt.Printf("╠═════════════════════════════════════════════════════════════════╣\n")
	fmt.Printf("║ Total messages received: %d                                     ║\n", messageCount)
	fmt.Printf("║ Parse errors: %d                                               ║\n", errorCount)
	fmt.Printf("║ Success rate: %.1f%%                                             ║\n", float64(messageCount-errorCount)/float64(messageCount)*100)
	fmt.Printf("╚═════════════════════════════════════════════════════════════════╝\n")
}
