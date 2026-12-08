// Package obs holds logging, tracing and metrics setup.
//
// Logs are structured JSON (log/slog) carrying request_id, trace_id and a
// hashed user id. Never log personal data or tokens (backend design §20).
// OpenTelemetry tracing and Prometheus metrics are added here in the
// foundation phase.
package obs

import (
	"log/slog"
	"os"
	"strings"
)

// NewLogger returns a JSON logger at the given level and sets it as default.
func NewLogger(level, service string) *slog.Logger {
	var lvl slog.Level
	switch strings.ToLower(level) {
	case "debug":
		lvl = slog.LevelDebug
	case "warn":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}
	h := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl})
	l := slog.New(h).With("service", service)
	slog.SetDefault(l)
	return l
}
