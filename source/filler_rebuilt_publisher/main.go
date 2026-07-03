package main

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"flag"
	"io"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gopcua/opcua"
	"github.com/gopcua/opcua/ua"
	natsgo "github.com/nats-io/nats.go"
)

// TagDef holds the definition for a single OPC UA tag loaded from tags.csv.
type TagDef struct {
	Name     string
	NodeID   string
	DataType string
	Enabled  bool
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
	endpoint := flag.String("endpoint", "opc.tcp://10.109.10.8:49320", "OPC UA server endpoint")
	natsURL  := flag.String("nats", "nats://10.109.10.8:4222", "NATS server URL")
	tagsFile := flag.String("tags", "config/tags.csv", "Path to tags CSV file")
	interval := flag.Duration("interval", time.Second, "Poll interval")
	topic    := flag.String("topic", "plc.FillerRebuilt", "NATS publish topic")
	flag.Parse()

	log.Printf("FillerRebuilt Publisher starting")
	log.Printf("OPC UA endpoint : %s", *endpoint)
	log.Printf("NATS URL        : %s", *natsURL)
	log.Printf("Tags file       : %s", *tagsFile)
	log.Printf("Poll interval   : %s", *interval)
	log.Printf("NATS topic      : %s", *topic)

	// --- Load tag definitions ---
	tags, err := loadTags(*tagsFile)
	if err != nil {
		log.Fatalf("Failed to load tags from %s: %v", *tagsFile, err)
	}
	log.Printf("Loaded %d enabled tags", len(tags))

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

	// --- Connect to OPC UA ---
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	client, err := connectOPC(ctx, *endpoint)
	if err != nil {
		log.Fatalf("Failed to connect to OPC UA at %s: %v", *endpoint, err)
	}
	defer client.Close(ctx)
	log.Printf("Connected to OPC UA at %s", *endpoint)

	// --- Signal handling for clean shutdown ---
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	ticker := time.NewTicker(*interval)
	defer ticker.Stop()

	log.Printf("Publishing to NATS topic %s every %s", *topic, *interval)

	for {
		select {
		case <-sigCh:
			log.Printf("Shutdown signal received")
			return

		case <-ticker.C:
			msg, err := pollAndBuild(ctx, client, tags, *topic, *endpoint, *natsURL)
			if err != nil {
				log.Printf("Poll error: %v — attempting OPC UA reconnect", err)
				client.Close(ctx)
				client, err = connectOPC(ctx, *endpoint)
				if err != nil {
					log.Printf("OPC UA reconnect failed: %v — will retry next cycle", err)
				} else {
					log.Printf("OPC UA reconnected")
				}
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

// connectOPC creates and activates an OPC UA session with no security (matching TopServer 6 default).
func connectOPC(ctx context.Context, endpoint string) (*opcua.Client, error) {
	client, err := opcua.NewClient(endpoint, opcua.SecurityMode(ua.MessageSecurityModeNone))
	if err != nil {
		return nil, err
	}
	if err := client.Connect(ctx); err != nil {
		return nil, err
	}
	return client, nil
}

// pollAndBuild reads all enabled tags from OPC UA in a single batch and builds the NATS message.
func pollAndBuild(ctx context.Context, client *opcua.Client, tags []TagDef, topic, endpoint, natsURL string) (*NATSMessage, error) {
	nodeIDs := make([]*ua.ReadValueID, len(tags))
	for i, t := range tags {
		id, err := ua.ParseNodeID(t.NodeID)
		if err != nil {
			return nil, err
		}
		nodeIDs[i] = &ua.ReadValueID{NodeID: id}
	}

	req := &ua.ReadRequest{
		MaxAge:             0,
		TimestampsToReturn: ua.TimestampsToReturnBoth,
		NodesToRead:        nodeIDs,
	}

	resp, err := client.Read(ctx, req)
	if err != nil {
		return nil, err
	}
	if resp.Results == nil || len(resp.Results) != len(tags) {
		return nil, nil
	}

	tagValues := make(map[string]TagValue, len(tags))
	now := time.Now()

	for i, result := range resp.Results {
		tv := TagValue{Timestamp: now}
		if result.Status == ua.StatusOK {
			tv.Quality = "Good"
			tv.Value = extractValue(result.Value)
			if !result.SourceTimestamp.IsZero() {
				tv.Timestamp = result.SourceTimestamp
			}
		} else {
			tv.Quality = "Bad"
			tv.Value = nil
		}
		tagValues[tags[i].Name] = tv
	}

	return &NATSMessage{
		Topic:     topic,
		Timestamp: now,
		Tags:      tagValues,
	}, nil
}

// extractValue unwraps the OPC UA Variant into a plain Go type suitable for JSON marshalling.
func extractValue(v *ua.Variant) interface{} {
	if v == nil {
		return nil
	}
	switch v.Type() {
	case ua.TypeIDBoolean:
		return v.Bool()
	case ua.TypeIDSByte, ua.TypeIDByte:
		return v.Int()
	case ua.TypeIDInt16, ua.TypeIDUint16, ua.TypeIDInt32, ua.TypeIDUint32,
		ua.TypeIDInt64, ua.TypeIDUint64:
		return v.Int()
	case ua.TypeIDFloat:
		return float64(v.Float())
	case ua.TypeIDDouble:
		return v.Float()
	case ua.TypeIDString:
		return v.String()
	default:
		return v.Value()
	}
}

// loadTags reads tag definitions from the CSV file, skipping comment lines and disabled tags.
func loadTags(path string) ([]TagDef, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.Comment = '#'
	r.TrimLeadingSpace = true

	var tags []TagDef
	first := true
	for {
		record, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			// Skip malformed lines
			continue
		}
		// Skip header row
		if first {
			first = false
			if len(record) > 0 && strings.ToLower(strings.TrimSpace(record[0])) == "tag_name" {
				continue
			}
		}
		if len(record) < 4 {
			continue
		}
		enabled := strings.TrimSpace(strings.ToLower(record[3])) == "true"
		if !enabled {
			continue
		}
		tags = append(tags, TagDef{
			Name:     strings.TrimSpace(record[0]),
			NodeID:   strings.TrimSpace(record[1]),
			DataType: strings.TrimSpace(record[2]),
			Enabled:  true,
		})
	}
	return tags, nil
}
