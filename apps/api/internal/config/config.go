package config

import (
	"log"
	"os"
	"time"
)

// DefaultPollInterval is how often the feed worker re-reads its outlets.
const DefaultPollInterval = 10 * time.Minute

// Config holds runtime settings loaded from environment variables.
type Config struct {
	Port         string
	DatabaseURL  string
	PollInterval time.Duration
}

// Load reads configuration with local development defaults.
func Load() Config {
	port := os.Getenv("API_PORT")
	if port == "" {
		port = os.Getenv("PORT")
	}
	if port == "" {
		port = "8080"
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://newsstand:newsstand@localhost:5432/newsstand?sslmode=disable"
	}

	return Config{
		Port:         port,
		DatabaseURL:  dbURL,
		PollInterval: pollInterval(),
	}
}

// pollInterval reads WORKER_POLL_INTERVAL, falling back to the default rather
// than refusing to start over a typo.
func pollInterval() time.Duration {
	raw := os.Getenv("WORKER_POLL_INTERVAL")
	if raw == "" {
		return DefaultPollInterval
	}

	interval, err := time.ParseDuration(raw)
	if err != nil || interval <= 0 {
		log.Printf("warning: invalid WORKER_POLL_INTERVAL %q; using %s", raw, DefaultPollInterval)
		return DefaultPollInterval
	}
	return interval
}
