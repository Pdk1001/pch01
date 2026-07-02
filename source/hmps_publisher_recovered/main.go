package main

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/gopcua/opcua"
	"github.com/gopcua/opcua/ua"
	natsgo "github.com/nats-io/nats.go"
)

// tagConfig holds one row from the tags CSV.
type tagConfig struct {
	TagName     string
	NodeID      string
	DataType    string
	Enabled     bool
	Description string
}

// plcMessage matches the existing NATS payload contract used by the PLC monitor
// so that alarm_manager, downtime_tracker, and dashboard can consume it unchanged.
//
//	{ "timestamp": "...", "plc": "HMPS", "tags": { "CYCLE_STOPPED": true, ... } }
type plcMessage struct {
	Timestamp string                 `json:"timestamp"`
	PLC       string                 `json:"plc"`
	Tags      map[string]interface{} `json:"tags"`
}

func main() {
	endpoint := flag.String("endpoint", "opc.tcp://10.109.10.8:49320", "OPC UA server endpoint URL")
	natsURL := flag.String("nats", "nats://10.109.10.8:4222", "NATS server URL")
	tagCSV := flag.String("tags", "config/tags.csv", "Path to tag configuration CSV")
	interval := flag.Duration("interval", 1*time.Second, "Publish interval (e.g. 1s, 500ms)")
	connectTimeout := flag.Duration("connect-timeout", 30*time.Second, "OPC UA initial connect timeout")
	reconnectDelay := flag.Duration("reconnect-delay", 10*time.Second, "Delay before OPC UA reconnection attempt")
	verbose := flag.Bool("verbose", false, "Log each published message to stdout")
	user := flag.String("user", "", "OPC UA username (optional)")
	pass := flag.String("pass", "", "OPC UA password (optional)")
	flag.Parse()

	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	log.Printf("HMPS Publisher starting — endpoint=%s nats=%s interval=%s", *endpoint, *natsURL, *interval)

	// --- Tag config ---
	resolvedCSV, err := resolveFilePath(*tagCSV)
	if err != nil {
		log.Fatalf("Cannot find tag CSV %q: %v", *tagCSV, err)
	}
	allTags, err := loadTags(resolvedCSV)
	if err != nil {
		log.Fatalf("Load tags from %s: %v", resolvedCSV, err)
	}
	enabledTags := make([]tagConfig, 0, len(allTags))
	for _, t := range allTags {
		if t.Enabled {
			enabledTags = append(enabledTags, t)
		}
	}
	log.Printf("Tag config: %d total, %d enabled (from %s)", len(allTags), len(enabledTags), resolvedCSV)
	if len(enabledTags) == 0 {
		log.Fatal("No enabled tags found — check config/tags.csv")
	}

	// --- NATS ---
	nc, err := natsgo.Connect(*natsURL,
		natsgo.ReconnectWait(5*time.Second),
		natsgo.MaxReconnects(-1),
		natsgo.DisconnectErrHandler(func(_ *natsgo.Conn, err error) {
			if err != nil {
				log.Printf("[NATS] disconnected: %v", err)
			}
		}),
		natsgo.ReconnectHandler(func(nc *natsgo.Conn) {
			log.Printf("[NATS] reconnected to %s", nc.ConnectedUrl())
		}),
	)
	if err != nil {
		log.Fatalf("NATS connect to %s failed: %v", *natsURL, err)
	}
	defer nc.Close()
	log.Printf("[NATS] connected to %s", *natsURL)

	// --- Context + signal ---
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigs
		log.Println("Shutdown signal received")
		cancel()
	}()

	// --- OPC UA options ---
	opcuaOpts := []opcua.Option{
		opcua.SecurityMode(ua.MessageSecurityModeNone),
		opcua.SecurityPolicy(ua.SecurityPolicyURINone),
		opcua.AutoReconnect(true),
	}
	if *user != "" {
		opcuaOpts = append(opcuaOpts, opcua.AuthUsername(*user, *pass))
	}

	// --- Initial OPC UA connect (retry until success or shutdown) ---
	client := connectOPCUA(ctx, *endpoint, opcuaOpts, *connectTimeout, *reconnectDelay)
	if client == nil {
		return // ctx was cancelled during initial connect
	}
	defer client.Close(ctx)

	// --- Publish loop ---
	ticker := time.NewTicker(*interval)
	defer ticker.Stop()

	log.Printf("Publishing to plc.HMPS every %s", *interval)

	for {
		select {
		case <-ctx.Done():
			log.Println("Shutdown complete")
			return
		case <-ticker.C:
			tagValues, err := readAllTags(ctx, client, enabledTags)
			if err != nil {
				log.Printf("[OPC UA] read error: %v", err)
				continue
			}

			msg := plcMessage{
				Timestamp: time.Now().UTC().Format(time.RFC3339),
				PLC:       "HMPS",
				Tags:      tagValues,
			}
			data, err := json.Marshal(msg)
			if err != nil {
				log.Printf("[JSON] marshal failed: %v", err)
				continue
			}

			if nc.IsConnected() {
				if err := nc.Publish("plc.HMPS", data); err != nil {
					log.Printf("[NATS] publish failed: %v", err)
				} else if *verbose {
					log.Printf("[NATS] published %d tags to plc.HMPS", len(tagValues))
				}
			} else {
				log.Printf("[NATS] not connected — skipping publish cycle")
			}
		}
	}
}

// connectOPCUA attempts to connect, retrying with reconnectDelay until success or ctx cancelled.
// Returns nil if ctx is cancelled before a successful connection.
func connectOPCUA(ctx context.Context, endpoint string, opts []opcua.Option, connectTimeout, reconnectDelay time.Duration) *opcua.Client {
	for {
		if ctx.Err() != nil {
			return nil
		}

		client, err := opcua.NewClient(endpoint, opts...)
		if err != nil {
			log.Printf("[OPC UA] client init failed: %v — retrying in %s", err, reconnectDelay)
			sleepOrDone(ctx, reconnectDelay)
			continue
		}

		connCtx, cancel := context.WithTimeout(ctx, connectTimeout)
		err = client.Connect(connCtx)
		cancel()

		if err == nil {
			log.Printf("[OPC UA] connected to %s", endpoint)
			return client
		}

		log.Printf("[OPC UA] connect failed: %v — retrying in %s", err, reconnectDelay)
		client.Close(ctx)
		sleepOrDone(ctx, reconnectDelay)
	}
}

// readAllTags reads all enabled tags in chunks to stay within Kepware's per-request
// node limit (typically 100–125 nodes). Results from all chunks are merged.
func readAllTags(ctx context.Context, client *opcua.Client, tags []tagConfig) (map[string]interface{}, error) {
	const chunkSize = 100
	values := make(map[string]interface{}, len(tags))

	for start := 0; start < len(tags); start += chunkSize {
		end := start + chunkSize
		if end > len(tags) {
			end = len(tags)
		}
		chunk := tags[start:end]

		nodes := make([]*ua.ReadValueID, 0, len(chunk))
		for _, t := range chunk {
			nid, err := ua.ParseNodeID(t.NodeID)
			if err != nil {
				return nil, fmt.Errorf("parse node ID %q: %w", t.NodeID, err)
			}
			nodes = append(nodes, &ua.ReadValueID{NodeID: nid, AttributeID: ua.AttributeIDValue})
		}

		req := &ua.ReadRequest{
			MaxAge:             0,
			TimestampsToReturn: ua.TimestampsToReturnServer,
			NodesToRead:        nodes,
		}

		readCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		resp, err := client.Read(readCtx, req)
		cancel()
		if err != nil {
			return nil, fmt.Errorf("OPC UA read request (chunk %d-%d): %w", start, end-1, err)
		}
		if len(resp.Results) != len(chunk) {
			return nil, fmt.Errorf("read response length mismatch: got %d want %d", len(resp.Results), len(chunk))
		}

		for i, result := range resp.Results {
			if result.Status != ua.StatusOK {
				log.Printf("[OPC UA] tag %q status %s — skipping", chunk[i].TagName, result.Status)
				continue
			}
			values[chunk[i].TagName] = variantToValue(result.Value)
		}
	}
	return values, nil
}

// variantToValue extracts a plain Go value from an OPC UA Variant suitable for JSON marshalling.
func variantToValue(v *ua.Variant) interface{} {
	if v == nil {
		return nil
	}
	raw := v.Value()
	switch typed := raw.(type) {
	case bool:
		return typed
	case int8:
		return int64(typed)
	case int16:
		return int64(typed)
	case int32:
		return int64(typed)
	case int64:
		return typed
	case uint8:
		return int64(typed)
	case uint16:
		return int64(typed)
	case uint32:
		return int64(typed)
	case uint64:
		return int64(typed)
	case float32:
		return float64(typed)
	case float64:
		return typed
	case string:
		return typed
	default:
		return fmt.Sprintf("%v", raw)
	}
}

// loadTags reads the tag configuration CSV.
// Expected columns: tag_name, node_id, data_type, enabled, description (description is optional).
// Lines beginning with # are treated as comments.
func loadTags(path string) ([]tagConfig, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.Comment = '#'
	r.FieldsPerRecord = -1

	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}

	idx := make(map[string]int, len(header))
	for i, col := range header {
		idx[strings.ToLower(strings.TrimSpace(col))] = i
	}

	for _, required := range []string{"tag_name", "node_id", "data_type", "enabled"} {
		if _, ok := idx[required]; !ok {
			return nil, fmt.Errorf("CSV missing required column %q", required)
		}
	}

	var tags []tagConfig
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read row: %w", err)
		}

		name := strings.TrimSpace(safeGet(rec, idx["tag_name"]))
		nodeID := strings.TrimSpace(safeGet(rec, idx["node_id"]))
		if name == "" || nodeID == "" {
			continue
		}

		enabled := strings.EqualFold(strings.TrimSpace(safeGet(rec, idx["enabled"])), "true")

		var desc string
		if di, ok := idx["description"]; ok {
			desc = safeGet(rec, di)
		}

		tags = append(tags, tagConfig{
			TagName:     name,
			NodeID:      nodeID,
			DataType:    strings.TrimSpace(safeGet(rec, idx["data_type"])),
			Enabled:     enabled,
			Description: desc,
		})
	}

	return tags, nil
}

// resolveFilePath tries to locate a relative path from the executable directory
// and from the working directory tree. Returns the absolute path on success.
func resolveFilePath(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", fmt.Errorf("empty file path")
	}
	if filepath.IsAbs(path) {
		if _, err := os.Stat(path); err == nil {
			return path, nil
		}
		return "", fmt.Errorf("file not found: %s", path)
	}

	var candidates []string
	add := func(p string) {
		if p != "" {
			candidates = append(candidates, p)
		}
	}

	add(path)
	if exe, err := os.Executable(); err == nil {
		add(filepath.Join(filepath.Dir(exe), path))
	}
	if cwd, err := os.Getwd(); err == nil {
		dir := cwd
		for range 6 {
			add(filepath.Join(dir, path))
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}

	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			abs, _ := filepath.Abs(c)
			return abs, nil
		}
	}

	return "", fmt.Errorf("could not find %q", path)
}

func safeGet(rec []string, i int) string {
	if i < 0 || i >= len(rec) {
		return ""
	}
	return rec[i]
}

func sleepOrDone(ctx context.Context, d time.Duration) {
	select {
	case <-time.After(d):
	case <-ctx.Done():
	}
}
