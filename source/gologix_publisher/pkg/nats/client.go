package nats

import (
	"fmt"
	"log"
	"time"

	natsgo "github.com/nats-io/nats.go"
)

// Client wraps a NATS connection
type Client struct {
	conn *natsgo.Conn
}

// NewClient creates and connects to a NATS broker
func NewClient(natsURL string) (*Client, error) {
	nc, err := natsgo.Connect(natsURL,
		natsgo.RetryOnFailedConnect(true),
		natsgo.MaxReconnects(-1),
		natsgo.ReconnectWait(5*time.Second),
		natsgo.DisconnectErrHandler(func(c *natsgo.Conn, err error) {
			log.Printf("NATS disconnected: %v", err)
		}),
		natsgo.ReconnectHandler(func(c *natsgo.Conn) {
			log.Printf("NATS reconnected to %s", c.ConnectedUrl())
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to NATS at %s: %w", natsURL, err)
	}

	return &Client{conn: nc}, nil
}

// Publish publishes a message to a NATS topic
func (c *Client) Publish(topic string, data []byte) error {
	if c.conn == nil {
		return fmt.Errorf("NATS client not initialized")
	}

	if err := c.conn.Publish(topic, data); err != nil {
		return fmt.Errorf("failed to publish to topic %s: %w", topic, err)
	}

	return nil
}

// Close closes the NATS connection
func (c *Client) Close() {
	if c.conn != nil {
		c.conn.Close()
	}
}
