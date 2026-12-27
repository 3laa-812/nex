// Package config loads and validates process configuration from environment
// variables. A bad config fails fast at startup (backend design §20).
package config

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
)

// Config is shared by every binary (api, ws, worker, migrate). Each binary
// reads only the fields it needs.
type Config struct {
	Env      string `env:"NEX_ENV" envDefault:"local"` // local | staging | production
	LogLevel string `env:"NEX_LOG_LEVEL" envDefault:"info"`

	HTTPAddr string `env:"NEX_HTTP_ADDR"`                   // api; empty falls back to PORT or :8080
	WSAddr   string `env:"NEX_WS_ADDR"`                     // ws; empty falls back to PORT or :8081
	OpsAddr  string `env:"NEX_OPS_ADDR" envDefault:":9090"` // worker health and metrics
	// Port is supplied by Railway for public services. It is a fallback for
	// HTTPAddr (api) and WSAddr (ws) when those are not set explicitly.
	Port string `env:"PORT"`

	DatabaseURL     string        `env:"NEX_DATABASE_URL,required"`
	DBMaxConns      int32         `env:"NEX_DB_MAX_CONNS" envDefault:"20"`
	DBStatementTO   time.Duration `env:"NEX_DB_STATEMENT_TIMEOUT" envDefault:"5s"` // API: 5s, workers: longer
	DBLockTO        time.Duration `env:"NEX_DB_LOCK_TIMEOUT" envDefault:"2s"`
	RedisURL        string        `env:"NEX_REDIS_URL"`
	TrustedProxies  []string      `env:"NEX_TRUSTED_PROXIES" envSeparator:","`
	RequestTimeout  time.Duration `env:"NEX_REQUEST_TIMEOUT" envDefault:"10s"`
	ShutdownTimeout time.Duration `env:"NEX_SHUTDOWN_TIMEOUT" envDefault:"30s"`

	CORSAllowedOrigins []string `env:"NEX_CORS_ALLOWED_ORIGINS" envSeparator:"," envDefault:"http://localhost:3000"`

	// Google sign-in. When empty, Google exchange is disabled (Noop provider).
	GoogleClientID string `env:"NEX_GOOGLE_CLIENT_ID"`

	// Meeting links (mentoring). Any Jitsi-compatible public HTTPS base URL.
	// The default is the public Jitsi Meet server; set NEX_MEETING_BASE_URL to
	// a self-hosted instance in production.
	MeetingBaseURL string `env:"NEX_MEETING_BASE_URL" envDefault:"https://meet.jit.si"`

	// Auth (backend design §16, ADR-0007). Staging and production must set the
	// key file; local development falls back to an ephemeral key.
	AuthPrivateKeyFile string        `env:"NEX_AUTH_PRIVATE_KEY_FILE"`
	AuthPrivateKeyPEM  string        `env:"NEX_AUTH_PRIVATE_KEY_PEM"`
	AuthKID            string        `env:"NEX_AUTH_KID" envDefault:"local-1"`
	AuthActiveKID      string        `env:"NEX_AUTH_ACTIVE_KID"`
	AuthPublicKeysFile string        `env:"NEX_AUTH_PUBLIC_KEYS_FILE"`
	AuthIssuer         string        `env:"NEX_AUTH_ISSUER" envDefault:"nex"`
	AuthAudience       string        `env:"NEX_AUTH_AUDIENCE" envDefault:"nex-app"`
	AuthAccessTTL      time.Duration `env:"NEX_AUTH_ACCESS_TTL" envDefault:"15m"`

	// Rate limiting (api). The coarse IP class protects every route; auth and
	// payment routes use strict classes when they land.
	RateLimitEnabled  bool          `env:"NEX_RATE_LIMIT_ENABLED" envDefault:"true"`
	RateLimitIPLimit  int           `env:"NEX_RATE_LIMIT_IP" envDefault:"600"`
	RateLimitIPWindow time.Duration `env:"NEX_RATE_LIMIT_IP_WINDOW" envDefault:"1m"`
	// Strict limits for unauthenticated auth routes (exchange/refresh).
	RateLimitAuthLimit  int           `env:"NEX_RATE_LIMIT_AUTH" envDefault:"20"`
	RateLimitAuthWindow time.Duration `env:"NEX_RATE_LIMIT_AUTH_WINDOW" envDefault:"1m"`

	// Outbox relay (worker). Batch 500 and poll 500 ms are the documented
	// defaults; several relays may run at once.
	OutboxBatch  int32         `env:"NEX_OUTBOX_BATCH" envDefault:"500"`
	OutboxPoll   time.Duration `env:"NEX_OUTBOX_POLL" envDefault:"500ms"`
	OutboxRelays int           `env:"NEX_OUTBOX_RELAYS" envDefault:"4"`

	// River workers per queue (worker).
	QueueCritical int `env:"NEX_WORKER_QUEUE_CRITICAL" envDefault:"10"`
	QueueDefault  int `env:"NEX_WORKER_QUEUE_DEFAULT" envDefault:"20"`
	QueueBulk     int `env:"NEX_WORKER_QUEUE_BULK" envDefault:"4"`

	// Object storage for media (SeaweedFS locally, any S3-compatible service in
	// production). With an empty endpoint, media processing is disabled.
	S3Endpoint   string        `env:"NEX_S3_ENDPOINT"`
	S3Region     string        `env:"NEX_S3_REGION" envDefault:"us-east-1"`
	S3Bucket     string        `env:"NEX_S3_BUCKET" envDefault:"nex-uploads"`
	S3AccessKey  string        `env:"NEX_S3_ACCESS_KEY"`
	S3SecretKey  string        `env:"NEX_S3_SECRET_KEY"`
	S3PresignTTL time.Duration `env:"NEX_S3_PRESIGN_TTL" envDefault:"5m"`

	// UploadDailyLimit is the number of presigned uploads one owner may make in
	// 24 h (design: 40 per day).
	UploadDailyLimit int `env:"NEX_UPLOAD_DAILY_LIMIT" envDefault:"40"`

	// ClamAV scans uploads before they become available. With an empty address,
	// uploads are type-checked but the scan state is skipped.
	ClamAVAddr string `env:"NEX_CLAMAV_ADDR"`

	// Notifications (M11). Empty VAPID keys disable Web Push; an empty SMTP
	// address disables email delivery. AppURL is used in email links.
	AppURL                string `env:"NEX_APP_URL" envDefault:"http://localhost:3000"`
	NotifyVAPIDPublicKey  string `env:"NEX_VAPID_PUBLIC_KEY"`
	NotifyVAPIDPrivateKey string `env:"NEX_VAPID_PRIVATE_KEY"`
	NotifyVAPIDSubject    string `env:"NEX_VAPID_SUBJECT" envDefault:"mailto:admin@nex.local"`
	NotifySMTPAddr        string `env:"NEX_SMTP_ADDR"`
	NotifySMTPFrom        string `env:"NEX_SMTP_FROM"`
	NotifySMTPUsername    string `env:"NEX_SMTP_USERNAME"`
	NotifySMTPPassword    string `env:"NEX_SMTP_PASSWORD"`
	// Brevo HTTPS transactional API. Used on hosts that block outbound SMTP
	// (e.g. Railway free plans). An empty key disables this transport.
	NotifyBrevoAPIKey string `env:"NEX_BREVO_API_KEY"`
}

// Load parses the environment and validates the result.
func Load() (Config, error) {
	cfg, err := env.ParseAs[Config]()
	if err != nil {
		return Config{}, fmt.Errorf("config: %w", err)
	}
	if err := cfg.normalize(); err != nil {
		return Config{}, err
	}
	return cfg, cfg.validate()
}

// normalize applies Railway PORT fallbacks and trims auth key inputs. It runs
// before validation so empty values become clear configuration errors.
func (c *Config) normalize() error {
	c.AuthPrivateKeyFile = strings.TrimSpace(c.AuthPrivateKeyFile)
	c.AuthPrivateKeyPEM = strings.TrimSpace(c.AuthPrivateKeyPEM)
	c.AuthPublicKeysFile = strings.TrimSpace(c.AuthPublicKeysFile)
	c.NotifyBrevoAPIKey = strings.TrimSpace(c.NotifyBrevoAPIKey)
	c.RedisURL = strings.TrimSpace(c.RedisURL)
	if !c.IsDeployed() && c.RedisURL == "" {
		c.RedisURL = "redis://localhost:6379/0"
	}
	if strings.TrimSpace(c.Port) != "" {
		port, err := parsePort(c.Port)
		if err != nil {
			return err
		}
		railwayAddr := ":" + strconv.Itoa(port)
		if strings.TrimSpace(c.HTTPAddr) == "" {
			c.HTTPAddr = railwayAddr
		}
		if strings.TrimSpace(c.WSAddr) == "" {
			c.WSAddr = railwayAddr
		}
	}
	if strings.TrimSpace(c.HTTPAddr) == "" {
		c.HTTPAddr = ":8080"
	}
	if strings.TrimSpace(c.WSAddr) == "" {
		c.WSAddr = ":8081"
	}
	return nil
}

// parsePort validates a Railway PORT value and returns its numeric value.
func parsePort(raw string) (int, error) {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, ":")
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 || n > 65535 {
		return 0, fmt.Errorf("config: PORT must be a valid TCP port (1-65535), got %q", raw)
	}
	return n, nil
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
	if c.OutboxBatch < 1 || c.OutboxBatch > 5000 {
		return errors.New("config: NEX_OUTBOX_BATCH must be between 1 and 5000")
	}
	if c.OutboxRelays < 1 || c.OutboxRelays > 16 {
		return errors.New("config: NEX_OUTBOX_RELAYS must be between 1 and 16")
	}
	if c.QueueCritical < 1 || c.QueueDefault < 1 || c.QueueBulk < 1 {
		return errors.New("config: every NEX_WORKER_QUEUE_* value must be at least 1")
	}
	if c.IsDeployed() && c.AuthPrivateKeyPEM == "" && c.AuthPrivateKeyFile == "" {
		return errors.New("config: NEX_AUTH_PRIVATE_KEY_PEM or NEX_AUTH_PRIVATE_KEY_FILE is required in staging and production")
	}
	if c.IsDeployed() && !c.RateLimitEnabled {
		return errors.New("config: NEX_RATE_LIMIT_ENABLED must be true in staging and production")
	}
	if c.IsDeployed() && c.S3Endpoint != "" && c.ClamAVAddr == "" {
		return errors.New("config: NEX_CLAMAV_ADDR is required in staging and production when media uploads are enabled")
	}
	if c.IsDeployed() && c.GoogleClientID == "" {
		return errors.New("config: NEX_GOOGLE_CLIENT_ID is required in staging and production")
	}
	if c.IsDeployed() && c.RedisURL == "" {
		return errors.New("config: NEX_REDIS_URL is required in staging and production")
	}
	if c.IsDeployed() && c.NotifySMTPFrom == "" {
		return errors.New("config: NEX_SMTP_FROM is required in staging and production (email verification)")
	}
	if c.IsDeployed() && c.NotifyBrevoAPIKey == "" {
		return errors.New("config: NEX_BREVO_API_KEY is required in staging and production (Brevo HTTPS is the required production email provider)")
	}
	if c.NotifySMTPAddr != "" {
		if _, _, err := net.SplitHostPort(c.NotifySMTPAddr); err != nil {
			return errors.New("config: NEX_SMTP_ADDR must be host:port")
		}
	}
	if c.AuthKID == "" || c.AuthIssuer == "" {
		return errors.New("config: NEX_AUTH_KID and NEX_AUTH_ISSUER are required")
	}
	if c.AuthAccessTTL <= 0 || c.AuthAccessTTL > time.Hour {
		return errors.New("config: NEX_AUTH_ACCESS_TTL must be between 1s and 1h")
	}
	if c.RateLimitIPLimit < 1 || c.RateLimitIPWindow <= 0 {
		return errors.New("config: NEX_RATE_LIMIT_IP and NEX_RATE_LIMIT_IP_WINDOW must be positive")
	}
	if c.RateLimitAuthLimit < 1 || c.RateLimitAuthWindow <= 0 {
		return errors.New("config: NEX_RATE_LIMIT_AUTH and NEX_RATE_LIMIT_AUTH_WINDOW must be positive")
	}
	if c.S3Endpoint != "" {
		if c.S3Bucket == "" || c.S3AccessKey == "" || c.S3SecretKey == "" {
			return errors.New("config: NEX_S3_BUCKET, NEX_S3_ACCESS_KEY and NEX_S3_SECRET_KEY are required when NEX_S3_ENDPOINT is set")
		}
		if c.S3PresignTTL < time.Second || c.S3PresignTTL > 7*24*time.Hour {
			return errors.New("config: NEX_S3_PRESIGN_TTL must be between 1s and 168h")
		}
		if c.UploadDailyLimit < 1 || c.UploadDailyLimit > 1000 {
			return errors.New("config: NEX_UPLOAD_DAILY_LIMIT must be between 1 and 1000")
		}
	}
	if c.ClamAVAddr != "" {
		if _, _, err := net.SplitHostPort(c.ClamAVAddr); err != nil {
			return errors.New("config: NEX_CLAMAV_ADDR must be host:port")
		}
	}
	if c.OpsAddr != "" && (c.OpsAddr == c.HTTPAddr || c.OpsAddr == c.WSAddr) {
		return errors.New("config: NEX_OPS_ADDR must differ from NEX_HTTP_ADDR and NEX_WS_ADDR")
	}
	return nil
}

// IsProduction reports whether the process runs in production.
func (c Config) IsProduction() bool { return c.Env == "production" }

// IsDeployed reports whether the process runs in staging or production.
// Deployed environments fail fast on persistent auth keys, Google sign-in and
// SMTP; local and test may leave them unset.
func (c Config) IsDeployed() bool { return c.Env == "staging" || c.Env == "production" }
