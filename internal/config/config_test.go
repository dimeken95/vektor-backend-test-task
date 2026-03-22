package config

import (
	"log/slog"
	"testing"
)

func TestLoad_emptyEnvUsesDefaults(t *testing.T) {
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

func TestLoad_productionForcesJSON(t *testing.T) {
	t.Setenv("SHIPMENT_ENV", "production")
	t.Setenv("SHIPMENT_LOG_FORMAT", "")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !c.LogJSON {
		t.Fatal("expected json logging")
	}
}

func TestLoad_logFormatJSON(t *testing.T) {
	t.Setenv("SHIPMENT_LOG_FORMAT", "json")
	t.Setenv("SHIPMENT_ENV", "")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !c.LogJSON {
		t.Fatal("expected json")
	}
}

func TestNewLogger_noPanic(t *testing.T) {
	_ = NewLogger(Config{LogLevel: slog.LevelError, LogJSON: true})
}
