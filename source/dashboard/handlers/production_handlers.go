package handlers

import (
	"net/http"
	"strconv"
	"time"

	"dashboard/services"

	"github.com/gin-gonic/gin"
)

// SetupProductionRoutes configures the production-related API routes
func SetupProductionRoutes(r *gin.RouterGroup, productionService *services.ProductionService) {
	production := r.Group("/production")
	{
		production.GET("/summary", getProductionSummary(productionService))
		production.GET("/snapshots", getRecentSnapshots(productionService))
		production.GET("/days", getProductionDays(productionService))
		production.GET("/reports/daily", getDailyReport(productionService))
		production.GET("/reports/weekly", getWeeklyReport(productionService))
	}
}

// getProductionSummary returns current production status summary
func getProductionSummary(productionService *services.ProductionService) gin.HandlerFunc {
	return func(c *gin.Context) {
		summary, err := productionService.GetProductionSummary()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to get production summary",
				"details": err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data":    summary,
			"timestamp": time.Now(),
		})
	}
}

// getRecentSnapshots returns recent production snapshots
func getRecentSnapshots(productionService *services.ProductionService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Parse limit parameter
		limitStr := c.DefaultQuery("limit", "10")
		limit, err := strconv.Atoi(limitStr)
		if err != nil || limit <= 0 {
			limit = 10
		}
		if limit > 100 {
			limit = 100 // Max limit
		}

		snapshots, err := productionService.GetRecentSnapshots(limit)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to get production snapshots",
				"details": err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data":    snapshots,
			"count":   len(snapshots),
			"timestamp": time.Now(),
		})
	}
}

// getProductionDays returns production day records
func getProductionDays(productionService *services.ProductionService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Parse limit parameter
		limitStr := c.DefaultQuery("limit", "7")
		limit, err := strconv.Atoi(limitStr)
		if err != nil || limit <= 0 {
			limit = 7
		}
		if limit > 30 {
			limit = 30 // Max limit
		}

		days, err := productionService.GetProductionDays(limit)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to get production days",
				"details": err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data":    days,
			"count":   len(days),
			"timestamp": time.Now(),
		})
	}
}

// getDailyReport generates a daily production report
func getDailyReport(productionService *services.ProductionService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Parse date parameter (default to today)
		dateStr := c.DefaultQuery("date", time.Now().Format("2006-01-02"))
		
		// For now, return recent snapshots as a daily report
		// This can be enhanced to filter by specific date
		snapshots, err := productionService.GetRecentSnapshots(24) // Last 24 snapshots (roughly 2 hours if taken every 5 min)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to generate daily report",
				"details": err.Error(),
			})
			return
		}

		// Calculate daily totals from snapshots
		if len(snapshots) == 0 {
			c.JSON(http.StatusOK, gin.H{
				"success": true,
				"data": gin.H{
					"date": dateStr,
					"total_pouches": 0,
					"efficiency": 0.0,
					"snapshots": 0,
					"message": "No production data available for this date",
				},
				"timestamp": time.Now(),
			})
			return
		}

		// Use latest snapshot for current totals
		latest := snapshots[0]
		totalPouches := latest.VP1DayShiftPouches + latest.VP1NightShiftPouches + 
		                latest.VP2DayShiftPouches + latest.VP2NightShiftPouches

		totalRuntime := latest.VP1DayShiftRuntime + latest.VP1NightShiftRuntime
		totalDowntime := latest.VP1DayShiftDowntime + latest.VP1NightShiftDowntime
		
		efficiency := 0.0
		if totalRuntime+totalDowntime > 0 {
			efficiency = float64(totalRuntime) / float64(totalRuntime+totalDowntime) * 100
		}

		report := gin.H{
			"date": dateStr,
			"shift_day": latest.ShiftDayIndex,
			"vp1_status": func() string {
				if latest.VP1Running { return "RUNNING" }
				if latest.VP1Stopped { return "STOPPED" }
				return "UNKNOWN"
			}(),
			"vp2_status": func() string {
				if latest.VP2Running { return "RUNNING" }
				if latest.VP2Stopped { return "STOPPED" }
				return "UNKNOWN"
			}(),
			"production_summary": gin.H{
				"total_pouches": totalPouches,
				"vp1_day_pouches": latest.VP1DayShiftPouches,
				"vp1_night_pouches": latest.VP1NightShiftPouches,
				"vp2_day_pouches": latest.VP2DayShiftPouches,
				"vp2_night_pouches": latest.VP2NightShiftPouches,
			},
			"time_summary": gin.H{
				"total_runtime_hours": float64(totalRuntime) / 3600,
				"total_downtime_hours": float64(totalDowntime) / 3600,
				"efficiency_percent": efficiency,
			},
			"snapshots_analyzed": len(snapshots),
			"last_update": latest.Timestamp,
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data":    report,
			"timestamp": time.Now(),
		})
	}
}

// getWeeklyReport generates a weekly production report
func getWeeklyReport(productionService *services.ProductionService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get production days for the week
		days, err := productionService.GetProductionDays(7)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to generate weekly report",
				"details": err.Error(),
			})
			return
		}

		// Calculate weekly totals
		totalPouches := 0
		totalRuntime := 0
		totalDowntime := 0
		
		for _, day := range days {
			totalPouches += day.TotalPouches
			totalRuntime += day.TotalRuntime
			totalDowntime += day.TotalDowntime
		}

		efficiency := 0.0
		if totalRuntime+totalDowntime > 0 {
			efficiency = float64(totalRuntime) / float64(totalRuntime+totalDowntime) * 100
		}

		report := gin.H{
			"week_summary": gin.H{
				"total_pouches": totalPouches,
				"total_runtime_hours": float64(totalRuntime) / 3600,
				"total_downtime_hours": float64(totalDowntime) / 3600,
				"efficiency_percent": efficiency,
				"average_pouches_per_day": func() float64 {
					if len(days) > 0 {
						return float64(totalPouches) / float64(len(days))
					}
					return 0
				}(),
			},
			"daily_breakdown": days,
			"days_analyzed": len(days),
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data":    report,
			"timestamp": time.Now(),
		})
	}
}