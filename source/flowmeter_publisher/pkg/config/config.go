package config

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// Config holds all publisher configuration
type Config struct {
	PLC struct {
		Endpoint string `json:"endpoint"`
		Name     string `json:"name"`
	} `json:"plc"`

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

	Logging struct {
		Level string `json:"level"` // debug, info, warn, error
	} `json:"logging"`
}

// Custom unmarshaler for Config to handle duration strings
func (c *Config) UnmarshalJSON(data []byte) error {
	type configAlias Config
	aux := &struct {
		Poll struct {
			Interval string `json:"interval"`
		} `json:"poll"`
		*configAlias
	}{
		configAlias: (*configAlias)(c),
	}

	if err := json.Unmarshal(data, aux); err != nil {
		return err
	}

	if aux.Poll.Interval != "" {
		duration, err := time.ParseDuration(aux.Poll.Interval)
		if err != nil {
			return fmt.Errorf("failed to parse poll interval: %w", err)
		}
		c.Poll.Interval = duration
	}

	return nil
}

// LoadConfig loads configuration from a JSON file
func LoadConfig(filepath string) (*Config, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	cfg := &Config{}
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config JSON: %w", err)
	}

	// Set defaults
	if cfg.Poll.Interval == 0 {
		cfg.Poll.Interval = 5 * time.Second
	}
	if cfg.Logging.Level == "" {
		cfg.Logging.Level = "info"
	}

	return cfg, nil
}
