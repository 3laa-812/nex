package config

import (
	"strings"
	"testing"
	"time"
)

func deployedBase(env string) Config {
	return Config{ //nolint:gosec // test fixture, not a credential
		Env:                 env,
		DBMaxConns:          1,
		OutboxBatch:         1,
		OutboxRelays:        1,
		QueueCritical:       1,
		QueueDefault:        1,
		QueueBulk:           1,
		RedisURL:            "redis://redis.internal:6379/0",
		AuthKID:             "k1",
		AuthIssuer:          "nex",
		AuthAccessTTL:       time.Minute,
		RateLimitIPLimit:    1,
		RateLimitIPWindow:   time.Minute,
		RateLimitAuthLimit:  1,
		RateLimitAuthWindow: time.Minute,
		RateLimitEnabled:    true,
		AuthPrivateKeyFile:  "/run/secrets/auth.pem",
		GoogleClientID:      "client-id.apps.googleusercontent.com",
		NotifyBrevoAPIKey:   "xkeysib-test-key",
		NotifySMTPFrom:      "no-reply@example.com",
	}
}

func TestDeployedEnvironmentsRequireCoreProvidersAndAuthKey(t *testing.T) {
	for _, env := range []string{"staging", "production"} {
		t.Run(env, func(t *testing.T) {
			if err := deployedBase(env).validate(); err != nil {
				t.Fatalf("valid %s config rejected: %v", env, err)
			}

			cases := []struct {
				name   string
				mutate func(*Config)
				want   string
			}{
				{"redis url", func(c *Config) { c.RedisURL = "" }, "NEX_REDIS_URL"},
				{"google client id", func(c *Config) { c.GoogleClientID = "" }, "NEX_GOOGLE_CLIENT_ID"},
				{"brevo api key", func(c *Config) { c.NotifyBrevoAPIKey = "" }, "NEX_BREVO_API_KEY"},
				{"smtp alone without brevo", func(c *Config) { c.NotifyBrevoAPIKey = ""; c.NotifySMTPAddr = "smtp.example:587" }, "NEX_BREVO_API_KEY"},
				{"smtp from", func(c *Config) { c.NotifySMTPFrom = "" }, "NEX_SMTP_FROM"},
				{"auth key", func(c *Config) { c.AuthPrivateKeyFile = ""; c.AuthPrivateKeyPEM = "" }, "NEX_AUTH_PRIVATE_KEY_PEM or NEX_AUTH_PRIVATE_KEY_FILE"},
				{"rate limit disabled", func(c *Config) { c.RateLimitEnabled = false }, "NEX_RATE_LIMIT_ENABLED"},
				{"s3 without clamav", func(c *Config) {
					c.S3Endpoint = "https://s3.example.com"
					c.S3Bucket = "nex"
					c.S3AccessKey = "ak"
					c.S3SecretKey = "sk"
					c.S3PresignTTL = time.Minute
					c.UploadDailyLimit = 40
					c.ClamAVAddr = ""
				}, "NEX_CLAMAV_ADDR"},
			}
			for _, tc := range cases {
				c := deployedBase(env)
				tc.mutate(&c)
				err := c.validate()
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Errorf("%s missing %s: got %v", env, tc.name, err)
				}
			}
		})
	}
}

func TestDeployedAllowsOptionalS3AndVAPID(t *testing.T) {
	c := deployedBase("production")
	c.S3Endpoint = ""
	c.ClamAVAddr = ""
	c.NotifyVAPIDPublicKey = ""
	c.NotifyVAPIDPrivateKey = ""
	if err := c.validate(); err != nil {
		t.Fatalf("optional S3/VAPID should be allowed when absent: %v", err)
	}
}

func TestLocalDoesNotRequireDeploymentSettingsAndDefaultsRedis(t *testing.T) {
	c := deployedBase("local")
	c.RedisURL = ""
	c.GoogleClientID = ""
	c.NotifyBrevoAPIKey = ""
	c.NotifySMTPAddr = ""
	c.NotifySMTPFrom = ""
	c.AuthPrivateKeyFile = ""
	if err := c.normalize(); err != nil {
		t.Fatalf("normalize failed: %v", err)
	}
	if c.RedisURL != "redis://localhost:6379/0" {
		t.Fatalf("local RedisURL = %q, want localhost default", c.RedisURL)
	}
	if err := c.validate(); err != nil {
		t.Fatalf("local config should allow empty deployment settings: %v", err)
	}
}

func TestDeployedDoesNotDefaultRedisToLocalhost(t *testing.T) {
	c := deployedBase("production")
	c.RedisURL = ""
	if err := c.normalize(); err != nil {
		t.Fatalf("normalize failed: %v", err)
	}
	if c.RedisURL != "" {
		t.Fatalf("production RedisURL must not default to localhost, got %q", c.RedisURL)
	}
	if err := c.validate(); err == nil || !strings.Contains(err.Error(), "NEX_REDIS_URL") {
		t.Fatalf("expected NEX_REDIS_URL error, got %v", err)
	}
}

func TestRailwayPortFallback(t *testing.T) {
	c := Config{Env: "local", Port: "8088"}
	if err := c.normalize(); err != nil {
		t.Fatal(err)
	}
	if c.HTTPAddr != ":8088" {
		t.Fatalf("api addr = %q, want :8088", c.HTTPAddr)
	}
	if c.WSAddr != ":8088" {
		t.Fatalf("ws addr = %q, want :8088", c.WSAddr)
	}
}

func TestExplicitAddrPrecedenceOverPort(t *testing.T) {
	c := Config{Env: "local", HTTPAddr: ":9091", WSAddr: ":9092", Port: "8088"}
	if err := c.normalize(); err != nil {
		t.Fatal(err)
	}
	if c.HTTPAddr != ":9091" {
		t.Fatalf("api addr = %q, want :9091", c.HTTPAddr)
	}
	if c.WSAddr != ":9092" {
		t.Fatalf("ws addr = %q, want :9092", c.WSAddr)
	}
}

func TestLocalDefaultsWhenNoPort(t *testing.T) {
	c := Config{Env: "local"}
	if err := c.normalize(); err != nil {
		t.Fatal(err)
	}
	if c.HTTPAddr != ":8080" {
		t.Fatalf("api addr = %q, want :8080", c.HTTPAddr)
	}
	if c.WSAddr != ":8081" {
		t.Fatalf("ws addr = %q, want :8081", c.WSAddr)
	}
}

func TestInvalidPort(t *testing.T) {
	for _, port := range []string{"abc", "0", "70000", ":abc"} {
		c := Config{Env: "local", Port: port}
		if err := c.normalize(); err == nil {
			t.Fatalf("port %q accepted", port)
		}
	}
}
