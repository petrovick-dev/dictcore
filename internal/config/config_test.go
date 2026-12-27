package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testConfig = `{
  "http": {"port": 8080},
  "mysql": {
    "database": "cars",
    "master": {"host": "write.example.test", "port": 3306, "user": "writer", "password": "test-write"},
    "replica": {"host": "read.example.test", "port": 3307, "user": "reader", "password": "test-read"}
  },
  "logger": {"level": "info", "opensearch": {"url": "https://search:9200", "index": "dictcore", "username": "logger", "password": "secret"}}
}`

func TestLoadReadsJSONConfig(t *testing.T) {
	got, err := Load(writeConfig(t, testConfig))
	if err != nil {
		t.Fatal(err)
	}
	if got.HTTP.Port != 8080 || got.MySQL.Database != "cars" || got.Logger.OpenSearch.Index != "dictcore" {
		t.Fatal("unexpected configuration")
	}
	if got.MySQL.Master != (MySQLEndpoint{Host: "write.example.test", Port: 3306, User: "writer", Password: "test-write"}) {
		t.Fatal("unexpected master configuration")
	}
	if got.MySQL.Replica != (MySQLEndpoint{Host: "read.example.test", Port: 3307, User: "reader", Password: "test-read"}) {
		t.Fatal("unexpected replica configuration")
	}
}

func TestLoadRequiresBothMySQLEndpoints(t *testing.T) {
	for _, tt := range []struct{ name, old, replacement, field string }{
		{"schema", `"cars"`, `""`, "mysql.database"},
		{"master host", `"write.example.test"`, `""`, "mysql.master.host"},
		{"master port", "3306", "0", "mysql.master.port"},
		{"replica host", `"read.example.test"`, `""`, "mysql.replica.host"},
		{"replica port", "3307", "65536", "mysql.replica.port"},
		{"replica user", `"reader"`, `""`, "mysql.replica.user"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			path := writeConfig(t, strings.Replace(testConfig, tt.old, tt.replacement, 1))
			if _, err := Load(path); err == nil || !strings.Contains(err.Error(), tt.field) {
				t.Fatalf("expected error for %s, got %v", tt.field, err)
			}
		})
	}
}

func TestLoadRejectsMissingOrMultipleMySQLEndpoints(t *testing.T) {
	const endpoint = `{"host":"mysql","port":3306,"user":"test"}`
	for _, tt := range []struct{ name, endpoints, field string }{
		{"missing replica", `"master":` + endpoint, "mysql.replica.host"},
		{"missing master", `"replica":` + endpoint, "mysql.master.host"},
		{"replica list", `"master":` + endpoint + `,"replica":[` + endpoint + `]`, "mysql.replica"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			input := `{"http":{"port":8080},"mysql":{"database":"cars",` + tt.endpoints + `}}`
			if _, err := Load(writeConfig(t, input)); err == nil || !strings.Contains(err.Error(), tt.field) {
				t.Fatalf("expected error for %s, got %v", tt.field, err)
			}
		})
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
