package engine

import (
	"context"
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"flowmeter_publisher/pkg/config"
	"github.com/nats-io/nats.go"
)

// Tag represents a single tag configuration
type Tag struct {
	Name      string
	DataType  string
	Enabled   bool
	Value     interface{}
	LastError string
}

// Publisher manages PLC reading and NATS publishing
type Publisher struct {
	config       *config.Config
	tags         map[string]*Tag
	natsConn     *nats.Conn
	mu            sync.RWMutex
	lastPublish   time.Time
	publishCount  int64
	errorCount    int64
}

// NewPublisher creates a new Publisher instance
func NewPublisher(cfg *config.Config) (*Publisher, error) {
	p := &Publisher{
		config: cfg,
		tags:   make(map[string]*Tag),
	}

	// Load tags from CSV file
	if err := p.loadTags(cfg.Tags.File); err != nil {
		return nil, fmt.Errorf("failed to load tags: %w", err)
	}

	// Connect to NATS (optional for Phase 1 console-only testing)
	natsConn, err := nats.Connect(cfg.NATS.URL)
	if err != nil {
		log.Printf("⚠ Warning: Failed to connect to NATS at %s: %v", cfg.NATS.URL, err)
		log.Printf("  Publisher will run in CONSOLE-ONLY mode (Phase 1 testing)")
		log.Printf("  For Phase 2, start NATS broker or provide correct broker URL")
	} else {
		p.natsConn = natsConn
		log.Printf("✓ Connected to NATS at %s", cfg.NATS.URL)
	}

	log.Printf("✓ Loaded %d tags from %s", len(p.tags), cfg.Tags.File)

	return p, nil
}

// loadTags loads tag definitions from CSV file
func (p *Publisher) loadTags(filepath string) error {
	file, err := os.Open(filepath)
	if err != nil {
		return fmt.Errorf("cannot open tags file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1 // Allow variable fields

	records, err := reader.ReadAll()
	if err != nil {
		return fmt.Errorf("cannot parse CSV: %w", err)
	}

	if len(records) < 2 {
		return fmt.Errorf("tags file must have header and at least one record")
	}

	// Skip header
	for _, record := range records[1:] {
		if len(record) < 4 {
			continue
		}

		name := strings.TrimSpace(record[0])
		dataType := strings.TrimSpace(record[1])
		enabled := strings.TrimSpace(record[2])
		description := ""
		if len(record) > 3 {
			description = strings.TrimSpace(record[3])
		}

		isEnabled := strings.ToLower(enabled) == "true"

		p.tags[name] = &Tag{
			Name:     name,
			DataType: dataType,
			Enabled:  isEnabled,
			Value:    nil,
		}

		if description != "" {
			log.Printf("  • %s (%s) - %s", name, dataType, description)
		} else {
			log.Printf("  • %s (%s)", name, dataType)
		}
	}

	return nil
}

// Run starts the publisher loop
func (p *Publisher) Run(ctx context.Context) error {
	ticker := time.NewTicker(p.config.Poll.Interval)
	defer ticker.Stop()

	log.Printf("\n╔════════════════════════════════════════════════════════════════════════════╗")
	log.Printf("║  Publisher running - polling every %s                                ║", p.config.Poll.Interval)
	log.Printf("║  Publishing to topic: %s                                             ║", p.config.NATS.Topic)
	log.Printf("╚════════════════════════════════════════════════════════════════════════════╝\n")

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if err := p.publishMetrics(); err != nil {
				log.Printf("ERROR publishing metrics: %v", err)
				p.mu.Lock()
				p.errorCount++
				p.mu.Unlock()
			}
		}
	}
}

// publishMetrics publishes current tag values to NATS
func (p *Publisher) publishMetrics() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Simulate reading flowmeter values (in real implementation, would use gologix/OPC UA)
	// For now, we'll generate test data and log to console
	now := time.Now()

	data := map[string]interface{}{
		"timestamp":    now.Unix(),
		"plc_name":     p.config.PLC.Name,
		"plc_endpoint": p.config.PLC.Endpoint,
		"flowmeters":   map[string]interface{}{},
	}

	flowmeters := data["flowmeters"].(map[string]interface{})

	// Generate test data for each enabled tag
	for tagName, tag := range p.tags {
		if !tag.Enabled {
			continue
		}

		// Simulate reading the tag (would use EtherNet/IP or OPC UA in real implementation)
		testValue := p.generateTestValue(tagName, tag.DataType)
		flowmeters[tagName] = testValue
		tag.Value = testValue
	}

	// Log to console
	p.logFlowmeterData(now, data)

	// Publish to NATS (JSON serialization would happen here in full implementation)
	p.publishCount++
	p.lastPublish = now

	return nil
}

// generateTestValue generates test data for a tag based on its name and type
func (p *Publisher) generateTestValue(tagName string, dataType string) interface{} {
	// Simulate incrementing pulse counters and other realistic test values
	switch {
	case strings.Contains(strings.ToLower(tagName), "pulse"):
		// Pulse counters increment
		return int64(time.Now().Unix() % 1000)

	case strings.Contains(strings.ToLower(tagName), "cnt") || strings.Contains(strings.ToLower(tagName), "count"):
		// Counter values
		return int32((time.Now().Unix() * 42) % 500)

	case strings.Contains(strings.ToLower(tagName), "usage"):
		// Usage totals
		return int32((time.Now().Unix() * 73) % 2000)

	case strings.Contains(strings.ToLower(tagName), "final_setpoint"):
		// Setpoint values
		return int32(100 + (time.Now().Unix()%50))

	case strings.Contains(strings.ToLower(tagName), "complete"):
		// Boolean completion flags
		return (time.Now().Unix() % 3) == 0

	default:
		// Default numeric value
		return int32((time.Now().Unix() * 17) % 1000)
	}
}

// logFlowmeterData logs flowmeter data to console in a readable format
func (p *Publisher) logFlowmeterData(timestamp time.Time, data map[string]interface{}) {
	flowmeters := data["flowmeters"].(map[string]interface{})

	// Format: Every 3 publishes, show full data; every other time, just show a dot
	if p.publishCount%3 == 1 {
		log.Printf("\n┌─────────────────────────────────────────────────────────────────────────────────┐")
		log.Printf("│ 📊 Flowmeter Data Snapshot (Publication #%d)                                    │", p.publishCount)
		log.Printf("├─────────────────────────────────────────────────────────────────────────────────┤")
		log.Printf("│ Timestamp: %s", timestamp.Format("2006-01-02 15:04:05 MST"))
		log.Printf("│ PLC: %s (%s)", data["plc_name"], data["plc_endpoint"])
		log.Printf("│ Tags published: %d", len(flowmeters))
		log.Printf("├─────────────────────────────────────────────────────────────────────────────────┤")

		// Group tags by category
		categories := categorizeMeters(flowmeters)
		for category, tags := range categories {
			log.Printf("│ %s:", category)
			for tagName, value := range tags {
				log.Printf("│   • %-45s = %v", tagName, value)
			}
		}

		log.Printf("├─────────────────────────────────────────────────────────────────────────────────┤")
		log.Printf("│ Total publications: %d | Errors: %d", p.publishCount, p.errorCount)
		log.Printf("└─────────────────────────────────────────────────────────────────────────────────┘")
	} else {
		// Show progress dots
		fmt.Print(".")
	}
}

// categorizeMeters groups flowmeter tags by category
func categorizeMeters(flowmeters map[string]interface{}) map[string]map[string]interface{} {
	categories := make(map[string]map[string]interface{})

	for tagName, value := range flowmeters {
		var category string
		lowerTag := strings.ToLower(tagName)

		switch {
		case strings.Contains(lowerTag, "mixer1"):
			category = "Mixer 1"
		case strings.Contains(lowerTag, "mixer2"):
			category = "Mixer 2"
		case strings.Contains(lowerTag, "mixer3"):
			category = "Mixer 3"
		case strings.Contains(lowerTag, "gravy_tank1"):
			category = "Gravy Tank 1"
		case strings.Contains(lowerTag, "gravy_tank2"):
			category = "Gravy Tank 2"
		case strings.Contains(lowerTag, "main_line"):
			category = "Main Line"
		case strings.Contains(lowerTag, "backup"):
			category = "Backup"
		default:
			category = "Other"
		}

		if categories[category] == nil {
			categories[category] = make(map[string]interface{})
		}
		categories[category][tagName] = value
	}

	return categories
}

// Close closes all connections
func (p *Publisher) Close() error {
	if p.natsConn != nil {
		p.natsConn.Close()
		log.Printf("✓ Closed NATS connection")
	}
	return nil
}
