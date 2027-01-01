package channels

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

// Brevo sends notification emails through Brevo's HTTPS transactional API.
// It adds the unsubscribe link required by the notification rules, like the
// SMTP adapter. An empty API key disables sending.
type Brevo struct {
	APIKey   string
	From     string
	FromName string
	AppURL   string
	Client   *http.Client
	Timeout  time.Duration
}

// NewBrevo builds the Brevo email channel.
func NewBrevo(apiKey, from, appURL string) *Brevo {
	if appURL == "" {
		appURL = "http://localhost:3000"
	}
	return &Brevo{
		APIKey:   strings.TrimSpace(apiKey),
		From:     strings.TrimSpace(from),
		FromName: "NEX",
		AppURL:   appURL,
		Timeout:  10 * time.Second,
	}
}

// SendNotification implements notifyapp.EmailSender.
func (b *Brevo) SendNotification(ctx context.Context, to, subject, body string) error {
	if b == nil || b.APIKey == "" || b.From == "" {
		return errors.New("brevo is not configured")
	}
	if !strings.Contains(strings.ToLower(body), "unsubscribe") {
		body += "\nUnsubscribe: " + b.AppURL + "/settings/notifications\n"
	}
	unsub := b.AppURL + "/settings/notifications"

	timeout := b.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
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
		"headers": map[string]string{
			"List-Unsubscribe": "<" + unsub + ">",
		},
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
