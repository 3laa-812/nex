// Package conc holds the bounded concurrency helpers shared by the process.
// Goroutines started here are owned by the caller, limited, and cancelled with ctx.
package conc

import (
	"context"
	"sync"

	"golang.org/x/sync/errgroup"
)

// All runs fns with at most limit in flight. The first error cancels the rest.
// limit < 1 means no extra cap beyond the number of functions.
func All(ctx context.Context, limit int, fns ...func(context.Context) error) error {
	g, ctx := errgroup.WithContext(ctx)
	if limit > 0 {
		g.SetLimit(limit)
	}
	for _, fn := range fns {
		g.Go(func() error { return fn(ctx) })
	}
	return g.Wait()
}

// Section is one independent unit of work in a partial fan-out.
type Section struct {
	Name string
	Run  func(context.Context) error
}

// Fanout runs sections with at most limit in flight. A failure is recorded by
// name and does not cancel its siblings. The returned names are the sections
// that returned an error. limit < 1 means no extra cap.
func Fanout(ctx context.Context, limit int, sections []Section) []string {
	var (
		mu     sync.Mutex
		failed []string
		g      errgroup.Group
	)
	if limit > 0 {
		g.SetLimit(limit)
	}
	for _, section := range sections {
		g.Go(func() error {
			if err := section.Run(ctx); err != nil {
				mu.Lock()
				failed = append(failed, section.Name)
				mu.Unlock()
			}
			return nil
		})
	}
	_ = g.Wait()
	return failed
}
