package main

import (
	"flag"
	"fmt"
	"log"
	"strings"

	"github.com/lixiangyun/gopcua/client"
)

func main() {
	endpoint := flag.String("endpoint", "10.109.99.100", "PLC IP address or hostname")
	flag.Parse()

	fmt.Printf("╔════════════════════════════════════════════════════════════════╗\n")
	fmt.Printf("║         Flowmeter Tag Discovery Tool                          ║\n")
	fmt.Printf("║         Scanning for water/utility meter tags...              ║\n")
	fmt.Printf("╚════════════════════════════════════════════════════════════════╝\n\n")

	fmt.Printf("Endpoint: %s\n", *endpoint)
	fmt.Printf("Connecting to PLC...\n\n")

	// Connect to OPC UA server on the PLC
	c := client.NewClient(*endpoint)
	err := c.Connect()
	if err != nil {
		log.Fatalf("Failed to connect to %s: %v", *endpoint, err)
	}
	defer c.Close()

	fmt.Printf("✓ Connected successfully!\n\n")
	fmt.Printf("Browsing for utility/meter tags...\n")
	fmt.Printf("────────────────────────────────────────────────────────────────\n\n")

	// Search for tags matching common patterns
	patterns := []string{
		"Water",
		"water",
		"Pulse",
		"pulse",
		"Meter",
		"meter",
		"Flow",
		"flow",
		"Gravy",
		"gravy",
		"Mixer",
		"mixer",
		"Main_Line",
		"BackUp",
	}

	foundTags := make(map[string]bool)

	fmt.Printf("Searching for tags with these patterns:\n")
	for _, p := range patterns {
		fmt.Printf("  • %s\n", p)
	}
	fmt.Printf("\n")

	// Browse the root namespace
	root, err := c.Browse("")
	if err != nil {
		log.Fatalf("Browse error: %v", err)
	}

	fmt.Printf("Found %d root-level items\n\n", len(root))

	// Filter for meter-related tags
	meterTags := []string{}
	for _, item := range root {
		itemName := item.DisplayName
		for _, pattern := range patterns {
			if strings.Contains(itemName, pattern) {
				if !foundTags[itemName] {
					foundTags[itemName] = true
					meterTags = append(meterTags, itemName)
					break
				}
			}
		}
	}

	if len(meterTags) > 0 {
		fmt.Printf("╔════════════════════════════════════════════════════════════════╗\n")
		fmt.Printf("║  FLOWMETER & UTILITY TAGS FOUND                               ║\n")
		fmt.Printf("╚════════════════════════════════════════════════════════════════╝\n\n")
		for i, tag := range meterTags {
			fmt.Printf("%2d. %s\n", i+1, tag)
		}
	} else {
		fmt.Printf("⚠ No utility/meter tags found with these patterns.\n\n")
		fmt.Printf("Showing first 50 available tags:\n")
		for i, item := range root {
			if i >= 50 {
				fmt.Printf("... and %d more tags\n", len(root)-50)
				break
			}
			fmt.Printf("%3d. %s\n", i+1, item.DisplayName)
		}
	}

	fmt.Printf("\n════════════════════════════════════════════════════════════════\n")
	fmt.Printf("Discovery complete. Use the tags above in your publisher config.\n")
}
