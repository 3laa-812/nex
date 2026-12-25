// Package mailer sends identity verification and password reset emails.
package mailer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Brevo sends identity emails through Brevo's HTTPS transactional API.
// It is used on hosts (e.g. Railway free plans) where outbound SMTP is
// blocked. An empty API key disables sending.
type Brevo struct {
	APIKey   string
	From     string
	FromName string
	// Client performs the HTTP request. A nil value uses a default client.
	Client *http.Client
	// Timeout bounds one send. Zero uses defaultSMTPTimeout.
	Timeout time.Duration
}

// NewBrevo builds the Brevo HTTP mailer.
func NewBrevo(apiKey, from string) *Brevo {
	return &Brevo{
		APIKey:   strings.TrimSpace(apiKey),
		From:     strings.TrimSpace(from),
		FromName: "NEX",
		Timeout:  defaultSMTPTimeout,
	}
}

// SendVerification implements app.Mailer.
func (b *Brevo) SendVerification(ctx context.Context, to, locale, link string) error {
	subject, body := verificationContent(locale, link)
	return b.send(ctx, to, subject, body)
}

// SendPasswordReset implements app.Mailer.
func (b *Brevo) SendPasswordReset(ctx context.Context, to, locale, link string) error {
	subject, body := resetContent(locale, link)
	return b.send(ctx, to, subject, body)
}

func (b *Brevo) send(ctx context.Context, to, subject, body string) error {
	if b == nil || b.APIKey == "" || b.From == "" {
		return errors.New("brevo is not configured")
	}
	timeout := b.Timeout
	if timeout <= 0 {
		timeout = defaultSMTPTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	payload := map[string]any{
		"sender": map[string]string{
			"email": b.From,
			"name":  b.FromName,
		},
		"to": []map[string]string{
			{"email": to},
		},
		"subject":     subject,
		"textContent": body,
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("brevo: marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.brevo.com/v3/smtp/email", bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("brevo: build request: %w", err)
	}
	req.Header.Set("api-key", b.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	client := b.Client
	if client == nil {
		client = &http.Client{Timeout: timeout}
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("brevo: send request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(resp.Body)
	return fmt.Errorf("brevo: api returned %d: %s", resp.StatusCode, strings.TrimSpace(buf.String()))
}
