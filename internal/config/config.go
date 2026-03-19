package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Config holds application configuration.
type Config struct {
	Port     int
	TLD      string
	HTTPS    bool
	DataDir  string
	LogLevel string
}

// Load reads configuration from environment variables and applies defaults.
func Load() (*Config, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("getting home directory: %w", err)
	}

	cfg := &Config{
		Port:     80,
		TLD:      "localhost",
		HTTPS:    false,
		DataDir:  filepath.Join(home, ".noport"),
		LogLevel: "info",
	}

	if v := os.Getenv("PORTLESS_PORT"); v != "" {
		p, err := strconv.Atoi(v)
		if err != nil {
			return nil, fmt.Errorf("parsing PORTLESS_PORT: %w", err)
		}
		if p < 1 || p > 65535 {
			return nil, fmt.Errorf("PORTLESS_PORT must be between 1 and 65535, got %d", p)
		}
		cfg.Port = p
	}

	if v := os.Getenv("PORTLESS_TLD"); v != "" {
		cfg.TLD = strings.ToLower(v)
	}

	if v := os.Getenv("PORTLESS_HTTPS"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return nil, fmt.Errorf("parsing PORTLESS_HTTPS: %w", err)
		}
		cfg.HTTPS = b
	}

	if v := os.Getenv("PORTLESS_DATA_DIR"); v != "" {
		cfg.DataDir = v
	}

	if v := os.Getenv("PORTLESS_LOG_LEVEL"); v != "" {
		cfg.LogLevel = strings.ToLower(v)
	}

	if err := os.MkdirAll(cfg.DataDir, 0o755); err != nil {
		return nil, fmt.Errorf("creating data directory: %w", err)
	}

	return cfg, nil
}

// RoutesFile returns the path to the routes JSON file.
func (c *Config) RoutesFile() string {
	return filepath.Join(c.DataDir, "routes.json")
}

// CADir returns the path to the CA certificate directory.
func (c *Config) CADir() string {
	return filepath.Join(c.DataDir, "ca")
}

// PIDFile returns the path to the daemon PID file.
func (c *Config) PIDFile() string {
	return filepath.Join(c.DataDir, "noport.pid")
}

// LogFile returns the path to the daemon log file.
func (c *Config) LogFile() string {
	return filepath.Join(c.DataDir, "noport.log")
}
