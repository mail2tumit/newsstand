package config

import (
	"log"
	"net/url"
	"os"
	"strings"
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

// DefaultWebOrigin is where the browser is sent after sign-in when
// WEB_ORIGIN is unset: the local Next.js dev server.
const DefaultWebOrigin = "http://localhost:3000"

// AuthConfig holds server-only settings for sign-in and bot defense.
// It is loaded only by the API server process (see LoadAuth), never by the
// worker, so secrets cannot leak into a process that does not need them.
type AuthConfig struct {
	GoogleClientID     string
	GoogleClientSecret string
	SessionSecret      string
	TurnstileSecret    string
	SecureCookie       bool
	// WebOrigin is the public origin of the web app; the OAuth callback
	// redirects there (plus the cookie-bound return path) because a
	// relative redirect would resolve against the API's own origin.
	// Invariant: browsers reach /api through this origin (the web app's
	// /api rewrite), which is also where Google's redirect_uri points;
	// the API's own host/port must never be used for either.
	WebOrigin string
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
		WebOrigin:          webOrigin(),
	}
}

// webOrigin reads WEB_ORIGIN, falling back to DefaultWebOrigin when unset
// or not a bare http(s) origin.
func webOrigin() string {
	raw := strings.TrimSpace(os.Getenv("WEB_ORIGIN"))
	if raw == "" {
		if os.Getenv("APP_ENV") == "production" {
			log.Printf("warning: WEB_ORIGIN unset in production; defaulting to %s (sign-in redirects will point there)", DefaultWebOrigin)
		}
		return DefaultWebOrigin
	}
	raw = strings.TrimSuffix(raw, "/")
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.Path != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.User != nil {
		log.Printf("warning: WEB_ORIGIN %q is not a bare http(s) origin; falling back to %s", raw, DefaultWebOrigin)
		return DefaultWebOrigin
	}
	return raw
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
