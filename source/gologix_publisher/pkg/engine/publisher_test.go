package engine

import (
	"context"
	"errors"
	"testing"
	"time"

	"gologix_publisher/pkg/config"
	"gologix_publisher/pkg/types"
)

type fakePLC struct {
	readErr     error
	disconnects int
}

func (f *fakePLC) BuildNATSMessage(topic, machine string, _ []types.TagDef) (*types.NATSMessage, error) {
	if f.readErr != nil {
		return nil, f.readErr
	}
	return &types.NATSMessage{Topic: topic, Machine: machine, Timestamp: time.Now()}, nil
}

func (f *fakePLC) Disconnect() error { f.disconnects++; return nil }

// TestPollSurvivesFailedReconnect replays the 2026-12-17 15:06 outage: a read
// times out, the reconnect times out, and the next poll used to dereference a
// nil client and crash the process.
func TestPollSurvivesFailedReconnect(t *testing.T) {
	broken := &fakePLC{readErr: errors.New("i/o timeout")}
	healthy := &fakePLC{}

	// Connection attempts in order: fail, fail, then succeed.
	results := []error{errors.New("dial timeout"), errors.New("dial timeout"), nil}
	attempts := 0
	p := &Publisher{
		config:    &config.Config{},
		opcClient: broken,
		connect: func(context.Context, string) (plcClient, error) {
			err := results[attempts]
			attempts++
			if err != nil {
				return nil, err
			}
			return healthy, nil
		},
	}
	ctx := context.Background()

	// Read fails, reconnect fails: no data, client cleared.
	if _, ok := p.poll(ctx); ok {
		t.Fatal("poll 1: expected no data after read error")
	}
	if broken.disconnects != 1 {
		t.Fatalf("poll 1: broken client disconnected %d times, want 1", broken.disconnects)
	}
	if p.opcClient != nil {
		t.Fatal("poll 1: client should be nil after failed reconnect")
	}

	// Still disconnected, reconnect fails again: must not panic.
	if _, ok := p.poll(ctx); ok {
		t.Fatal("poll 2: expected no data while disconnected")
	}

	// Reconnect succeeds and the same poll publishes.
	data, ok := p.poll(ctx)
	if !ok || len(data) == 0 {
		t.Fatal("poll 3: expected data after reconnect")
	}
	if p.opcClient != healthy {
		t.Fatal("poll 3: expected the new client to be kept")
	}
	if attempts != 3 {
		t.Fatalf("connect called %d times, want 3", attempts)
	}
}
