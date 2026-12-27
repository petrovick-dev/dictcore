// Package config loads and validates dictcore runtime configuration.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/go-sql-driver/mysql"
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

// MySQLConfig contains MySQL connection settings.
type MySQLConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	Database string `json:"database"`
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
	if c.MySQL.Host == "" || c.MySQL.User == "" || c.MySQL.Database == "" {
		return errors.New("mysql.host, mysql.user and mysql.database are required")
	}
	if c.MySQL.Port < 1 || c.MySQL.Port > 65535 {
		return errors.New("mysql.port must be between 1 and 65535")
	}
	if c.Logger.Level == "" {
		return errors.New("logger.level is required")
	}
	if c.Logger.OpenSearch.URL == "" || c.Logger.OpenSearch.Index == "" {
		return errors.New("logger.opensearch.url and logger.opensearch.index are required")
	}
	return nil
}

// DSN returns the MySQL data source name represented by the configuration.
func (c MySQLConfig) DSN() string {
	return (&mysql.Config{
		User:                 c.User,
		Passwd:               c.Password,
		Net:                  "tcp",
		Addr:                 c.Host + ":" + strconv.Itoa(c.Port),
		DBName:               c.Database,
		ParseTime:            true,
		AllowNativePasswords: true,
	}).FormatDSN()
}
