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
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/danomagnum/gologix"
	natsgo "github.com/nats-io/nats.go"
)

// TagDef holds the definition for a single ControlLogix tag loaded from tags.csv.
type TagDef struct {
	Name             string
	ControlLogixPath string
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

const (
	// ChunkSize is the number of tags to read in each batch to avoid OPC UA timeouts
	ChunkSize = 100
)

func main() {
	plcIP := flag.String("plc", "192.168.1.113", "PLC IP address (EtherNet/IP)")
	natsURL := flag.String("nats", "nats://10.109.10.8:4222", "NATS server URL")
	tagsFile := flag.String("tags", "config/tags.csv", "Path to tags CSV file")
	interval := flag.Duration("interval", time.Second, "Poll interval")
	topic := flag.String("topic", "plc.HMPS", "NATS publish topic")
	flag.Parse()

	log.Printf("HMPS EtherNet/IP Publisher starting")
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

	// --- Connect to PLC via EtherNet/IP ---
	client := gologix.NewClient(*plcIP)
	if err := client.Connect(); err != nil {
		log.Fatalf("Failed to connect to PLC at %s: %v", *plcIP, err)
	}
	defer client.Disconnect()
	log.Printf("Connected to PLC at %s", *plcIP)

	// --- Signal handling for clean shutdown ---
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	ticker := time.NewTicker(*interval)
	defer ticker.Stop()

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

		if lineno == 1 {
			continue
		}
		if len(record) < 4 {
			continue
		}

		enabledStr := strings.TrimSpace(record[3])
		enabled := strings.ToLower(enabledStr) == "true" || enabledStr == "1" || enabledStr == "yes"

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

// boolArraySize parses a "BoolArrayN" data type (N a multiple of 32).
func boolArraySize(dataType string) (int, bool) {
	const prefix = "boolarray"
	dt := strings.ToLower(dataType)
	if !strings.HasPrefix(dt, prefix) {
		return 0, false
	}
	n, err := strconv.Atoi(dt[len(prefix):])
	if err != nil || n <= 0 || n%32 != 0 {
		return 0, false
	}
	return n, true
}

// readBoolArray reads a BOOL[n] as n/32 words and publishes each bit as
// "<name>[i]", e.g. FAULTS.F[37].
func readBoolArray(client *gologix.Client, tag TagDef, n int, msg *NATSMessage) {
	words := make([]uint32, n/32)
	err := client.Read(tag.ControlLogixPath, words)
	if err != nil {
		log.Printf("BOOL array %s read error: %v", tag.ControlLogixPath, err)
	}
	for i := 0; i < n; i++ {
		tv := TagValue{Quality: "Bad", Timestamp: msg.Timestamp}
		if err == nil {
			tv.Value = words[i/32]&(1<<uint(i%32)) != 0
			tv.Quality = "Good"
		}
		msg.Tags[fmt.Sprintf("%s[%d]", tag.Name, i)] = tv
	}
}

// pollAndBuild reads tags from the PLC via EtherNet/IP in chunks and builds the NATS message.
func pollAndBuild(topic string, tags []TagDef, client *gologix.Client) (*NATSMessage, error) {
	msg := &NATSMessage{
		Topic:     topic,
		Timestamp: time.Now(),
		Tags:      make(map[string]TagValue),
	}

	// BOOL arrays are read separately as packed 32-bit words, because gologix
	// cannot read single BOOL array elements; scalar tags go through ReadMulti.
	scalars := make([]TagDef, 0, len(tags))
	for _, tag := range tags {
		if n, ok := boolArraySize(tag.DataType); ok {
			readBoolArray(client, tag, n, msg)
		} else {
			scalars = append(scalars, tag)
		}
	}
	tags = scalars

	// Process tags in chunks to avoid OPC UA timeouts
	for i := 0; i < len(tags); i += ChunkSize {
		end := i + ChunkSize
		if end > len(tags) {
			end = len(tags)
		}

		chunk := tags[i:end]
		log.Printf("Reading chunk [%d-%d] of %d tags", i+1, end, len(tags))

		// Build a map of tags for this chunk
		readMap := make(map[string]interface{})
		for _, tag := range chunk {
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

		// Read all tags in this chunk
		err := client.ReadMulti(readMap)
		if err != nil {
			log.Printf("Chunk [%d-%d] read error: %v — skipping chunk", i+1, end, err)
			// Continue with other chunks even if one fails
			continue
		}

		// Map results back to tag definitions
		for _, tag := range chunk {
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
	}

	return msg, nil
}
