package config

import (
	"io/ioutil"
	"time"

	"gopkg.in/yaml.v2"
)

// Config holds all configuration for the dashboard service
type Config struct {
	Server struct {
		Port    int    `yaml:"port"`
		Host    string `yaml:"host"`
		GinMode string `yaml:"gin_mode"`
	} `yaml:"server"`

	NATS struct {
		URL           string        `yaml:"url"`
		Subject       string        `yaml:"subject"`
		HMPSSubject   string        `yaml:"hmps_subject"`
		ReconnectWait time.Duration `yaml:"reconnect_wait"`
		MaxReconnect  int           `yaml:"max_reconnect"`
	} `yaml:"nats"`

	Dashboard struct {
		UpdateInterval time.Duration `yaml:"update_interval"`
		WebSocketPing  time.Duration `yaml:"websocket_ping"`
		DataRetention  string        `yaml:"data_retention"`
	} `yaml:"dashboard"`

	Logging struct {
		Level  string `yaml:"level"`
		Format string `yaml:"format"`
		File   string `yaml:"file"`
	} `yaml:"logging"`
}

// LoadConfig loads configuration from YAML file
func LoadConfig(filename string) (*Config, error) {
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var config Config
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, err
	}

	return &config, nil
}

// DefaultConfig returns a default configuration
func DefaultConfig() *Config {
	return &Config{
		Server: struct {
			Port    int    `yaml:"port"`
			Host    string `yaml:"host"`
			GinMode string `yaml:"gin_mode"`
		}{
			Port:    8081,
			Host:    "0.0.0.0",
			GinMode: "release",
		},
		NATS: struct {
			URL           string        `yaml:"url"`
			Subject       string        `yaml:"subject"`
			HMPSSubject   string        `yaml:"hmps_subject"`
			ReconnectWait time.Duration `yaml:"reconnect_wait"`
			MaxReconnect  int           `yaml:"max_reconnect"`
		}{
			URL:           "nats://10.109.10.8:4222",
			Subject:       "plc.PCH01",
			HMPSSubject:   "plc.HMPS",
			ReconnectWait: 2 * time.Second,
			MaxReconnect:  10,
		},
		Dashboard: struct {
			UpdateInterval time.Duration `yaml:"update_interval"`
			WebSocketPing  time.Duration `yaml:"websocket_ping"`
			DataRetention  string        `yaml:"data_retention"`
		}{
			UpdateInterval: 500 * time.Millisecond,
			WebSocketPing:  30 * time.Second,
			DataRetention:  "1h",
		},
		Logging: struct {
			Level  string `yaml:"level"`
			Format string `yaml:"format"`
			File   string `yaml:"file"`
		}{
			Level:  "info",
			Format: "json",
			File:   "dashboard.log",
		},
	}
}
