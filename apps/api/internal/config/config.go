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

// AuthConfig holds server-only settings for sign-in and bot defense.
// It is loaded only by the API server process (see LoadAuth), never by the
// worker, so secrets cannot leak into a process that does not need them.
type AuthConfig struct {
	GoogleClientID     string
	GoogleClientSecret string
	SessionSecret      string
	TurnstileSecret    string
	SecureCookie       bool
}

// LoadAuth reads the auth-related environment for the API server.
// SecureCookie defaults on in production (APP_ENV=production) and can be
// forced either way with COOKIE_SECURE=true/false for local HTTPS setups.
func LoadAuth() AuthConfig {
	secure := os.Getenv("APP_ENV") == "production"
	if raw := os.Getenv("COOKIE_SECURE"); raw == "true" {
		secure = true
	} else if raw == "false" {
		secure = false
	}
	return AuthConfig{
		GoogleClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		SessionSecret:      os.Getenv("SESSION_SECRET"),
		TurnstileSecret:    os.Getenv("TURNSTILE_SECRET_KEY"),
		SecureCookie:       secure,
	}
}

// GoogleConfigured reports whether sign-in can run at all.
func (c AuthConfig) GoogleConfigured() bool {
	return c.GoogleClientID != "" && c.GoogleClientSecret != "" && c.SessionSecret != ""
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
