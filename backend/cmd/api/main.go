// Command api serves the public REST API (/v1). See docs/AGENT_BACKEND_PROMPT.md.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/nex-platform/nex/backend/internal/platform/config"
	"github.com/nex-platform/nex/backend/internal/platform/db"
	"github.com/nex-platform/nex/backend/internal/platform/httpx"
	"github.com/nex-platform/nex/backend/internal/platform/obs"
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

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := db.Open(ctx, db.Options{
		URL:              cfg.DatabaseURL,
		MaxConns:         cfg.DBMaxConns,
		StatementTimeout: cfg.DBStatementTO,
		LockTimeout:      cfg.DBLockTO,
		AppName:          "nex-api",
	})
	if err != nil {
		return err
	}
	defer pool.Close()

	ready := &httpx.Readiness{}
	srv := httpx.NewServer(cfg.HTTPAddr, router(cfg, log, ready, map[string]httpx.Pinger{"postgres": pool}))
	return httpx.Serve(ctx, log, srv, ready, cfg.ShutdownTimeout)
}

func router(cfg config.Config, log *slog.Logger, ready *httpx.Readiness, deps map[string]httpx.Pinger) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(httpx.AccessLog(log))
	r.Use(httpx.Recoverer(log))
	r.Use(httpx.CORS(cfg.CORSAllowedOrigins))

	r.Get("/healthz", httpx.Healthz)
	r.Get("/readyz", httpx.Readyz(ready, deps))

	r.Route("/v1", func(v1 chi.Router) {
		v1.Use(middleware.Timeout(cfg.RequestTimeout))
		// TODO(B1): mount module routers in build order, e.g.
		//   identity.Mount(v1, deps) -> /v1/auth/*, /v1/me
		//   catalog.Mount(v1, deps)  -> /v1/tracks, /v1/skills ...
		// Each module exposes Mount from adapters/http; nothing else is exported.
		v1.NotFound(func(w http.ResponseWriter, r *http.Request) {
			httpx.WriteProblem(w, r, httpx.ProblemNotFound)
		})
	})
	return r
}
