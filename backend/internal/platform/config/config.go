// Package config loads and validates process configuration from environment
// variables. A bad config fails fast at startup (backend design §20).
package config

import (
	"errors"
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
)

// Config is shared by every binary (api, ws, worker, migrate). Each binary
// reads only the fields it needs.
type Config struct {
	Env      string `env:"NEX_ENV" envDefault:"local"` // local | staging | production
	LogLevel string `env:"NEX_LOG_LEVEL" envDefault:"info"`

	HTTPAddr string `env:"NEX_HTTP_ADDR" envDefault:":8080"` // api
	WSAddr   string `env:"NEX_WS_ADDR" envDefault:":8081"`   // ws
	OpsAddr  string `env:"NEX_OPS_ADDR" envDefault:":9090"`  // worker health and metrics

	DatabaseURL     string        `env:"NEX_DATABASE_URL,required"`
	DBMaxConns      int32         `env:"NEX_DB_MAX_CONNS" envDefault:"20"`
	DBStatementTO   time.Duration `env:"NEX_DB_STATEMENT_TIMEOUT" envDefault:"5s"` // API: 5s, workers: longer
	DBLockTO        time.Duration `env:"NEX_DB_LOCK_TIMEOUT" envDefault:"2s"`
	RedisURL        string        `env:"NEX_REDIS_URL" envDefault:"redis://localhost:6379/0"`
	RequestTimeout  time.Duration `env:"NEX_REQUEST_TIMEOUT" envDefault:"10s"`
	ShutdownTimeout time.Duration `env:"NEX_SHUTDOWN_TIMEOUT" envDefault:"30s"`

	CORSAllowedOrigins []string `env:"NEX_CORS_ALLOWED_ORIGINS" envSeparator:"," envDefault:"http://localhost:3000"`
}

// Load parses the environment and validates the result.
func Load() (Config, error) {
	cfg, err := env.ParseAs[Config]()
	if err != nil {
		return Config{}, fmt.Errorf("config: %w", err)
	}
	return cfg, cfg.validate()
}

func (c Config) validate() error {
	switch c.Env {
	case "local", "test", "staging", "production":
	default:
		return fmt.Errorf("config: NEX_ENV %q is not one of local, test, staging, production", c.Env)
	}
	if c.DBMaxConns < 1 {
		return errors.New("config: NEX_DB_MAX_CONNS must be at least 1")
	}
	return nil
}

// IsProduction reports whether the process runs in production.
func (c Config) IsProduction() bool { return c.Env == "production" }
