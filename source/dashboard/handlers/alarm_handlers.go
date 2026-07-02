package handlers

import (
	"net/http"
	"strconv"
	"time"

	"dashboard/services"

	"github.com/gin-gonic/gin"
)

// AlarmHandlers contains alarm-related HTTP handlers
type AlarmHandlers struct {
	alarmService *services.AlarmService
}

// NewAlarmHandlers creates a new alarm handlers instance
func NewAlarmHandlers(alarmService *services.AlarmService) *AlarmHandlers {
	return &AlarmHandlers{
		alarmService: alarmService,
	}
}

// GetActiveAlarms returns all active alarms
func (ah *AlarmHandlers) GetActiveAlarms(c *gin.Context) {
	alarms, err := ah.alarmService.GetActiveAlarms()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to fetch active alarms",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"alarms":    alarms,
		"count":     len(alarms),
		"timestamp": time.Now(),
	})
}

// GetAlarmSummary returns alarm statistics summary
func (ah *AlarmHandlers) GetAlarmSummary(c *gin.Context) {
	summary, err := ah.alarmService.GetAlarmSummary()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to fetch alarm summary",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, summary)
}

// GetStateTransitions returns state transition data
func (ah *AlarmHandlers) GetStateTransitions(c *gin.Context) {
	plc := c.DefaultQuery("plc", "PCH01")
	startDate := c.DefaultQuery("start_date", time.Now().Format("2006-01-02"))
	endDate := c.DefaultQuery("end_date", time.Now().Format("2006-01-02"))

	limit := 100
	if limitStr := c.Query("limit"); limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	transitions, err := ah.alarmService.GetStateTransitions(plc, startDate, endDate, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to fetch state transitions",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"transitions": transitions,
		"count":       len(transitions),
		"plc":         plc,
		"start_date":  startDate,
		"end_date":    endDate,
		"limit":       limit,
		"timestamp":   time.Now(),
	})
}

// AcknowledgeAlarm acknowledges an alarm
func (ah *AlarmHandlers) AcknowledgeAlarm(c *gin.Context) {
	alarmIDStr := c.Param("id")
	alarmID, err := strconv.Atoi(alarmIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid alarm ID",
		})
		return
	}

	var requestBody struct {
		AckBy   string `json:"ack_by" binding:"required"`
		Comment string `json:"comment"`
	}

	if err := c.ShouldBindJSON(&requestBody); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	err = ah.alarmService.AcknowledgeAlarm(alarmID, requestBody.AckBy, requestBody.Comment)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to acknowledge alarm",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":   "Alarm acknowledged successfully",
		"alarm_id":  alarmID,
		"ack_by":    requestBody.AckBy,
		"timestamp": time.Now(),
	})
}

// GetShiftReport generates a shift report
func (ah *AlarmHandlers) GetShiftReport(c *gin.Context) {
	plc := c.DefaultQuery("plc", "PCH01")

	// Default to current shift (last 8 hours)
	endTime := time.Now()
	startTime := endTime.Add(-8 * time.Hour)

	// Parse custom start and end times if provided
	if startStr := c.Query("start_time"); startStr != "" {
		if parsed, err := time.Parse(time.RFC3339, startStr); err == nil {
			startTime = parsed
		}
	}

	if endStr := c.Query("end_time"); endStr != "" {
		if parsed, err := time.Parse(time.RFC3339, endStr); err == nil {
			endTime = parsed
		}
	}

	report, err := ah.alarmService.GetShiftReport(plc, startTime, endTime)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to generate shift report",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, report)
}

// SetupAlarmRoutes sets up all alarm-related routes
func SetupAlarmRoutes(router *gin.RouterGroup, alarmService *services.AlarmService) {
	handlers := NewAlarmHandlers(alarmService)

	// Alarm routes
	alarms := router.Group("/alarms")
	{
		alarms.GET("/active", handlers.GetActiveAlarms)
		alarms.GET("/summary", handlers.GetAlarmSummary)
		alarms.POST("/:id/acknowledge", handlers.AcknowledgeAlarm)
	}

	// State transition routes
	router.GET("/state-transitions", handlers.GetStateTransitions)

	// Report routes
	reports := router.Group("/reports")
	{
		reports.GET("/shift", handlers.GetShiftReport)
	}
}
