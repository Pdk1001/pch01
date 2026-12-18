package main

import "time"

// Machine represents a production line machine
type Machine struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Icon        string         `json:"icon"`
	Color       string         `json:"color"`
	Database    DatabaseConfig `json:"database"`
	NATS        NATSConfig     `json:"nats"`
	Unit        string         `json:"unit"`
	SubItems    []SubItem      `json:"sub_items"`
	// ProductTypes and CartonFormats name the HMPS controller's
	// Recipe_Indicator and Current_Product values (HMPS.L5K).
	ProductTypes  map[string]string `json:"product_types,omitempty"`
	CartonFormats map[string]string `json:"carton_formats,omitempty"`
}

// NATSConfig contains NATS topic configuration for a machine
type NATSConfig struct {
	Topic string `json:"topic"`
}

// DatabaseConfig contains database connection and table information
type DatabaseConfig struct {
	Name   string            `json:"name"`
	Tables map[string]string `json:"tables"`
}

// SubItem represents a menu item under a machine (Dashboard, Reporting, etc.)
type SubItem struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Icon        string   `json:"icon"`
	AccessLevel string   `json:"access_level"`
	ContentType string   `json:"content_type"`
	Metrics     []string `json:"metrics,omitempty"`
	Features    []string `json:"features,omitempty"`
}

// ServerConfig contains server-level configuration
type ServerConfig struct {
	Port              int    `json:"port"`
	RefreshIntervalMs int    `json:"refresh_interval_ms"`
	Timezone          string `json:"timezone"`
}

// NATSServerConfig contains NATS broker configuration
type NATSServerConfig struct {
	URL string `json:"url"`
}

// UserConfig contains user/role configuration
type UserConfig struct {
	Roles []string `json:"roles"`
}

// AppConfig represents the complete configuration
type AppConfig struct {
	Machines []Machine        `json:"machines"`
	Server   ServerConfig     `json:"server"`
	NATS     NATSServerConfig `json:"nats"`
	Users    UserConfig       `json:"users"`
}

// ========== API Response Models ==========

// MachineListResponse lists all machines with current status
type MachineListResponse struct {
	Machines []MachineStatus `json:"machines"`
}

// MachineStatus includes machine info + current operational status
type MachineStatus struct {
	Machine     Machine `json:"machine"`
	Status      string  `json:"status"` // UNKNOWN, RUNNING, OFFLINE, STOPPED
	LastUpdated string  `json:"last_updated"`
	RateLabel   string  `json:"rate_label,omitempty"`
	CurrentRate float64 `json:"current_rate,omitempty"`
}

// DashboardResponse represents real-time dashboard data for a machine
type DashboardResponse struct {
	MachineID             string         `json:"machine_id"`
	MachineName           string         `json:"machine_name"`
	Status                string         `json:"status"`
	Rate                  float64        `json:"rate"`
	RateUnit              string         `json:"rate_unit"`
	CountUnit             string         `json:"count_unit"`
	ProducedShift         int64          `json:"produced_shift"`
	TotalCounter          int64          `json:"total_counter,omitempty"`
	TotalCounterAvailable bool           `json:"total_counter_available"`
	Runtime               int            `json:"runtime_minutes"`    // Minutes since shift start
	Downtime              int            `json:"downtime_minutes"`   // Total downtime this shift
	Efficiency            float64        `json:"efficiency_percent"` // Uptime percentage
	// ShiftDataAvailable is false when ProducedShift, Runtime, Downtime and
	// Efficiency have no real source (no shift row, no PLC shift tags), so the
	// page shows "—" instead of zeros or a lifetime counter.
	ShiftDataAvailable bool           `json:"shift_data_available"`
	LastUpdated        time.Time      `json:"last_updated"`
	// ProductType and CartonFormat are what the HMPS is set up to run, from
	// live controller tags; empty when unknown.
	ProductType  string         `json:"product_type,omitempty"`
	CartonFormat string         `json:"carton_format,omitempty"`
	Stoppages             []StoppageInfo `json:"stoppages"`
}

// ReportingResponse represents shift summary and downtime reports
type ReportingResponse struct {
	MachineID   string    `json:"machine_id"`
	MachineName string    `json:"machine_name"`
	ShiftType   string    `json:"shift_type"` // DAY, NIGHT
	ShiftDate   string    `json:"shift_date"` // YYYY-MM-DD the shift starts on
	ShiftStart  time.Time `json:"shift_start"`
	ShiftEnd    time.Time `json:"shift_end"`
	// CurrentShift is true while the shift is running: its figures are so far.
	CurrentShift bool `json:"current_shift"`
	// ShiftDataAvailable is false when the shift has no real source (no shift
	// row, daily report or live controller figures). ProducedCount, Uptime and
	// DowntimeMinutes are then zero and the page shows "—".
	ShiftDataAvailable bool `json:"shift_data_available"`
	// DataSource names where the shift figures come from, when there are any.
	DataSource         string  `json:"data_source,omitempty"`
	ProducedCount      int64   `json:"produced_count"`
	CountUnit          string  `json:"count_unit"`
	TargetCount        *int64  `json:"target_count"` // null: no machine records a shift target yet
	Uptime             float64 `json:"uptime_percent"`
	DowntimeMinutes    int     `json:"downtime_minutes"`
	StoppageCount      int     `json:"stoppage_count"`
	HandoverNotes      string  `json:"handover_notes,omitempty"`
	Stoppages          []StoppageInfo `json:"stoppages"`
}

// StoppageInfo represents a single machine stoppage event
type StoppageInfo struct {
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time,omitempty"`
	DurationMin int       `json:"duration_minutes"`
	FaultCode   string    `json:"fault_code,omitempty"`
	FaultDesc   string    `json:"fault_description,omitempty"`
	Status      string    `json:"status"` // "resolved", "active"
}

// AnalyticsResponse represents MTBF, OEE, fault trends
// AnalyticsResponse holds figures computed from recorded shift and stoppage
// data. A null figure has no source yet; Notes says why.
type AnalyticsResponse struct {
	MachineID      string                 `json:"machine_id"`
	MachineName    string                 `json:"machine_name"`
	MTBF           *float64               `json:"mtbf_hours"`
	MTBFTrend      string                 `json:"mtbf_trend,omitempty"` // "↑ improving", "→ stable", "↓ declining"
	OEE            *float64               `json:"oee_percent"`
	Availability   *float64               `json:"availability_percent"`
	Performance    *float64               `json:"performance_percent"`
	Quality        *float64               `json:"quality_percent"`
	RunningHours   float64                `json:"running_hours"`
	Stops          int                    `json:"stops"`
	FaultFrequency map[string]interface{} `json:"fault_frequency,omitempty"`
	PeriodDays     int                    `json:"period_days"`
	Notes          []string               `json:"notes,omitempty"`
	// LiveFrom is set when the figures include the current production day
	// from live controller data (HMPS); it is that day's 07:00 start.
	LiveFrom *time.Time `json:"live_from,omitempty"`
}

// MaintenanceResponse represents fault history and spare parts
type MaintenanceResponse struct {
	MachineID       string           `json:"machine_id"`
	MachineName     string           `json:"machine_name"`
	FaultHistory    []FaultRecord    `json:"fault_history,omitempty"`
	MaintenanceLogs []MaintenanceLog `json:"maintenance_logs,omitempty"`
	SpareParts      []SparePart      `json:"spare_parts,omitempty"`
	EquipmentHealth EquipmentHealth  `json:"equipment_health,omitempty"`
}

// FaultRecord represents a single recorded fault
type FaultRecord struct {
	ID          int       `json:"id"`
	Timestamp   time.Time `json:"timestamp"`
	Code        string    `json:"code"`
	Description string    `json:"description"`
	DurationMin int       `json:"duration_minutes"`
	Status      string    `json:"status"` // "resolved", "active"
	Notes       string    `json:"notes,omitempty"`
}

// MaintenanceLog represents a maintenance operation
type MaintenanceLog struct {
	ID         int       `json:"id"`
	Date       time.Time `json:"date"`
	Type       string    `json:"type"` // "Preventive", "Corrective"
	Technician string    `json:"technician"`
	Summary    string    `json:"summary"`
	Details    string    `json:"details,omitempty"`
}

// SparePart represents inventory item
type SparePart struct {
	PartNumber   string `json:"part_number"`
	Description  string `json:"description"`
	OnHand       int    `json:"on_hand"`
	ReorderPoint int    `json:"reorder_point"`
	Supplier     string `json:"supplier"`
	Status       string `json:"status"` // "in_stock", "low_stock", "reorder"
}

// EquipmentHealth represents overall equipment status
type EquipmentHealth struct {
	OverallScore     int                        `json:"overall_score"` // 0-100
	Status           string                     `json:"status"`        // "good", "fair", "poor"
	Components       map[string]ComponentHealth `json:"components"`
	PredictiveAlerts []string                   `json:"predictive_alerts,omitempty"`
}

// ComponentHealth represents a single component status
type ComponentHealth struct {
	Score        int    `json:"score"` // 0-100
	Status       string `json:"status"`
	LastServiced string `json:"last_serviced,omitempty"`
	Notes        string `json:"notes,omitempty"`
}

// HealthCheckResponse represents service health status
type HealthCheckResponse struct {
	Status    string    `json:"status"` // "ok", "degraded", "error"
	Timestamp time.Time `json:"timestamp"`
	Database  string    `json:"database"` // "ok", "error"
	Message   string    `json:"message,omitempty"`
}
