package config

import (
	"log/slog"
	"testing"
)

func TestLoad_defaults(t *testing.T) {
	t.Setenv("SHIPMENT_GRPC_ADDR", "")
	t.Setenv("SHIPMENT_DB_DSN", "")
	t.Setenv("SHIPMENT_LOG_LEVEL", "")
	t.Setenv("SHIPMENT_LOG_FORMAT", "")
	t.Setenv("SHIPMENT_ENV", "")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.GRPCListenAddr != ":50051" || c.SQLiteDSN != "file:data/shipments.db" {
		t.Fatalf("%+v", c)
	}
	if c.LogLevel != slog.LevelInfo || c.LogJSON {
		t.Fatalf("level=%v json=%v", c.LogLevel, c.LogJSON)
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestLoad_productionJSONLogs(t *testing.T) {
	t.Setenv("SHIPMENT_ENV", "production")
	t.Setenv("SHIPMENT_LOG_FORMAT", "")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !c.LogJSON {
		t.Fatal("expected JSON logs in production")
	}
}

func TestLoad_explicitJSON(t *testing.T) {
	t.Setenv("SHIPMENT_LOG_FORMAT", "json")
	t.Setenv("SHIPMENT_ENV", "")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !c.LogJSON {
		t.Fatal("expected JSON")
	}
}

func TestNewLogger_smoke(t *testing.T) {
	c := Config{LogLevel: slog.LevelWarn, LogJSON: true}
	log := NewLogger(c)
	log.Warn("smoke")
}
