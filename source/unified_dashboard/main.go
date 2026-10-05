package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

var (
	aggregator *Aggregator
	Version    = "1.0.0"
	BuildDate  = "unknown"
)

func main() {
	log.Printf("Starting Unified Dashboard v%s (built %s)", Version, BuildDate)

	// Parse configuration
	ParseFlags()

	// PostgreSQL connection string for local Docker Compose development
	// Use pch01_user / pch01_password for Docker Compose
	// For production (.11 server), update these to pch01_dt / pch01_2026
	pgDSN := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s sslmode=disable connect_timeout=10",
		"localhost", 5432, "pch01_user", "pch01_password",
	)

	// Create aggregator
	aggregator = NewAggregator(pgDSN)
	defer aggregator.Close()

	// Connect to NATS for real-time data
	natsURL := Config.NATS.URL
	machineList := make([]*Machine, 0, len(Config.Machines))
	for i := range Config.Machines {
		machineList = append(machineList, &Config.Machines[i])
	}
	if err := aggregator.ConnectNATS(natsURL, machineList); err != nil {
		log.Printf("Warning: Could not connect to NATS: %v (will use database fallback)", err)
	} else {
		log.Printf("✓ Connected to NATS at %s", natsURL)
	}

	// Test database connections
	for _, machine := range Config.Machines {
		if _, err := aggregator.GetMachineDashboard(&machine); err != nil {
			log.Printf("Warning: Could not connect to %s database: %v", machine.ID, err)
		} else {
			log.Printf("✓ Connected to %s database (%s)", machine.ID, machine.Database.Name)
		}
	}

	// Create handlers
	handlers := NewHandlers(aggregator)
	mux := handlers.RegisterHandlers()

	// Create HTTP server
	addr := fmt.Sprintf(":%d", Config.Server.Port)
	server := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown channel
	done := make(chan error, 1)

	// Start server in goroutine
	go func() {
		log.Printf("Listening on http://localhost%s", addr)
		log.Printf("API: http://localhost%s/api/health", addr)
		log.Printf("Dashboard: http://localhost%s/", addr)
		done <- server.ListenAndServe()
	}()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	select {
	case <-sigChan:
		log.Println("Shutdown signal received, gracefully stopping server...")
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			log.Printf("Server shutdown error: %v", err)
		}
	case err := <-done:
		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}

	log.Println("Server stopped")
}
