// Package config loads and validates dictcore runtime configuration.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

// Config contains all runtime settings required by dictcore.
type Config struct {
	HTTP   HTTPConfig   `json:"http"`
	MySQL  MySQLConfig  `json:"mysql"`
	Logger LoggerConfig `json:"logger"`
}

// HTTPConfig contains HTTP server settings.
type HTTPConfig struct {
	Port int `json:"port"`
}

// MySQLConfig uses the same schema on the master and the read replica.
type MySQLConfig struct {
	Database string        `json:"database"`
	Master   MySQLEndpoint `json:"master"`
	Replica  MySQLEndpoint `json:"replica"`
}

// MySQLEndpoint describes one server address and its credentials.
type MySQLEndpoint struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
}

// LoggerConfig contains application logging settings.
type LoggerConfig struct {
	Level      string           `json:"level"`
	OpenSearch OpenSearchConfig `json:"opensearch"`
}

// OpenSearchConfig contains OpenSearch logging settings.
type OpenSearchConfig struct {
	URL      string `json:"url"`
	Index    string `json:"index"`
	Username string `json:"username"`
	Password string `json:"password"`
}

// Load reads and validates the only runtime input accepted by the application.
func Load(path string) (Config, error) {
	contents, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config file %q: %w", path, err)
	}

	var cfg Config
	decoder := json.NewDecoder(bytes.NewReader(contents))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("decode config file %q: %w", path, err)
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, fmt.Errorf("invalid config file %q: %w", path, err)
	}
	return cfg, nil
}

// Validate checks whether the configuration contains valid required values.
func (c Config) Validate() error {
	if c.HTTP.Port < 1 || c.HTTP.Port > 65535 {
		return errors.New("http.port must be between 1 and 65535")
	}
	if strings.TrimSpace(c.MySQL.Database) == "" {
		return errors.New("mysql.database is required")
	}
	if err := c.MySQL.Master.validate("mysql.master"); err != nil {
		return err
	}
	if err := c.MySQL.Replica.validate("mysql.replica"); err != nil {
		return err
	}
	if c.Logger.Level == "" {
		return errors.New("logger.level is required")
	}
	if c.Logger.OpenSearch.URL == "" || c.Logger.OpenSearch.Index == "" {
		return errors.New("logger.opensearch.url and logger.opensearch.index are required")
	}
	return nil
}

func (e MySQLEndpoint) validate(path string) error {
	if strings.TrimSpace(e.Host) == "" {
		return fmt.Errorf("%s.host is required", path)
	}
	if e.Port < 1 || e.Port > 65535 {
		return fmt.Errorf("%s.port must be between 1 and 65535", path)
	}
	if strings.TrimSpace(e.User) == "" {
		return fmt.Errorf("%s.user is required", path)
	}
	return nil
}
