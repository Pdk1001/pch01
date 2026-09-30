package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	"github.com/nats-io/nats.go"
)

// PLCMessage represents the structure of messages from plc.PCH01
type PLCMessage struct {
	PLC       string                 `json:"plc"`
	Tags      map[string]interface{} `json:"tags"`
	Timestamp string                 `json:"timestamp,omitempty"`
}

// Global cache for latest PLC data
var (
	latestPLCData *PLCMessage
	plcDataMutex  sync.RWMutex
)

func findSamplePLCMessagePath(startDir string) string {
	candidates := []string{
		"plc_data_sample.json",
		filepath.Join(startDir, "plc_data_sample.json"),
	}

	current := startDir
	for i := 0; i < 8; i++ {
		parent := filepath.Dir(current)
		if parent == current {
			break
		}
		candidates = append(candidates, filepath.Join(parent, "plc_data_sample.json"))
		current = parent
	}

	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate
		}
	}

	return ""
}

func loadSamplePLCMessage() (*PLCMessage, string, error) {
	candidates := []string{
		"plc_data_sample.json",
		filepath.Join(".", "plc_data_sample.json"),
	}

	if exePath, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exePath), "plc_data_sample.json"))
		candidates = append(candidates, filepath.Join(filepath.Dir(exePath), "..", "plc_data_sample.json"))
		candidates = append(candidates, filepath.Join(filepath.Dir(exePath), "..", "..", "plc_data_sample.json"))
	}

	if startDir, err := os.Getwd(); err == nil {
		candidates = append(candidates, filepath.Join(startDir, "plc_data_sample.json"))
		candidates = append(candidates, filepath.Join(startDir, "..", "plc_data_sample.json"))
		candidates = append(candidates, filepath.Join(startDir, "..", "..", "plc_data_sample.json"))
	}

	for _, candidate := range candidates {
		if candidate == "" {
			continue
		}
		data, err := os.ReadFile(candidate)
		if err != nil {
			continue
		}

		var sample PLCMessage
		trimmed := bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
		if err := json.Unmarshal(trimmed, &sample); err != nil {
			return nil, candidate, fmt.Errorf("failed to parse sample payload: %w", err)
		}

		return &sample, candidate, nil
	}

	if startDir, err := os.Getwd(); err == nil {
		if candidate := findSamplePLCMessagePath(startDir); candidate != "" {
			data, err := os.ReadFile(candidate)
			if err != nil {
				return nil, candidate, err
			}
			var sample PLCMessage
			trimmed := bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
			if err := json.Unmarshal(trimmed, &sample); err != nil {
				return nil, candidate, fmt.Errorf("failed to parse sample payload: %w", err)
			}
			return &sample, candidate, nil
		}
	}

	return nil, "", fmt.Errorf("sample PLC payload not found")
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8089"
	}

	natsURL := os.Getenv("NATS_URL")
	if natsURL == "" {
		natsURL = "nats://10.109.10.8:4222"
	}

	exe, err := os.Executable()
	if err != nil {
		log.Fatalf("cannot determine executable path: %v", err)
	}
	staticDir := filepath.Join(filepath.Dir(exe), "static")

	if sampleData, samplePath, err := loadSamplePLCMessage(); err == nil {
		plcDataMutex.Lock()
		latestPLCData = sampleData
		plcDataMutex.Unlock()
		log.Printf("📦 Loaded sample PLC payload from %s", samplePath)
	} else {
		log.Printf("⚠️  No sample PLC payload loaded: %v", err)
	}

	// Connect to NATS
	nc, err := nats.Connect(natsURL,
		nats.MaxReconnects(-1), // Unlimited reconnects
		nats.ReconnectWait(nats.DefaultReconnectWait),
		nats.DisconnectErrHandler(func(nc *nats.Conn, err error) {
			log.Printf("NATS disconnected: %v", err)
		}),
		nats.ReconnectHandler(func(nc *nats.Conn) {
			log.Printf("NATS reconnected to %s", nc.ConnectedUrl())
		}),
	)
	if err != nil {
		log.Printf("⚠️  Failed to connect to NATS at %s: %v (continuing without PLC tags)", natsURL, err)
	} else {
		log.Printf("✅ Connected to NATS at %s", nc.ConnectedUrl())

		// Subscribe to PLC tags
		_, err = nc.Subscribe("plc.PCH01", func(msg *nats.Msg) {
			var plcMsg PLCMessage
			if err := json.Unmarshal(msg.Data, &plcMsg); err != nil {
				log.Printf("Error unmarshaling PLC message: %v", err)
				return
			}

			// Update cache
			plcDataMutex.Lock()
			latestPLCData = &plcMsg
			plcDataMutex.Unlock()
		})
		if err != nil {
			log.Printf("⚠️  Failed to subscribe to plc.PCH01: %v", err)
		} else {
			log.Printf("✅ Subscribed to plc.PCH01")
		}
	}

	// API endpoint for PLC tags
	http.HandleFunc("/api/plc/tags", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")

		plcDataMutex.RLock()
		data := latestPLCData
		plcDataMutex.RUnlock()

		if data == nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "No PLC data available yet",
			})
			return
		}

		json.NewEncoder(w).Encode(data)
	})

	// Serve static assets
	fs := http.FileServer(http.Dir(staticDir))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// Serve index.html at root
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join(staticDir, "index.html"))
	})

	log.Printf("PCH01 Operator Dashboard serving %s on :%s", staticDir, port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
