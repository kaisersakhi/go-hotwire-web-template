// Package config loads the application's configuration from the environment.
//
// Nothing outside this package reads environment variables.
package config

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
)

// Config is the application's configuration. Every field maps to one
// environment variable, listed in .env.example.
type Config struct {
	// Env is "development", "test" or "production".
	Env string `env:"APP_ENV" envDefault:"development"`

	// Addr is the address the HTTP server listens on.
	Addr string `env:"ADDR" envDefault:":3000"`

	// DatabaseURL selects the database. A postgres:// URL selects Postgres;
	// anything else is treated as a SQLite DSN.
	DatabaseURL string `env:"DATABASE_URL" envDefault:"file:storage/development.db"`

	// SessionLifetime is how long a sign-in lasts.
	SessionLifetime time.Duration `env:"SESSION_LIFETIME" envDefault:"336h"`
}

// Load parses the configuration from the environment.
func Load() (Config, error) {
	cfg, err := env.ParseAs[Config]()
	if err != nil {
		return Config{}, fmt.Errorf("load config: %w", err)
	}
	return cfg, nil
}

// IsProduction reports whether the app runs in production.
func (c Config) IsProduction() bool {
	return c.Env == "production"
}
