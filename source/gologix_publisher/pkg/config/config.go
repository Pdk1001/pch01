package config

import (
	"encoding/json"
	"os"
	"time"
)

// Config holds all machine publisher configuration
type Config struct {
	Machine struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"machine"`

	OPC struct {
		Endpoint string `json:"endpoint"`
	} `json:"opc"`

	NATS struct {
		URL   string `json:"url"`
		Topic string `json:"topic"`
	} `json:"nats"`

	Tags struct {
		File string `json:"file"`
	} `json:"tags"`

	Poll struct {
		Interval time.Duration `json:"interval"`
	} `json:"poll"`
}

// Custom JSON unmarshaler for Config to handle time.Duration
func (c *Config) UnmarshalJSON(data []byte) error {
	type ConfigAlias Config
	aux := &struct {
		Poll struct {
			Interval string `json:"interval"`
		} `json:"poll"`
		*ConfigAlias
	}{
		ConfigAlias: (*ConfigAlias)(c),
	}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	// Parse interval as duration string (e.g., "1s", "100ms")
	if aux.Poll.Interval != "" {
		dur, err := time.ParseDuration(aux.Poll.Interval)
		if err != nil {
			return err
		}
		c.Poll.Interval = dur
	}

	return nil
}

// LoadConfig reads and parses a JSON configuration file
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		// Set defaults before unmarshalling
	}

	// Set sensible defaults
	cfg.OPC.Endpoint = "opc.tcp://10.109.10.8:49320"
	cfg.NATS.URL = "nats://10.109.10.8:4222"
	cfg.Poll.Interval = time.Second

	// Parse JSON (overrides defaults)
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}
