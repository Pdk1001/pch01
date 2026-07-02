package models

import (
	"time"
)

// PLCData represents raw data from NATS plc.PCH01 topic
type PLCData struct {
	Timestamp time.Time              `json:"timestamp"`
	PLC       string                 `json:"plc"`
	Tags      map[string]interface{} `json:"tags"`
}

// EquipmentStatus represents the status of a piece of equipment
type EquipmentStatus struct {
	Status     string `json:"status"`      // "running", "stopped", "unknown"
	BatchCount int64  `json:"batch_count"` // Current batch count
}

// ShiftPerformance represents shift timing and efficiency data
type ShiftPerformance struct {
	RunningSeconds    int64   `json:"running_seconds"`
	StoppingSeconds   int64   `json:"stopping_seconds"`
	EfficiencyPercent float64 `json:"efficiency_percent"`
}

// VP2Performance represents VP2 shift performance data
type VP2Performance struct {
	Morning ShiftPerformance `json:"morning"`
	Night   ShiftPerformance `json:"night"`
}

// DashboardData represents the complete dashboard data structure
type DashboardData struct {
	Timestamp        time.Time              `json:"timestamp"`
	PLC              string                 `json:"plc"`
	ConnectionStatus string                 `json:"connection_status"` // "online", "offline"
	Tags             map[string]interface{} `json:"tags"`              // Raw PLC tags for custom extraction
	Equipment        struct {
		VP1 struct {
			EquipmentStatus
			ShiftPerformance VP2Performance `json:"shift_performance"`
		} `json:"vp1"`
		VP2 struct {
			EquipmentStatus
			ShiftPerformance VP2Performance `json:"shift_performance"`
		} `json:"vp2"`
	} `json:"equipment"`
}

// WebSocketMessage represents messages sent over WebSocket
type WebSocketMessage struct {
	Type      string      `json:"type"` // "data_update", "error", "ping"
	Timestamp time.Time   `json:"timestamp"`
	Data      interface{} `json:"data,omitempty"`
	Error     string      `json:"error,omitempty"`
}

// CalculateEfficiency calculates efficiency percentage from running vs stopping time
func CalculateEfficiency(runningSeconds, stoppingSeconds int64) float64 {
	totalSeconds := runningSeconds + stoppingSeconds
	if totalSeconds == 0 {
		return 0.0
	}
	return (float64(runningSeconds) / float64(totalSeconds)) * 100.0
}

// GetStatusFromBooleans determines equipment status from running/stopped booleans
func GetStatusFromBooleans(running, stopped bool) string {
	if running && !stopped {
		return "running"
	} else if !running && stopped {
		return "stopped"
	} else {
		return "unknown" // Both true, both false, or inconsistent state
	}
}
