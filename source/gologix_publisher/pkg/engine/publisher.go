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

// plcClient is the part of the PLC connection the poll loop uses.
type plcClient interface {
	BuildNATSMessage(topic string, machine string, tagDefs []types.TagDef) (*types.NATSMessage, error)
	Disconnect() error
}

// connectPLC opens a PLC connection. It never returns a nil client with a
// nil error.
type connectPLC func(ctx context.Context, endpoint string) (plcClient, error)

func connectOPCUA(ctx context.Context, endpoint string) (plcClient, error) {
	c, err := opcua.NewClient(ctx, endpoint)
	if err != nil {
		return nil, err
	}
	return c, nil
}

// Publisher manages the OPC UA polling and NATS publishing lifecycle
type Publisher struct {
	config     *config.Config
	opcClient  plcClient // nil while disconnected
	connect    connectPLC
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
		connect:    connectOPCUA,
		natsClient: natsClient,
		tags:       loadedTags,
	}, nil
}

// Run starts the publisher main loop
func (p *Publisher) Run(ctx context.Context) error {
	// Connect to OPC UA (will be retried in the loop if it fails)
	client, err := p.connect(ctx, p.config.OPC.Endpoint)
	if err != nil {
		return fmt.Errorf("failed to connect to OPC UA: %w", err)
	}
	p.opcClient = client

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
			data, ok := p.poll(ctx)
			if !ok {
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

// poll reads the PLC once and returns the marshalled message. While the PLC
// is disconnected it tries one reconnect per call and skips the poll, so a
// controller outage never leaves the loop calling a nil client.
func (p *Publisher) poll(ctx context.Context) ([]byte, bool) {
	if p.opcClient == nil {
		client, err := p.connect(ctx, p.config.OPC.Endpoint)
		if err != nil {
			log.Printf("PLC reconnect failed: %v — will retry next cycle", err)
			return nil, false
		}
		p.opcClient = client
		log.Printf("PLC reconnected successfully")
	}

	msg, err := p.opcClient.BuildNATSMessage(p.config.NATS.Topic, p.config.Machine.ID, p.tags)
	if err != nil {
		log.Printf("Poll error: %v — attempting PLC reconnect", err)
		p.opcClient.Disconnect()
		p.opcClient = nil

		client, err := p.connect(ctx, p.config.OPC.Endpoint)
		if err != nil {
			log.Printf("PLC reconnect failed: %v — will retry next cycle", err)
			return nil, false
		}
		p.opcClient = client
		log.Printf("PLC reconnected successfully")
		return nil, false
	}

	data, err := json.Marshal(msg)
	if err != nil {
		log.Printf("JSON marshal error: %v", err)
		return nil, false
	}
	return data, true
}

// Close closes all connections
func (p *Publisher) Close() error {
	var errs []error

	if p.opcClient != nil {
		if err := p.opcClient.Disconnect(); err != nil {
			errs = append(errs, err)
		}
	}

	if p.natsClient != nil {
		p.natsClient.Close()
	}

	if len(errs) > 0 {
		return fmt.Errorf("errors during close: %v", errs)
	}

	return nil
}
