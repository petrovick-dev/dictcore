package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadReadsJSONConfig(t *testing.T) {
	path := writeConfig(t, `{
  "http": {"port": 8080},
  "mysql": {"host": "db", "port": 3306, "user": "dict_core", "password": "secret", "database": "dict_core"},
  "logger": {"level": "info", "opensearch": {"url": "https://search:9200", "index": "dictcore", "username": "logger", "password": "secret"}}
}`)

	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.HTTP.Port != 8080 || got.MySQL.Host != "db" || got.Logger.OpenSearch.Index != "dictcore" {
		t.Fatalf("unexpected config: %+v", got)
	}
	if got.MySQL.DSN() == "" {
		t.Fatal("expected MySQL DSN")
	}
}

func TestLoadRejectsUnknownFields(t *testing.T) {
	path := writeConfig(t, `{"unknown": true}`)
	if _, err := Load(path); err == nil {
		t.Fatal("expected unknown field error")
	}
}

func TestLoadRejectsInvalidConfig(t *testing.T) {
	path := writeConfig(t, `{"http":{"port":0}}`)
	if _, err := Load(path); err == nil {
		t.Fatal("expected validation error")
	}
}

func writeConfig(t *testing.T, contents string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
