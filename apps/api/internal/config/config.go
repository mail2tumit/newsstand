package config

import (
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"strconv"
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

// DefaultMatchSyncInterval is how often the match sync polls football-data.org.
// Default 15 minutes so a startup burst stays under the provider's
// ten-requests-per-minute free-tier cap.
const (
	DefaultMatchSyncInterval = 15 * time.Minute
	DefaultMatchSyncFromDays = -3
	DefaultMatchSyncToDays   = 14
)

// DefaultMatchSyncCodes are the default competition codes the match sync
// polls when COMPETITION_CODES is unset. It covers the two seeded
// competitions the sync can update in place.
var DefaultMatchSyncCodes = []string{"PL", "CL"}

// MatchSyncConfig holds worker-only settings for the match sync job.
// It is loaded only by the worker process (see LoadMatchSyncConfig),
// never by the API server, so the token stays worker-only.
type MatchSyncConfig struct {
	Token            string
	Interval         time.Duration
	CompetitionCodes []string
	FromDays         int
	ToDays           int
}

// LoadMatchSyncConfig reads the match sync settings from environment.
// FOOTBALL_DATA_API_TOKEN is required; when unset the match sync job is
// disabled at the worker level.
func LoadMatchSyncConfig() MatchSyncConfig {
	codes := strings.Split(strings.TrimSpace(os.Getenv("COMPETITION_CODES")), ",")
	codes = normalizeCodes(codes)
	if len(codes) == 0 {
		codes = DefaultMatchSyncCodes
	}
	if len(codes) > MaxCompetitionCodes {
		codes = codes[:MaxCompetitionCodes]
	}

	interval := matchSyncInterval()
	fromDays, toDays := matchSyncDateWindow()

	return MatchSyncConfig{
		Token:            os.Getenv("FOOTBALL_DATA_API_TOKEN"),
		Interval:         interval,
		CompetitionCodes: codes,
		FromDays:         fromDays,
		ToDays:           toDays,
	}
}

// MaxCompetitionCodes caps configured competitions so one startup burst
// (1 competitions request + 1 matches request per competition) stays under
// the provider free tier's 10-requests-per-minute limit.
const MaxCompetitionCodes = 8

// normalizeCodes upper-cases, trims, drops empties, and de-duplicates.
func normalizeCodes(codes []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, c := range codes {
		c = strings.ToUpper(strings.TrimSpace(c))
		if c == "" || seen[c] {
			continue
		}
		seen[c] = true
		out = append(out, c)
	}
	return out
}

// matchSyncInterval reads WORKER_MATCH_SYNC_INTERVAL, defaulting to
// DefaultMatchSyncInterval rather than refusing to start over a typo.
func matchSyncInterval() time.Duration {
	raw := os.Getenv("WORKER_MATCH_SYNC_INTERVAL")
	if raw == "" {
		return DefaultMatchSyncInterval
	}
	interval, err := time.ParseDuration(raw)
	if err != nil || interval <= 0 {
		log.Printf("warning: invalid WORKER_MATCH_SYNC_INTERVAL %q; using %s", raw, DefaultMatchSyncInterval)
		return DefaultMatchSyncInterval
	}
	return interval
}

// matchSyncDateWindow reads MATCH_SYNC_FROM_DAYS and MATCH_SYNC_TO_DAYS,
// defaulting to the spec window (3 days back to 14 days ahead).
func matchSyncDateWindow() (int, int) {
	fromDays := matchSyncDay("MATCH_SYNC_FROM_DAYS", DefaultMatchSyncFromDays)
	toDays := matchSyncDay("MATCH_SYNC_TO_DAYS", DefaultMatchSyncToDays)
	if toDays < fromDays {
		toDays = fromDays
	}
	return fromDays, toDays
}

// matchSyncDay reads one day-offset env var, defaulting on error.
func matchSyncDay(name string, def int) int {
	raw := os.Getenv(name)
	if raw == "" {
		return def
	}
	v, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		log.Printf("warning: invalid %s %q; using %d", name, raw, def)
		return def
	}
	return v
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
		return DefaultWebOrigin
	}
	raw = strings.TrimSuffix(raw, "/")
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.Path != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.User != nil {
		// Never echo the raw value: a misconfigured WEB_ORIGIN with embedded
		// userinfo would leak credentials into logs. Report the class only.
		log.Printf("warning: WEB_ORIGIN is not a bare http(s) origin; falling back to %s", DefaultWebOrigin)
		return DefaultWebOrigin
	}
	return raw
}

// ValidateProduction enforces the production fail-fast rules for the API
// server: in production (APP_ENV=production) WEB_ORIGIN must be a bare
// HTTPS origin (never the localhost default) and TURNSTILE_SECRET_KEY must
// be set. Outside production it always returns nil, preserving today's
// local-development defaults and warnings. The server boot path must call
// this immediately after LoadAuth and refuse to start on error; the worker
// never loads auth config and is unaffected. Google credentials are
// deliberately not required here: absent Google config degrades sign-in to
// a loud 503 rather than crashing reads.
func (c AuthConfig) ValidateProduction() error {
	if os.Getenv("APP_ENV") != "production" {
		return nil
	}
	// Validate the raw env value, not c.WebOrigin: webOrigin() substitutes
	// the localhost default on invalid input, which misnames the failure
	// (and, via errors below, must never echo the operator-supplied value
	// — embedded userinfo would leak credentials into logs).
	raw := strings.TrimSuffix(strings.TrimSpace(os.Getenv("WEB_ORIGIN")), "/")
	if raw == "" {
		return fmt.Errorf("WEB_ORIGIN must be set to a bare HTTPS origin in production")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return fmt.Errorf("WEB_ORIGIN must be a bare HTTPS origin in production")
	}
	// Trim a single trailing dot ("localhost.") before the loopback checks.
	// Exotic loopback forms (e.g. shorthand IPs like 127.1) are left to the
	// operator: they are self-inflicted misconfiguration, not a bypass of
	// the default posture.
	host := strings.TrimSuffix(u.Hostname(), ".")
	lowerHost := strings.ToLower(host)
	if lowerHost == "localhost" || strings.HasSuffix(lowerHost, ".localhost") {
		return fmt.Errorf("WEB_ORIGIN must not point at localhost in production")
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		return fmt.Errorf("WEB_ORIGIN must not point at localhost in production")
	}
	if strings.TrimSpace(c.TurnstileSecret) == "" {
		return fmt.Errorf("TURNSTILE_SECRET_KEY must be set in production")
	}
	return nil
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
