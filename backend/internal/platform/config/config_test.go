package config

import (
	"strings"
	"testing"
	"time"
)

func deployedBase(env string) Config {
	return Config{
		Env:                 env,
		DBMaxConns:          1,
		OutboxBatch:         1,
		OutboxRelays:        1,
		QueueCritical:       1,
		QueueDefault:        1,
		QueueBulk:           1,
		AuthKID:             "k1",
		AuthIssuer:          "nex",
		AuthAccessTTL:       time.Minute,
		RateLimitIPLimit:    1,
		RateLimitIPWindow:   time.Minute,
		RateLimitAuthLimit:   1,
		RateLimitAuthWindow:  time.Minute,
		RateLimitEnabled:     true,
		AuthPrivateKeyFile:  "/run/secrets/auth.pem",
		GoogleClientID:      "client-id.apps.googleusercontent.com",
		NotifySMTPAddr:      "smtp.example:587",
		NotifySMTPFrom:      "no-reply@example.com",
	}
}

func TestDeployedEnvironmentsRequireGoogleSMTPAndAuthKey(t *testing.T) {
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
				{"google client id", func(c *Config) { c.GoogleClientID = "" }, "NEX_GOOGLE_CLIENT_ID"},
				{"smtp addr", func(c *Config) { c.NotifySMTPAddr = "" }, "NEX_SMTP_ADDR"},
				{"smtp from", func(c *Config) { c.NotifySMTPFrom = "" }, "NEX_SMTP_FROM"},
				{"auth key", func(c *Config) { c.AuthPrivateKeyFile = ""; c.AuthPrivateKeyPEM = "" }, "NEX_AUTH_PRIVATE_KEY_PEM or NEX_AUTH_PRIVATE_KEY_FILE"},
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

func TestLocalDoesNotRequireDeploymentSettings(t *testing.T) {
	c := deployedBase("local")
	c.GoogleClientID = ""
	c.NotifySMTPAddr = ""
	c.NotifySMTPFrom = ""
	c.AuthPrivateKeyFile = ""
	if err := c.validate(); err != nil {
		t.Fatalf("local config should allow empty deployment settings: %v", err)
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
