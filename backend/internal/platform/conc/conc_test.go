package conc

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.uber.org/goleak"
)

func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}

func TestAllStopsOnError(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	err := All(context.Background(), 2,
		func(context.Context) error { return errors.New("fail") },
		func(ctx context.Context) error {
			close(started)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-release:
				return nil
			}
		},
	)
	close(release)
	if err == nil {
		t.Fatal("All() = nil, want error")
	}
	select {
	case <-started:
	default:
		t.Fatal("sibling did not start")
	}
}

func TestAllRespectsLimit(t *testing.T) {
	var current atomic.Int32
	full := make(chan struct{})
	var once sync.Once
	hold := make(chan struct{})
	t.Cleanup(func() {
		select {
		case <-hold:
		default:
			close(hold)
		}
	})

	fns := make([]func(context.Context) error, 4)
	for i := range fns {
		fns[i] = func(context.Context) error {
			n := current.Add(1)
			if n == 2 {
				once.Do(func() { close(full) })
			}
			<-hold
			current.Add(-1)
			return nil
		}
	}

	done := make(chan error, 1)
	go func() { done <- All(context.Background(), 2, fns...) }()

	wait := time.NewTimer(2 * time.Second)
	defer wait.Stop()
	select {
	case <-full:
	case <-wait.C:
		t.Fatal("timed out waiting for the limit to fill")
	}
	time.Sleep(20 * time.Millisecond)
	if got := current.Load(); got != 2 {
		t.Fatalf("in flight = %d, want 2", got)
	}
	close(hold)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestFanoutKeepsGoing(t *testing.T) {
	var ran atomic.Int32
	failed := Fanout(context.Background(), 2, []Section{
		{Name: "ok", Run: func(context.Context) error { ran.Add(1); return nil }},
		{Name: "bad", Run: func(context.Context) error { ran.Add(1); return errors.New("nope") }},
	})
	if ran.Load() != 2 {
		t.Fatalf("ran %d sections, want 2", ran.Load())
	}
	if len(failed) != 1 || failed[0] != "bad" {
		t.Fatalf("failed = %v, want [bad]", failed)
	}
}
