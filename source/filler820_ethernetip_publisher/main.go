package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/danomagnum/gologix"
	natsgo "github.com/nats-io/nats.go"
)

// TagDef holds the definition for a single ControlLogix tag loaded from tags.csv.
// For EtherNet/IP, we use the tag name directly (e.g., "SEQ_RUN" maps to "Filler_820.Device1.Global.SEQ_Filler820.ST_RUN")
type TagDef struct {
	Name             string
	ControlLogixPath string // The full path in ControlLogix format
	DataType         string
	Enabled          bool
	Description      string
}

// TagValue is the per-tag payload published to NATS as part of the message.
type TagValue struct {
	Value     interface{} `json:"value"`
	Quality   string      `json:"quality"`
	Timestamp time.Time   `json:"timestamp"`
}

// NATSMessage is the JSON envelope published to the NATS topic on every poll cycle.
type NATSMessage struct {
	Topic     string              `json:"topic"`
	Timestamp time.Time           `json:"timestamp"`
	Tags      map[string]TagValue `json:"tags"`
}

func main() {
	plcIP := flag.String("plc", "10.109.99.127", "PLC IP address (EtherNet/IP)")
	natsURL := flag.String("nats", "nats://10.109.10.8:4222", "NATS server URL")
	tagsFile := flag.String("tags", "config/tags.csv", "Path to tags CSV file")
	interval := flag.Duration("interval", time.Second, "Poll interval")
	topic := flag.String("topic", "plc.Filler820", "NATS publish topic")
	flag.Parse()

	log.Printf("Filler820 EtherNet/IP Publisher starting")
	log.Printf("PLC IP      : %s", *plcIP)
	log.Printf("NATS URL    : %s", *natsURL)
	log.Printf("Tags file   : %s", *tagsFile)
	log.Printf("Poll interval: %s", *interval)
	log.Printf("NATS topic  : %s", *topic)

	// --- Load tag definitions ---
	tags, err := loadTags(*tagsFile)
	if err != nil {
		log.Fatalf("Failed to load tags from %s: %v", *tagsFile, err)
	}
	enabledTags := make([]TagDef, 0)
	for _, t := range tags {
		if t.Enabled {
			enabledTags = append(enabledTags, t)
		}
	}
	log.Printf("Loaded %d enabled tags", len(enabledTags))

	// --- Connect to NATS ---
	nc, err := natsgo.Connect(*natsURL,
		natsgo.RetryOnFailedConnect(true),
		natsgo.MaxReconnects(-1),
		natsgo.ReconnectWait(5*time.Second),
		natsgo.DisconnectErrHandler(func(c *natsgo.Conn, err error) {
			log.Printf("NATS disconnected: %v", err)
		}),
		natsgo.ReconnectHandler(func(c *natsgo.Conn) {
			log.Printf("NATS reconnected to %s", c.ConnectedUrl())
		}),
	)
	if err != nil {
		log.Fatalf("Failed to connect to NATS at %s: %v", *natsURL, err)
	}
	defer nc.Close()
	log.Printf("Connected to NATS at %s", nc.ConnectedUrl())

	// --- Signal handling for clean shutdown ---
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	ticker := time.NewTicker(*interval)
	defer ticker.Stop()

	// --- Connect to PLC via EtherNet/IP ---
	client := gologix.NewClient(*plcIP)
	if err := client.Connect(); err != nil {
		log.Fatalf("Failed to connect to PLC at %s: %v", *plcIP, err)
	}
	defer client.Disconnect()
	log.Printf("Connected to PLC at %s", *plcIP)

	// --- Main poll loop ---
	for {
		select {
		case <-sigCh:
			log.Printf("Shutdown signal received")
			return

		case <-ticker.C:
			msg, err := pollAndBuild(*topic, enabledTags, client)
			if err != nil {
				log.Printf("Poll error: %v — will retry next cycle", err)
				continue
			}

			data, err := json.Marshal(msg)
			if err != nil {
				log.Printf("JSON marshal error: %v", err)
				continue
			}

			if err := nc.Publish(*topic, data); err != nil {
				log.Printf("NATS publish error: %v", err)
			}
		}
	}
}

// loadTags reads the tags CSV file and returns enabled tag definitions.
// CSV format: tag_name,controllogix_path,data_type,enabled,description
func loadTags(filepath string) ([]TagDef, error) {
	f, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.Comment = '#'
	r.FieldsPerRecord = -1

	var tags []TagDef
	lineno := 0

	for {
		lineno++
		record, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("CSV read error at line %d: %v", lineno, err)
		}

		// Skip header and empty lines
		if lineno == 1 {
			continue
		}
		if len(record) < 4 {
			continue
		}

		// Parse enabled flag
		enabledStr := strings.TrimSpace(record[3])
		enabled := strings.ToLower(enabledStr) == "true" || enabledStr == "1" || enabledStr == "yes"

		// Description optional
		desc := ""
		if len(record) > 4 {
			desc = strings.TrimSpace(record[4])
		}

		tag := TagDef{
			Name:             strings.TrimSpace(record[0]),
			ControlLogixPath: strings.TrimSpace(record[1]),
			DataType:         strings.TrimSpace(record[2]),
			Enabled:          enabled,
			Description:      desc,
		}

		tags = append(tags, tag)
	}

	return tags, nil
}

// pollAndBuild reads tags from the PLC via EtherNet/IP using gologix and builds the NATS message.
func pollAndBuild(topic string, tags []TagDef, client *gologix.Client) (*NATSMessage, error) {
	msg := &NATSMessage{
		Topic:     topic,
		Timestamp: time.Now(),
		Tags:      make(map[string]TagValue),
	}

	// Build a map of tags to read. Each value needs to be pre-allocated with the correct type.
	readMap := make(map[string]interface{})
	for _, tag := range tags {
		switch strings.ToLower(tag.DataType) {
		case "boolean", "bool":
			readMap[tag.ControlLogixPath] = false
		case "integer", "int", "int16", "dint", "int32":
			readMap[tag.ControlLogixPath] = int32(0)
		case "real", "float", "float32":
			readMap[tag.ControlLogixPath] = float32(0)
		case "dreal", "double", "float64":
			readMap[tag.ControlLogixPath] = float64(0)
		case "string":
			readMap[tag.ControlLogixPath] = ""
		default:
			// Default to interface{} for unknown types
			readMap[tag.ControlLogixPath] = interface{}(nil)
		}
	}

	// Read all tags at once using ReadMulti
	err := client.ReadMulti(readMap)
	if err != nil {
		return nil, fmt.Errorf("PLC read error: %v", err)
	}

	// Map results back to tag definitions
	for _, tag := range tags {
		value, exists := readMap[tag.ControlLogixPath]
		quality := "Good"
		if !exists || value == nil {
			quality = "Bad"
			value = nil
		}

		msg.Tags[tag.Name] = TagValue{
			Value:     value,
			Quality:   quality,
			Timestamp: msg.Timestamp,
		}
	}

	return msg, nil
}
