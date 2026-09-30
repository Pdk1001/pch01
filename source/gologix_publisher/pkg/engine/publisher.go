package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"gologix_publisher/pkg/config"
	"gologix_publisher/pkg/nats"
	"gologix_publisher/pkg/opcua"
	"gologix_publisher/pkg/tags"
	"gologix_publisher/pkg/types"
	"log"
	"time"
)

// Publisher manages the OPC UA polling and NATS publishing lifecycle
type Publisher struct {
	config     *config.Config
	opcClient  *opcua.Client
	natsClient *nats.Client
	tags       []types.TagDef
}

// NewPublisher creates a new publisher instance
func NewPublisher(cfg *config.Config) (*Publisher, error) {
	// Load tags from CSV
	loadedTags, err := tags.LoadTags(cfg.Tags.File)
	if err != nil {
		return nil, fmt.Errorf("failed to load tags: %w", err)
	}

	if len(loadedTags) == 0 {
		return nil, fmt.Errorf("no enabled tags found in %s", cfg.Tags.File)
	}

	log.Printf("Loaded %d enabled tags from %s", len(loadedTags), cfg.Tags.File)

	// Create NATS client
	natsClient, err := nats.NewClient(cfg.NATS.URL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to NATS: %w", err)
	}

	log.Printf("Connected to NATS at %s", cfg.NATS.URL)

	return &Publisher{
		config:     cfg,
		natsClient: natsClient,
		tags:       loadedTags,
	}, nil
}

// Run starts the publisher main loop
func (p *Publisher) Run(ctx context.Context) error {
	// Connect to OPC UA (will be retried in the loop if it fails)
	var err error
	p.opcClient, err = opcua.NewClient(ctx, p.config.OPC.Endpoint)
	if err != nil {
		return fmt.Errorf("failed to connect to OPC UA: %w", err)
	}

	log.Printf("Connected to OPC UA at %s", p.config.OPC.Endpoint)

	ticker := time.NewTicker(p.config.Poll.Interval)
	defer ticker.Stop()

	log.Printf("Publishing to NATS topic %s every %s", p.config.NATS.Topic, p.config.Poll.Interval)

	for {
		select {
		case <-ctx.Done():
			log.Printf("Publisher context cancelled, shutting down...")
			return nil

		case <-ticker.C:
			// Poll OPC UA and build message
			msg, err := p.opcClient.PollAndBuild(ctx, p.tags, p.config.NATS.Topic, p.config.Machine.ID)
			if err != nil {
				log.Printf("Poll error: %v — attempting OPC UA reconnect", err)
				p.opcClient.Close(ctx)

				// Try to reconnect
				p.opcClient, err = opcua.NewClient(ctx, p.config.OPC.Endpoint)
				if err != nil {
					log.Printf("OPC UA reconnect failed: %v — will retry next cycle", err)
				} else {
					log.Printf("OPC UA reconnected successfully")
				}
				continue
			}

			// Marshal to JSON
			data, err := json.Marshal(msg)
			if err != nil {
				log.Printf("JSON marshal error: %v", err)
				continue
			}

			// Publish to NATS
			if err := p.natsClient.Publish(p.config.NATS.Topic, data); err != nil {
				log.Printf("NATS publish error: %v", err)
				// Continue polling even if publish fails
			}
		}
	}
}

// Close closes all connections
func (p *Publisher) Close() error {
	var errs []error

	if p.opcClient != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		if err := p.opcClient.Close(ctx); err != nil {
			errs = append(errs, err)
		}
		cancel()
	}

	if p.natsClient != nil {
		p.natsClient.Close()
	}

	if len(errs) > 0 {
		return fmt.Errorf("errors during close: %v", errs)
	}

	return nil
}
