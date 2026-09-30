package types

import "time"

// TagDef holds the definition for a single OPC UA tag loaded from tags.csv
type TagDef struct {
	Name     string
	NodeID   string
	DataType string
	Enabled  bool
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
