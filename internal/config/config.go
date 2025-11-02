package config

import (
	"log"
	"os"
	"strconv"
	"time"
)

const (
	defaultListenAddr      = ":8080"
	defaultShutdownTimeout = 10 * time.Second
	defaultTransport       = "stdio"
)

// Config holds runtime settings supplied via environment variables.
type Config struct {
	ListenAddr     string
	DatabaseURL    string
	ShutdownPeriod time.Duration
	Transport      string
}

// FromEnv constructs a Config from environment variables, falling back to sensible defaults.
func FromEnv(logger *log.Logger) Config {
	cfg := Config{
		ListenAddr:     valueOrDefault("LISTEN_ADDR", defaultListenAddr),
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		Transport:      valueOrDefault("MCP_TRANSPORT", defaultTransport),
		ShutdownPeriod: defaultShutdownTimeout,
	}

	if cfg.DatabaseURL == "" {
		logger.Println("DATABASE_URL not set; defaulting to local development connection string")
		cfg.DatabaseURL = "postgres://postgres:postgres@localhost:5432/mcp_memories?sslmode=disable"
	}

	if raw := os.Getenv("SHUTDOWN_PERIOD_SECONDS"); raw != "" {
		if seconds, err := strconv.Atoi(raw); err != nil {
			logger.Printf("invalid SHUTDOWN_PERIOD_SECONDS (%s): %v; using default %s\n", raw, err, defaultShutdownTimeout)
		} else {
			cfg.ShutdownPeriod = time.Duration(seconds) * time.Second
		}
	}

	return cfg
}

func valueOrDefault(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return fallback
}
