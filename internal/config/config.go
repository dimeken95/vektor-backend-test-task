package config

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
)

// Config holds runtime settings loaded from the environment.
type Config struct {
	GRPCListenAddr string
	SQLiteDSN      string
	LogLevel       slog.Level
	LogJSON        bool
}

// Load reads configuration from environment variables.
//
// SHIPMENT_GRPC_ADDR      — gRPC listen address (default ":50051").
// SHIPMENT_DB_DSN         — SQLite DSN for modernc driver (default "file:data/shipments.db").
// SHIPMENT_LOG_LEVEL      — debug|info|warn|error (default info).
// SHIPMENT_LOG_FORMAT     — text|json (default text; json if SHIPMENT_ENV=production).
// SHIPMENT_ENV            — if "production", JSON logs by default.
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

// NewLogger builds a structured logger according to config.
func NewLogger(c Config) *slog.Logger {
	opts := &slog.HandlerOptions{Level: c.LogLevel}
	var h slog.Handler
	if c.LogJSON {
		h = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		h = slog.NewTextHandler(os.Stdout, opts)
	}
	return slog.New(h).With(slog.String("service", "shipment-api"))
}

// DefaultDataDir returns a relative directory to create when using the default SQLite path.
func (c Config) DefaultDataDir() string {
	if c.SQLiteDSN == "file:data/shipments.db" {
		return "data"
	}
	return ""
}

// Validate returns an error if configuration is inconsistent.
func (c Config) Validate() error {
	if c.GRPCListenAddr == "" {
		return fmt.Errorf("grpc listen addr is empty")
	}
	if c.SQLiteDSN == "" {
		return fmt.Errorf("sqlite dsn is empty")
	}
	return nil
}
