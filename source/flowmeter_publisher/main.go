package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"flowmeter_publisher/pkg/config"
	"flowmeter_publisher/pkg/engine"
)

func main() {
	// --- Command-line flags (can override config file) ---
	configFile := flag.String("config", "flowmeter.json", "Path to flowmeter configuration file (JSON)")
	endpoint := flag.String("endpoint", "", "PLC endpoint (overrides config)")
	natsURL := flag.String("nats", "", "NATS broker URL (overrides config)")
	tagsFile := flag.String("tags", "", "Tags CSV file (overrides config)")
	topic := flag.String("topic", "", "NATS topic (overrides config)")
	interval := flag.Duration("interval", 0, "Poll interval (overrides config)")
	flag.Parse()

	// --- Load configuration ---
	cfg, err := config.LoadConfig(*configFile)
	if err != nil {
		log.Fatalf("Failed to load configuration from %s: %v", *configFile, err)
	}

	// --- Apply command-line overrides ---
	if *endpoint != "" {
		cfg.PLC.Endpoint = *endpoint
	}
	if *natsURL != "" {
		cfg.NATS.URL = *natsURL
	}
	if *tagsFile != "" {
		cfg.Tags.File = *tagsFile
	}
	if *topic != "" {
		cfg.NATS.Topic = *topic
	}
	if *interval > 0 {
		cfg.Poll.Interval = *interval
	}

	// --- Log configuration ---
	log.Printf("═══════════════════════════════════════════════════════════════════════════")
	log.Printf("Flowmeter Publisher starting")
	log.Printf("Timestamp         : %s", time.Now().Format("2006-01-02 15:04:05 MST"))
	log.Printf("PLC Endpoint      : %s", cfg.PLC.Endpoint)
	log.Printf("PLC Name          : %s", cfg.PLC.Name)
	log.Printf("NATS Broker       : %s", cfg.NATS.URL)
	log.Printf("NATS Topic        : %s", cfg.NATS.Topic)
	log.Printf("Tags File         : %s", cfg.Tags.File)
	log.Printf("Poll Interval     : %s", cfg.Poll.Interval)
	log.Printf("Console Log Level : %s", cfg.Logging.Level)
	log.Printf("═══════════════════════════════════════════════════════════════════════════")

	// --- Create publisher engine ---
	pub, err := engine.NewPublisher(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize publisher: %v", err)
	}
	defer pub.Close()

	// --- Signal handling for clean shutdown ---
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// --- Run publisher ---
	go func() {
		<-sigCh
		log.Printf("\n╔════════════════════════════════════════════════════════════════════════════╗")
		log.Printf("║  Shutdown signal received, stopping publisher...                         ║")
		log.Printf("╚════════════════════════════════════════════════════════════════════════════╝")
		cancel()
	}()

	if err := pub.Run(ctx); err != nil {
		log.Fatalf("Publisher error: %v", err)
	}

	log.Printf("═══════════════════════════════════════════════════════════════════════════")
	log.Printf("Flowmeter Publisher stopped")
	log.Printf("═══════════════════════════════════════════════════════════════════════════")
}
