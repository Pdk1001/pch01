package opcua

import (
	"context"
	"fmt"
	"gologix_publisher/pkg/types"
	"time"

	"github.com/gopcua/opcua"
	"github.com/gopcua/opcua/ua"
)

// Client wraps an OPC UA connection
type Client struct {
	client *opcua.Client
}

// NewClient creates and connects to an OPC UA server
func NewClient(ctx context.Context, endpoint string) (*Client, error) {
	client, err := opcua.NewClient(endpoint, opcua.SecurityMode(ua.MessageSecurityModeNone))
	if err != nil {
		return nil, fmt.Errorf("failed to create OPC UA client: %w", err)
	}

	if err := client.Connect(ctx); err != nil {
		return nil, fmt.Errorf("failed to connect to OPC UA server at %s: %w", endpoint, err)
	}

	return &Client{client: client}, nil
}

// PollAndBuild reads all enabled tags from OPC UA in a single batch and builds the NATS message
func (c *Client) PollAndBuild(ctx context.Context, tags []types.TagDef, topic, machineID string) (*types.NATSMessage, error) {
	if len(tags) == 0 {
		return nil, fmt.Errorf("no tags to poll")
	}

	nodeIDs := make([]*ua.ReadValueID, len(tags))
	for i, t := range tags {
		id, err := ua.ParseNodeID(t.NodeID)
		if err != nil {
			return nil, fmt.Errorf("failed to parse node ID %s for tag %s: %w", t.NodeID, t.Name, err)
		}
		nodeIDs[i] = &ua.ReadValueID{NodeID: id}
	}

	req := &ua.ReadRequest{
		MaxAge:             0,
		TimestampsToReturn: ua.TimestampsToReturnBoth,
		NodesToRead:        nodeIDs,
	}

	resp, err := c.client.Read(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to read from OPC UA: %w", err)
	}

	if resp.Results == nil || len(resp.Results) != len(tags) {
		return nil, fmt.Errorf("unexpected response: expected %d results, got %d", len(tags), len(resp.Results))
	}

	tagValues := make(map[string]types.TagValue, len(tags))
	now := time.Now()

	for i, result := range resp.Results {
		tv := types.TagValue{Timestamp: now}

		if result.Status == ua.StatusOK {
			tv.Quality = "Good"
			tv.Value = ExtractValue(result.Value)
			if !result.SourceTimestamp.IsZero() {
				tv.Timestamp = result.SourceTimestamp
			}
		} else {
			tv.Quality = "Bad"
			tv.Value = nil
		}

		tagValues[tags[i].Name] = tv
	}

	return &types.NATSMessage{
		Topic:     topic,
		Machine:   machineID,
		Timestamp: now,
		Tags:      tagValues,
	}, nil
}

// ExtractValue unwraps the OPC UA Variant into a plain Go type suitable for JSON marshalling
func ExtractValue(v *ua.Variant) interface{} {
	if v == nil {
		return nil
	}

	switch v.Type() {
	case ua.TypeIDBoolean:
		return v.Bool()
	case ua.TypeIDSByte, ua.TypeIDByte:
		return v.Int()
	case ua.TypeIDInt16, ua.TypeIDUint16, ua.TypeIDInt32, ua.TypeIDUint32,
		ua.TypeIDInt64, ua.TypeIDUint64:
		return v.Int()
	case ua.TypeIDFloat:
		return float64(v.Float())
	case ua.TypeIDDouble:
		return v.Float()
	case ua.TypeIDString:
		return v.String()
	default:
		return v.Value()
	}
}

// Close closes the OPC UA connection
func (c *Client) Close(ctx context.Context) error {
	if c.client != nil {
		return c.client.Close(ctx)
	}
	return nil
}
