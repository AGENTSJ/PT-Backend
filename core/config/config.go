package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds settings read from environment variables.
type Config struct {
	Env         string // "development" or "production"
	Port        string
	DatabaseURL string // e.g. postgres://user:pass@localhost:5432/pt?sslmode=disable
	LogLevel    string // debug | info | success | warn | error

	// Auth0Domain (e.g. dev-xxxx.us.auth0.com) and Auth0Audience (the API
	// identifier) are where access tokens must come from. Both are required.
	Auth0Domain   string
	Auth0Audience string
}

// Load reads .env from the working directory if it exists, then reads the
// environment. Variables already set in the environment win over .env.
func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("load .env: %w", err)
	}

	cfg := &Config{
		Env:         getEnv("APP_ENV", "development"),
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		LogLevel:    getEnv("LOG_LEVEL", "debug"),

		Auth0Domain:   strings.TrimSuffix(strings.TrimPrefix(os.Getenv("AUTH0_DOMAIN"), "https://"), "/"),
		Auth0Audience: os.Getenv("AUTH0_AUDIENCE"),
	}
	if cfg.DatabaseURL == "" {
		return nil, errors.New("DATABASE_URL is required")
	}
	if cfg.Auth0Domain == "" || cfg.Auth0Audience == "" {
		return nil, errors.New("AUTH0_DOMAIN and AUTH0_AUDIENCE are required")
	}
	return cfg, nil
}

func (c *Config) IsProduction() bool { return c.Env == "production" }

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
