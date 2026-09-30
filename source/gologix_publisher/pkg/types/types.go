package types

import "time"

// TagDef holds the definition for a single EtherNet/IP tag loaded from tags.csv
// For gologix, we use ControlLogix path format (e.g., "SEQ_FIL.ST_RUN")
type TagDef struct {
	Name             string
	NodeID           string // ControlLogix tag path (e.g., "Device1.Global.SEQ_Filler820.ST_RUN")
	DataType         string
	Enabled          bool
	Description      string
}

// TagValue is the per-tag payload published to NATS as part of the message
type TagValue struct {
	Value     interface{} `json:"value"`
	Quality   string      `json:"quality"`
	Timestamp time.Time   `json:"timestamp"`
}

// NATSMessage is the JSON envelope published to the NATS topic on every poll cycle
type NATSMessage struct {
	Topic     string              `json:"topic"`
	Machine   string              `json:"machine"`
	Timestamp time.Time           `json:"timestamp"`
	Tags      map[string]TagValue `json:"tags"`
}
