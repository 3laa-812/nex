//go:build integration

package outbox_test

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/events"
	"github.com/3laa-812/nex/backend/internal/platform/outbox"
	"github.com/3laa-812/nex/backend/internal/platform/testkit"
)

// recorder is a Dispatcher that counts dispatches per event and never enqueues.
type recorder struct {
	mu   sync.Mutex
	seen map[uuid.UUID]int
}

func newRecorder() *recorder { return &recorder{seen: make(map[uuid.UUID]int)} }

func (r *recorder) Dispatch(_ context.Context, _ db.Tx, e events.Event, subs []events.Subscription) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.seen[e.ID] += len(subs)
	return nil
}

func (r *recorder) count(id uuid.UUID) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.seen[id]
}

func (r *recorder) total() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for _, c := range r.seen {
		n += c
	}
	return n
}

// TestOutbox covers appending, claiming, consumer dedupe and the "parallel
// relays never double dispatch" invariant (docs/BE/08-testing-strategy.md §3).
func TestOutbox(t *testing.T) {
	pool := testkit.NewPostgres(t)
	ctx := context.Background()
	app := outbox.NewAppender()

	appendEvent := func(typ string) events.Event {
		t.Helper()
		e := events.Event{
			ID:          uuid.Must(uuid.NewV7()),
			Type:        typ,
			Version:     1,
			Aggregate:   "test",
			AggregateID: uuid.Must(uuid.NewV7()),
			AggVersion:  1,
			Data:        json.RawMessage(`{"n":1}`),
			TraceID:     "trace-1",
		}
		require.NoError(t, db.WithTx(ctx, pool, func(tx db.Tx) error {
			return app.Append(ctx, tx, e)
		}))
		return e
	}

	t.Run("append, claim, mark published", func(t *testing.T) {
		reg := events.NewRegistry()
		require.NoError(t, reg.Subscribe("test.event", "rec", func(context.Context, db.Tx, events.Event) error { return nil }))
		rec := newRecorder()
		relay := outbox.NewRelay(pool, reg, rec, nil, outbox.DefaultRelayConfig())

		want := []events.Event{appendEvent("test.event"), appendEvent("test.event"), appendEvent("test.event")}

		n, err := relay.RunBatch(ctx)
		require.NoError(t, err)
		require.Equal(t, 3, n)
		for _, e := range want {
			require.Equal(t, 1, rec.count(e.ID), "event %s dispatched once", e.ID)
		}

		// A published row is never claimed again.
		n, err = relay.RunBatch(ctx)
		require.NoError(t, err)
		require.Zero(t, n)
		require.Equal(t, 3, rec.total())
	})

	t.Run("an event without a consumer is marked published", func(t *testing.T) {
		reg := events.NewRegistry()
		relay := outbox.NewRelay(pool, reg, newRecorder(), nil, outbox.DefaultRelayConfig())
		_ = appendEvent("test.orphan")

		n, err := relay.RunBatch(ctx)
		require.NoError(t, err)
		require.Equal(t, 0, n)
		// The orphan row does not block the queue.
		n, err = relay.RunBatch(ctx)
		require.NoError(t, err)
		require.Zero(t, n)
	})

	t.Run("processed events dedupe", func(t *testing.T) {
		id := uuid.Must(uuid.NewV7())
		err := db.WithTx(ctx, pool, func(tx db.Tx) error {
			first, err := outbox.Processed(ctx, tx, "consumer.a", id)
			require.NoError(t, err)
			require.True(t, first)
			again, err := outbox.Processed(ctx, tx, "consumer.a", id)
			require.NoError(t, err)
			require.False(t, again)
			other, err := outbox.Processed(ctx, tx, "consumer.b", id)
			require.NoError(t, err)
			require.True(t, other, "each consumer dedupes independently")
			return nil
		})
		require.NoError(t, err)
	})

	t.Run("parallel relays dispatch each event exactly once", func(t *testing.T) {
		const events_ = 200
		reg := events.NewRegistry()
		require.NoError(t, reg.Subscribe("test.par", "rec", func(context.Context, db.Tx, events.Event) error { return nil }))
		rec := newRecorder()
		relay := outbox.NewRelay(pool, reg, rec, nil, outbox.RelayConfig{Batch: 25, PollInterval: 10 * time.Millisecond})

		ids := make([]uuid.UUID, 0, events_)
		for range events_ {
			ids = append(ids, appendEvent("test.par").ID)
		}

		const relays = 4
		var wg sync.WaitGroup
		for range relays {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for {
					n, err := relay.RunBatch(ctx)
					if err != nil {
						t.Errorf("relay batch: %v", err)
						return
					}
					if n == 0 {
						return
					}
				}
			}()
		}
		wg.Wait()

		require.Equal(t, events_, rec.total())
		for _, id := range ids {
			require.Equal(t, 1, rec.count(id), "event %s dispatched exactly once", id)
		}
	})
}
