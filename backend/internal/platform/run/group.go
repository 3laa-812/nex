// Package run supervises one process: it starts services under an errgroup,
// flips readiness on shutdown, and waits for them to drain.
package run

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/3laa-812/nex/backend/internal/platform/httpx"
)

// Service is one owned goroutine set. Run must return when ctx is cancelled.
type Service func(ctx context.Context) error

// Notify runs services until SIGINT or SIGTERM, then drains them.
func Notify(log *slog.Logger, ready *httpx.Readiness, timeout time.Duration, services ...Service) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	return Run(ctx, log, ready, timeout, services...)
}

// Run starts services and returns when ctx is cancelled or a service fails.
// On the way out it marks ready not-ready and waits up to timeout for every
// service to return. A service that ignores cancellation fails the drain.
func Run(ctx context.Context, log *slog.Logger, ready *httpx.Readiness, timeout time.Duration, services ...Service) error {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	if ready == nil {
		ready = &httpx.Readiness{}
	}

	g, gctx := errgroup.WithContext(ctx)
	for _, svc := range services {
		g.Go(func() error { return svc(gctx) })
	}

	errCh := make(chan error, 1)
	go func() { errCh <- g.Wait() }()

	var runErr error
	select {
	case runErr = <-errCh:
		ready.MarkNotReady()
		if runErr != nil {
			log.Error("service stopped", "err", runErr)
		}
		return runErr
	case <-ctx.Done():
	}

	log.Info("shutting down")
	ready.MarkNotReady()

	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case runErr = <-errCh:
		return runErr
	case <-timer.C:
		return fmt.Errorf("run: shutdown timed out after %s", timeout)
	}
}

// IgnoreCancel reports nil when err is ctx.Err() after a graceful stop.
// Services that surface context.Canceled on shutdown use this so a drain
// is not treated as a crash.
func IgnoreCancel(err error) error {
	if errors.Is(err, context.Canceled) {
		return nil
	}
	return err
}
