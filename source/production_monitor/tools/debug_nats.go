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

// PLCData represents incoming PLC data from NATS
type PLCData struct {
	PLC       string                 `json:"plc"`
	Timestamp string                 `json:"timestamp"`
	Data      map[string]string      `json:"data"`
	Tags      map[string]interface{} `json:"tags"` // Add alternative field name
}

func main() {
	// Connect to NATS
	nc, err := nats.Connect("nats://10.109.10.8:4222")
	if err != nil {
		log.Fatalf("Failed to connect to NATS: %v", err)
	}
	defer nc.Close()

	log.Println("🔌 Connected to NATS - debugging PCH01 messages")

	// Subscribe to PCH01 data
	_, err = nc.Subscribe("plc.PCH01", func(msg *nats.Msg) {
		fmt.Printf("📥 Raw message: %s\n", string(msg.Data))

		var plcData PLCData
		if err := json.Unmarshal(msg.Data, &plcData); err != nil {
			fmt.Printf("❌ JSON unmarshal error: %v\n", err)
			return
		}

		fmt.Printf("📊 Parsed - PLC: %s, Timestamp: %s\n", plcData.PLC, plcData.Timestamp)
		fmt.Printf("📊 Data field: %d items\n", len(plcData.Data))
		fmt.Printf("📊 Tags field: %d items\n", len(plcData.Tags))

		if len(plcData.Data) > 0 {
			fmt.Println("   Data contents:")
			for k, v := range plcData.Data {
				fmt.Printf("     %s: %s\n", k, v)
			}
		}

		if len(plcData.Tags) > 0 {
			fmt.Println("   Tags contents:")
			for k, v := range plcData.Tags {
				fmt.Printf("     %s: %v\n", k, v)
			}
		}

		fmt.Println("---")
	})

	if err != nil {
		log.Fatalf("Failed to subscribe: %v", err)
	}

	log.Println("🚀 Listening for PCH01 messages. Press Ctrl+C to stop...")

	// Wait for interrupt
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c
	log.Println("👋 Shutting down debug tool...")
}
