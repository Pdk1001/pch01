package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"dashboard/config"
	"dashboard/handlers"
	"dashboard/services"

	"github.com/gin-gonic/gin"
)

func main() {
	// Parse command-line flags
	operatorStation := flag.Bool("operator-station", false, "Run in operator station mode (port 8089, simplified UI)")
	port := flag.Int("port", 0, "Override server port (0 = use default/config)")
	flag.Parse()

	// Load configuration
	cfg := config.DefaultConfig()

	// Override port if operator station mode
	if *operatorStation {
		cfg.Server.Port = 8089
		log.Printf("Running in OPERATOR STATION mode (port 8089)")
	} else if *port > 0 {
		cfg.Server.Port = *port
	}

	log.Printf("Starting PCH01 Dashboard Service on %s:%d", cfg.Server.Host, cfg.Server.Port)

	// Set Gin mode
	gin.SetMode(cfg.Server.GinMode)

	// Initialize NATS client service
	natsClient, err := services.NewNATSClient(cfg)
	if err != nil {
		log.Fatalf("Failed to create NATS client: %v", err)
	}

	hmpsService, err := services.NewHMPSService(cfg)
	if err != nil {
		log.Printf("Warning: Failed to create HMPS service: %v", err)
	}

	// Initialize Alarm service (connect to alarm manager database)
	alarmService, err := services.NewAlarmService("../alarm_manager/alarm_data.db")
	if err != nil {
		log.Printf("Warning: Failed to connect to alarm database: %v", err)
		log.Printf("Alarm features will be disabled. Ensure alarm manager is running.")
	}

	// Initialize Production service (connect to production monitor database)
	productionService, err := services.NewProductionService("../production_monitor/production_v2.db")
	if err != nil {
		log.Printf("Warning: Failed to connect to production database: %v", err)
		log.Printf("Production features will be disabled. Ensure production monitor is running.")
	}

	// Initialize WebSocket hub
	wsHub := handlers.NewWebSocketHub()
	go wsHub.Run()

	// Initialize alarm notification service for real-time updates
	alarmNotificationService, err := services.NewAlarmNotificationService(cfg.NATS.URL, wsHub)
	if err != nil {
		log.Printf("Warning: Failed to initialize alarm notifications: %v", err)
		log.Printf("Real-time alarm updates will be disabled.")
	}

	// Connect NATS client to WebSocket hub for data broadcasting
	natsClient.SetDataHandler(wsHub.BroadcastData)

	// Start NATS client
	if err := natsClient.Start(); err != nil {
		log.Fatalf("Failed to start NATS client: %v", err)
	}

	if hmpsService != nil {
		if err := hmpsService.Start(); err != nil {
			log.Printf("Warning: Failed to start HMPS service: %v", err)
			hmpsService = nil
		}
	}

	// Setup Gin router
	r := gin.Default()

	// Middleware
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	// Static files
	r.Static("/static", "./static")

	// Serve operator station UI when in operator station mode
	indexFile := "./static/index.html"
	if *operatorStation {
		indexFile = "./static/operator_station.html"
	}
	r.StaticFile("/", indexFile)
	r.StaticFile("/favicon.ico", "./static/favicon.ico")

	// SPA-friendly routes for hard refresh and deep links
	r.GET("/dashboard", func(c *gin.Context) {
		c.File(indexFile)
	})
	r.NoRoute(func(c *gin.Context) {
		c.File(indexFile)
	})

	// WebSocket endpoint
	r.GET("/ws", func(c *gin.Context) {
		handlers.HandleWebSocket(wsHub, c.Writer, c.Request)
	})

	// API routes
	api := r.Group("/api/v1")
	{
		api.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"status":    "ok",
				"timestamp": time.Now(),
				"service":   "PCH01 Dashboard",
			})
		})

		api.GET("/status", func(c *gin.Context) {
			status := natsClient.GetStatus()
			alarmStatus := alarmService != nil
			productionStatus := productionService != nil
			hmpsStatus := hmpsService != nil
			c.JSON(http.StatusOK, gin.H{
				"nats_connected":       status,
				"alarm_connected":      alarmStatus,
				"production_connected": productionStatus,
				"hmps_connected":       hmpsStatus,
				"websocket_clients":    wsHub.GetClientCount(),
				"timestamp":            time.Now(),
			})
		})

		api.GET("/hmps/current", func(c *gin.Context) {
			if hmpsService == nil {
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "HMPS service unavailable"})
				return
			}
			c.JSON(http.StatusOK, hmpsService.GetCurrentData())
		})

		api.GET("/hmps/reports/daily", func(c *gin.Context) {
			if hmpsService == nil {
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "HMPS service unavailable"})
				return
			}
			date := c.Query("date")
			if date == "" {
				c.JSON(http.StatusBadRequest, gin.H{"error": "date parameter required (YYYY-MM-DD)"})
				return
			}
			report, err := hmpsService.GetDailyReport(date)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			if report == nil {
				c.JSON(http.StatusNotFound, gin.H{"error": "no report found for " + date})
				return
			}
			c.JSON(http.StatusOK, report)
		})

		api.GET("/hmps/reports/range", func(c *gin.Context) {
			if hmpsService == nil {
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "HMPS service unavailable"})
				return
			}
			start := c.Query("start")
			end := c.Query("end")
			if start == "" || end == "" {
				c.JSON(http.StatusBadRequest, gin.H{"error": "start and end parameters required (YYYY-MM-DD)"})
				return
			}
			reports, err := hmpsService.GetReportsRange(start, end)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			if reports == nil {
				reports = []services.HMPSShiftReport{}
			}
			c.JSON(http.StatusOK, gin.H{"reports": reports, "count": len(reports)})
		})

		// Setup alarm routes if alarm service is available
		if alarmService != nil {
			handlers.SetupAlarmRoutes(api, alarmService)
		}

		// Setup production routes if production service is available
		if productionService != nil {
			handlers.SetupProductionRoutes(api, productionService)
		}
	}

	// Create HTTP server
	srv := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler: r,
	}

	// Start server in goroutine
	go func() {
		log.Printf("Dashboard server starting on http://%s:%d", cfg.Server.Host, cfg.Server.Port)
		log.Printf("WebSocket endpoint available at ws://%s:%d/ws", cfg.Server.Host, cfg.Server.Port)
		if alarmService != nil {
			log.Printf("Alarm API endpoints available at http://%s:%d/api/v1/alarms/*", cfg.Server.Host, cfg.Server.Port)
		}

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Setup graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	<-quit
	log.Println("Shutting down dashboard service...")

	// Shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Stop NATS client
	natsClient.Stop()
	if hmpsService != nil {
		hmpsService.Stop()
	}

	// Stop WebSocket hub
	wsHub.Stop()

	// Close alarm service
	if alarmService != nil {
		alarmService.Close()
	}

	// Close production service
	if productionService != nil {
		productionService.Close()
	}

	// Close alarm notification service
	if alarmNotificationService != nil {
		alarmNotificationService.Close()
	}

	// Shutdown HTTP server
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("Dashboard service stopped.")
}
