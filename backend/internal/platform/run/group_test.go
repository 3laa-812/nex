package run

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"go.uber.org/goleak"

	"github.com/3laa-812/nex/backend/internal/platform/httpx"
)

func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}

func TestRunDrainsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	ready := &httpx.Readiness{}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	started := make(chan struct{})
	errCh := make(chan error, 1)
	go func() {
		errCh <- Run(ctx, log, ready, time.Second, func(ctx context.Context) error {
			close(started)
			<-ctx.Done()
			return nil
		})
	}()

	startTimer := time.NewTimer(2 * time.Second)
	defer startTimer.Stop()
	select {
	case <-started:
	case <-startTimer.C:
		t.Fatal("service did not start")
	}

	cancel()
	stopTimer := time.NewTimer(2 * time.Second)
	defer stopTimer.Stop()
	select {
	case err := <-errCh:
		if err != nil {
			t.Fatal(err)
		}
	case <-stopTimer.C:
		t.Fatal("shutdown did not finish")
	}
	if ready.Ready() {
		t.Fatal("readiness still true after shutdown")
	}
}

func TestRunReturnsServiceError(t *testing.T) {
	ready := &httpx.Readiness{}
	want := errors.New("boom")
	err := Run(context.Background(), slog.New(slog.DiscardHandler), ready, time.Second, func(context.Context) error {
		return want
	})
	if !errors.Is(err, want) {
		t.Fatalf("Run() = %v, want %v", err, want)
	}
	if ready.Ready() {
		t.Fatal("readiness still true after service error")
	}
}

func TestIgnoreCancel(t *testing.T) {
	if err := IgnoreCancel(context.Canceled); err != nil {
		t.Fatalf("IgnoreCancel(canceled) = %v", err)
	}
	other := errors.New("nope")
	if err := IgnoreCancel(other); !errors.Is(err, other) {
		t.Fatalf("IgnoreCancel = %v", err)
	}
}
