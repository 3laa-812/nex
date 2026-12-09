// Command api serves the public REST API (/v1). See docs/AGENT_BACKEND_PROMPT.md.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/3laa-812/nex/backend/internal/platform/api"
	"github.com/3laa-812/nex/backend/internal/platform/config"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/httpx"
	"github.com/3laa-812/nex/backend/internal/platform/obs"
	procrun "github.com/3laa-812/nex/backend/internal/platform/run"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "api:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := obs.NewLogger(cfg.LogLevel, "api")

	tel, err := obs.New("api")
	if err != nil {
		return err
	}
	defer func() {
		_ = tel.Shutdown(context.Background())
	}()

	pool, err := db.Open(context.Background(), db.Options{
		URL:              cfg.DatabaseURL,
		MaxConns:         cfg.DBMaxConns,
		StatementTimeout: cfg.DBStatementTO,
		LockTimeout:      cfg.DBLockTO,
		AppName:          "nex-api",
		Tracer:           tel,
	})
	if err != nil {
		return err
	}
	defer pool.Close()
	tel.RegisterPool(pool)

	ready := &httpx.Readiness{}
	return procrun.Notify(log, ready, cfg.ShutdownTimeout, func(ctx context.Context) error {
		srv := httpx.NewServer(cfg.HTTPAddr, router(cfg, log, tel, ready, map[string]httpx.Pinger{"postgres": pool}))
		return httpx.Serve(ctx, log, srv, ready, cfg.ShutdownTimeout)
	})
}

func router(cfg config.Config, log *slog.Logger, tel *obs.Telemetry, ready *httpx.Readiness, deps map[string]httpx.Pinger) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(httpx.Recoverer(log))
	r.Use(tel.Middleware)
	r.Use(httpx.AccessLog(log))
	r.Use(httpx.CORS(cfg.CORSAllowedOrigins))
	r.Use(middleware.Timeout(cfg.RequestTimeout))

	r.Handle("/metrics", tel.Handler())
	api.NewServer(log, ready, deps).Mount(r)

	r.NotFound(func(w http.ResponseWriter, req *http.Request) {
		httpx.WriteProblem(w, req, httpx.ProblemNotFound)
	})
	return r
}
