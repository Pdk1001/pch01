package models

import "time"

// DowntimeEvent represents a stoppage event
type DowntimeEvent struct {
	ID int64 `json:"id"`

	// Equipment & Timing
	EquipmentName     string     `json:"equipment_name"`
	StoppageStartTime time.Time  `json:"stoppage_start_time"`
	StoppageEndTime   *time.Time `json:"stoppage_end_time,omitempty"` // NULL if still stopped
	DurationSeconds   *int       `json:"duration_seconds,omitempty"`

	// Shift Context
	ShiftDay  *int    `json:"shift_day,omitempty"`
	ShiftType *string `json:"shift_type,omitempty"` // "Day Shift" or "Night Shift"
	ShiftDate *string `json:"shift_date,omitempty"` // YYYY-MM-DD

	// Operator Input
	ReasonCategory  *string    `json:"reason_category,omitempty"`
	ReasonDetail    *string    `json:"reason_detail,omitempty"`
	ReasonComment   *string    `json:"reason_comment,omitempty"`
	OperatorName    *string    `json:"operator_name,omitempty"`
	ReasonEntryTime *time.Time `json:"reason_entry_time,omitempty"`

	// Status Tracking
	Status       string `json:"status"`       // "open", "acknowledged", "closed"
	Acknowledged bool   `json:"acknowledged"` // Has operator responded?

	// Machine context
	MachineID string `json:"machine_id,omitempty"` // "PCH01" | "HMPS"

	// Metadata
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// DowntimeReason represents a reason that can be selected
type DowntimeReason struct {
	ID           int64     `json:"id"`
	Category     string    `json:"category"`
	Reason       string    `json:"reason"`
	Description  string    `json:"description,omitempty"`
	DisplayOrder int       `json:"display_order"`
	Enabled      bool      `json:"enabled"`
	CreatedAt    time.Time `json:"created_at"`
}

// ReasonAcknowledgment represents operator input for a stoppage
type ReasonAcknowledgment struct {
	EventID        int64  `json:"event_id"`
	ReasonCategory string `json:"reason_category"`
	ReasonDetail   string `json:"reason_detail"`
	ReasonComment  string `json:"reason_comment,omitempty"`
	OperatorName   string `json:"operator_name"`
}

// DailyDowntimeReport represents aggregated daily statistics
type DailyDowntimeReport struct {
	ID         int64  `json:"id"`
	ReportDate string `json:"report_date"` // YYYY-MM-DD
	ShiftDay   *int   `json:"shift_day,omitempty"`

	// Summary Statistics
	VP1TotalDowntimeSeconds int `json:"vp1_total_downtime_seconds"`
	VP1StoppageCount        int `json:"vp1_stoppage_count"`
	VP1AvgDurationSeconds   int `json:"vp1_avg_duration_seconds"`

	VP2TotalDowntimeSeconds int `json:"vp2_total_downtime_seconds"`
	VP2StoppageCount        int `json:"vp2_stoppage_count"`
	VP2AvgDurationSeconds   int `json:"vp2_avg_duration_seconds"`

	// Data Quality
	AcknowledgedCount   int     `json:"acknowledged_count"`
	UnacknowledgedCount int     `json:"unacknowledged_count"`
	AcknowledgmentRate  float64 `json:"acknowledgment_rate"` // Percentage

	// Top Reasons (stored as JSON)
	TopReasonsJSON string `json:"top_reasons_json,omitempty"`

	// Generation
	GeneratedAt time.Time `json:"generated_at"`
}

// TopReason represents a frequently occurring stoppage reason
type TopReason struct {
	Reason          string `json:"reason"`
	Category        string `json:"category"`
	Count           int    `json:"count"`
	DurationSeconds int    `json:"duration_seconds"`
}

// ShiftSummary represents aggregated statistics for a shift
type ShiftSummary struct {
	ShiftDay  int    `json:"shift_day"`
	ShiftType string `json:"shift_type"`
	ShiftDate string `json:"shift_date"`

	VP1DowntimeSeconds int `json:"vp1_downtime_seconds"`
	VP1StoppageCount   int `json:"vp1_stoppage_count"`

	VP2DowntimeSeconds int `json:"vp2_downtime_seconds"`
	VP2StoppageCount   int `json:"vp2_stoppage_count"`

	TopReasons []TopReason `json:"top_reasons"`
}
