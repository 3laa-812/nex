package httpx

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"
)

// Readiness is flipped to false on SIGTERM so the load balancer stops
// sending traffic before connections drain (backend design §18).
type Readiness struct{ notReady atomic.Bool }

// MarkNotReady makes /readyz fail from now on.
func (r *Readiness) MarkNotReady() { r.notReady.Store(true) }

// Ready reports whether the process accepts new traffic.
func (r *Readiness) Ready() bool { return !r.notReady.Load() }

// Serve runs srv until ctx is cancelled, then marks the process not ready
// and shuts down gracefully within timeout.
func Serve(ctx context.Context, log *slog.Logger, srv *http.Server, ready *Readiness, timeout time.Duration) error {
	errCh := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	log.Info("shutting down")
	ready.MarkNotReady()
	// WithoutCancel keeps the shutdown deadline alive after the process context is cancelled.
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

// NewServer returns an http.Server with safe timeouts.
func NewServer(addr string, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
}
