package config

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
)

type Config struct {
	GRPCListenAddr string
	SQLiteDSN      string
	LogLevel       slog.Level
	LogJSON        bool
}

func Load() (Config, error) {
	c := Config{
		GRPCListenAddr: strings.TrimSpace(os.Getenv("SHIPMENT_GRPC_ADDR")),
		SQLiteDSN:      strings.TrimSpace(os.Getenv("SHIPMENT_DB_DSN")),
	}
	if c.GRPCListenAddr == "" {
		c.GRPCListenAddr = ":50051"
	}
	if c.SQLiteDSN == "" {
		c.SQLiteDSN = "file:data/shipments.db"
	}

	switch strings.ToLower(strings.TrimSpace(os.Getenv("SHIPMENT_LOG_LEVEL"))) {
	case "debug":
		c.LogLevel = slog.LevelDebug
	case "warn", "warning":
		c.LogLevel = slog.LevelWarn
	case "error":
		c.LogLevel = slog.LevelError
	default:
		c.LogLevel = slog.LevelInfo
	}

	format := strings.ToLower(strings.TrimSpace(os.Getenv("SHIPMENT_LOG_FORMAT")))
	env := strings.ToLower(strings.TrimSpace(os.Getenv("SHIPMENT_ENV")))
	c.LogJSON = format == "json" || (format == "" && env == "production")

	return c, nil
}

func NewLogger(c Config) *slog.Logger {
	opts := &slog.HandlerOptions{Level: c.LogLevel}
	var h slog.Handler
	if c.LogJSON {
		h = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		h = slog.NewTextHandler(os.Stdout, opts)
	}
	return slog.New(h)
}

func (c Config) DefaultDataDir() string {
	if c.SQLiteDSN == "file:data/shipments.db" {
		return "data"
	}
	return ""
}

func (c Config) Validate() error {
	if c.GRPCListenAddr == "" {
		return fmt.Errorf("SHIPMENT_GRPC_ADDR is empty")
	}
	if c.SQLiteDSN == "" {
		return fmt.Errorf("SHIPMENT_DB_DSN is empty")
	}
	return nil
}
