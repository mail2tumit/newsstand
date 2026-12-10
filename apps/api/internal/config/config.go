package config

import "os"

// Config holds runtime settings loaded from environment variables.
type Config struct {
	Port        string
	DatabaseURL string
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
		Port:        port,
		DatabaseURL: dbURL,
	}
}
