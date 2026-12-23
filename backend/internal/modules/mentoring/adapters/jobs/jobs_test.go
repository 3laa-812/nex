package jobs

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/riverqueue/river"
)

type fakeFlipper struct {
	calls int
	err   error
}

func (f *fakeFlipper) FlipExpiredHolds(context.Context) error {
	f.calls++
	return f.err
}

func TestFlipExpiredHoldsWorkerRunsTheFlip(t *testing.T) {
	svc := &fakeFlipper{}
	w := NewFlipExpiredHoldsWorker(svc, nil)
	if err := w.Work(context.Background(), &river.Job[FlipExpiredHoldsArgs]{}); err != nil {
		t.Fatalf("work: %v", err)
	}
	if svc.calls != 1 {
		t.Fatalf("calls = %d, want 1", svc.calls)
	}
}

func TestFlipExpiredHoldsWorkerReturnsTheError(t *testing.T) {
	boom := errors.New("boom")
	svc := &fakeFlipper{err: boom}
	w := NewFlipExpiredHoldsWorker(svc, nil)
	if err := w.Work(context.Background(), &river.Job[FlipExpiredHoldsArgs]{}); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want %v", err, boom)
	}
}

func TestArgsKinds(t *testing.T) {
	if got := (FlipExpiredHoldsArgs{}).Kind(); got != FlipExpiredHoldsKind {
		t.Fatalf("holds kind = %q, want %q", got, FlipExpiredHoldsKind)
	}
	if got := (SweepNoShowArgs{}).Kind(); got != SweepNoShowKind {
		t.Fatalf("sweep kind = %q, want %q", got, SweepNoShowKind)
	}
}

type fakeSweeper struct {
	calls  int
	cutoff time.Time
	err    error
}

func (f *fakeSweeper) SweepNoShow(_ context.Context, cutoff time.Time) error {
	f.calls++
	f.cutoff = cutoff
	return f.err
}

func TestSweepNoShowWorkerUsesTheGraceWindow(t *testing.T) {
	svc := &fakeSweeper{}
	grace := 30 * time.Minute
	w := NewSweepNoShowWorker(svc, grace, nil)
	before := time.Now().UTC()
	if err := w.Work(context.Background(), &river.Job[SweepNoShowArgs]{}); err != nil {
		t.Fatalf("work: %v", err)
	}
	after := time.Now().UTC()
	if svc.calls != 1 {
		t.Fatalf("calls = %d, want 1", svc.calls)
	}
	if svc.cutoff.Before(before.Add(-grace)) || svc.cutoff.After(after.Add(-grace)) {
		t.Fatalf("cutoff %v outside [%v, %v]", svc.cutoff, before.Add(-grace), after.Add(-grace))
	}
}

func TestSweepNoShowWorkerDefaultsGraceWhenNonPositive(t *testing.T) {
	svc := &fakeSweeper{}
	w := NewSweepNoShowWorker(svc, 0, nil)
	before := time.Now().UTC()
	if err := w.Work(context.Background(), &river.Job[SweepNoShowArgs]{}); err != nil {
		t.Fatalf("work: %v", err)
	}
	want := before.Add(-15 * time.Minute)
	if svc.cutoff.Before(want.Add(-time.Second)) || svc.cutoff.After(time.Now().UTC().Add(-15*time.Minute).Add(time.Second)) {
		t.Fatalf("cutoff %v not near default window %v", svc.cutoff, want)
	}
}

func TestSweepNoShowWorkerReturnsTheError(t *testing.T) {
	boom := errors.New("boom")
	svc := &fakeSweeper{err: boom}
	w := NewSweepNoShowWorker(svc, time.Minute, nil)
	if err := w.Work(context.Background(), &river.Job[SweepNoShowArgs]{}); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want %v", err, boom)
	}
}
