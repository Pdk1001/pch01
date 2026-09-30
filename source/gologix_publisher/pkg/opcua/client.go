package opcua

import (
	"context"
	"fmt"
	"gologix_publisher/pkg/types"
	"strings"
	"time"

	"github.com/danomagnum/gologix"
)

// Client wraps a gologix EtherNet/IP connection to Allen-Bradley PLC
type Client struct {
	client *gologix.Client
}

// NewClient creates and connects to an Allen-Bradley PLC via EtherNet/IP
func NewClient(ctx context.Context, endpoint string) (*Client, error) {
	// endpoint format: "192.168.1.1" (just IP address)
	client := gologix.NewClient(endpoint)

	if err := client.Connect(); err != nil {
		return nil, fmt.Errorf("failed to connect to PLC at %s: %w", endpoint, err)
	}

	return &Client{client: client}, nil
}

// BuildNATSMessage constructs a NATS message from tag readings
func (c *Client) BuildNATSMessage(topic string, machine string, tagDefs []types.TagDef) (*types.NATSMessage, error) {
	message := &types.NATSMessage{
		Topic:     topic,
		Machine:   machine,
		Timestamp: time.Now(),
		Tags:      make(map[string]types.TagValue),
	}

	// Build read map with appropriate type defaults
	readMap := make(map[string]interface{})
	for _, tagDef := range tagDefs {
		if !tagDef.Enabled {
			continue
		}

		// Initialize map values based on data type
		switch strings.ToLower(tagDef.DataType) {
		case "boolean", "bool":
			readMap[tagDef.NodeID] = false
		case "integer", "int", "int16", "dint", "int32":
			readMap[tagDef.NodeID] = int32(0)
		case "long", "int64", "lint":
			readMap[tagDef.NodeID] = int64(0)
		case "real", "float", "float32":
			readMap[tagDef.NodeID] = float32(0)
		case "dreal", "double", "float64":
			readMap[tagDef.NodeID] = float64(0)
		case "string":
			readMap[tagDef.NodeID] = ""
		default:
			readMap[tagDef.NodeID] = interface{}(nil)
		}
	}

	// Read all tags at once using ReadMulti
	err := c.client.ReadMulti(readMap)
	if err != nil {
		// Log error but don't fail - return partial results
		fmt.Printf("PLC read error (partial results may follow): %v\n", err)
	}

	// Map results back to tag definitions
	for _, tagDef := range tagDefs {
		if !tagDef.Enabled {
			continue
		}

		value, exists := readMap[tagDef.NodeID]
		quality := "GOOD"
		if !exists || value == nil {
			quality = "ERROR"
			value = nil
		}

		message.Tags[tagDef.Name] = types.TagValue{
			Value:     value,
			Quality:   quality,
			Timestamp: time.Now(),
		}
	}

	return message, nil
}

// Disconnect closes the PLC connection
func (c *Client) Disconnect() error {
	if c.client != nil {
		return c.client.Disconnect()
	}
	return nil
}

