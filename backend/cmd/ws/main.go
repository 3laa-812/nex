// Command ws serves the realtime WebSocket gateway (/ws). One connection per
// tab, ticket auth, room fan-out via Redis pub/sub. See backend design §12.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/3laa-812/nex/backend/internal/platform/config"
	"github.com/3laa-812/nex/backend/internal/platform/httpx"
	"github.com/3laa-812/nex/backend/internal/platform/obs"
	procrun "github.com/3laa-812/nex/backend/internal/platform/run"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "ws:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := obs.NewLogger(cfg.LogLevel, "ws")

	ready := &httpx.Readiness{}
	r := chi.NewRouter()
	r.Use(middleware.RequestID, httpx.Recoverer(log))
	r.Get("/healthz", httpx.Healthz)
	r.Get("/readyz", httpx.Readyz(ready, nil))
	// TODO(B1 rooms): GET /ws?ticket=... using github.com/coder/websocket.
	// Ticket: one-time, 60s, stored in Redis, minted by POST /v1/realtime/tickets.
	// Envelope: sub | unsub | msg | ack | event{t,id,seq,room,d} | resync | ping.
	// Limits: 4KB/msg, 10 msg/s, 5 conns/user. On SIGTERM send a close frame
	// with code 1012 (service restart) so clients reconnect elsewhere.

	return procrun.Notify(log, ready, cfg.ShutdownTimeout, func(ctx context.Context) error {
		srv := httpx.NewServer(cfg.WSAddr, r)
		srv.WriteTimeout = 0 // long-lived connections; per-message deadlines instead
		return httpx.Serve(ctx, log, srv, ready, cfg.ShutdownTimeout)
	})
}
