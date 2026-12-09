// Command worker runs background jobs: outbox relay, notifications, confidence
// recompute, review assignment, retention sweeps. Built on River (Postgres-
// backed queue). See backend design §15.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/go-chi/chi/v5"

	"github.com/3laa-812/nex/backend/internal/platform/config"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/httpx"
	"github.com/3laa-812/nex/backend/internal/platform/obs"
	procrun "github.com/3laa-812/nex/backend/internal/platform/run"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "worker:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := obs.NewLogger(cfg.LogLevel, "worker")

	tel, err := obs.New("worker")
	if err != nil {
		return err
	}
	defer func() {
		_ = tel.Shutdown(context.Background())
	}()

	pool, err := db.Open(context.Background(), db.Options{
		URL:              cfg.DatabaseURL,
		MaxConns:         cfg.DBMaxConns,
		StatementTimeout: 0, // workers set per-job timeouts
		LockTimeout:      cfg.DBLockTO,
		AppName:          "nex-worker",
		Tracer:           tel,
	})
	if err != nil {
		return err
	}
	defer pool.Close()
	tel.RegisterPool(pool)

	// TODO(B1): start a River client (github.com/riverqueue/river + riverpgxv5)
	// with workers registered per module, then the outbox relay job.
	// Every consumer must be idempotent via platform.processed_events.

	ready := &httpx.Readiness{}
	r := chi.NewRouter()
	r.Get("/healthz", httpx.Healthz)
	r.Get("/readyz", httpx.Readyz(ready, map[string]httpx.Pinger{"postgres": pool}))
	r.Handle("/metrics", tel.Handler())
	return procrun.Notify(log, ready, cfg.ShutdownTimeout, func(ctx context.Context) error {
		return httpx.Serve(ctx, log, httpx.NewServer(cfg.OpsAddr, r), ready, cfg.ShutdownTimeout)
	})
}
