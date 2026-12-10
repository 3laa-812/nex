//go:build integration

package jobs_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/events"
	"github.com/3laa-812/nex/backend/internal/platform/jobs"
	"github.com/3laa-812/nex/backend/internal/platform/outbox"
	"github.com/3laa-812/nex/backend/internal/platform/testkit"
)

// TestRelayToRiver proves the whole platform event path: an outbox row is
// relayed into a River job, the worker runs it, and a duplicate dispatch of
// the same event runs the consumer only once.
func TestRelayToRiver(t *testing.T) {
	pool := testkit.NewPostgres(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	reg := events.NewRegistry()
	got := make(chan uuid.UUID, 16)
	require.NoError(t, reg.Subscribe("test.job", "test.consumer", func(_ context.Context, _ db.Tx, e events.Event) error {
		got <- e.ID
		return nil
	}))

	runner := db.NewRunner(pool)
	client, err := jobs.NewClient(pool, reg, runner, nil, jobs.Config{Queues: map[string]int{jobs.QueueDefault: 2}})
	require.NoError(t, err)

	started := make(chan error, 1)
	go func() { started <- client.Start(ctx) }()
	t.Cleanup(func() {
		stopCtx, stopCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer stopCancel()
		_ = client.Stop(stopCtx)
	})
	select {
	case err := <-started:
		require.NoError(t, err, "client stopped before the test ran")
	case <-time.After(500 * time.Millisecond):
		// Start blocks while the client runs; this is the healthy path.
	}

	dispatcher := jobs.NewDispatcher(client)
	relay := outbox.NewRelay(pool, reg, dispatcher, nil, outbox.RelayConfig{Batch: 10, PollInterval: 10 * time.Millisecond})
	app := outbox.NewAppender()

	appendEvent := func() events.Event {
		t.Helper()
		e := events.Event{
			ID:          uuid.Must(uuid.NewV7()),
			Type:        "test.job",
			Version:     1,
			Aggregate:   "test",
			AggregateID: uuid.Must(uuid.NewV7()),
			AggVersion:  1,
			Data:        json.RawMessage(`{"k":"v"}`),
		}
		require.NoError(t, db.WithTx(ctx, pool, func(tx db.Tx) error { return app.Append(ctx, tx, e) }))
		return e
	}

	recv := func(what string) uuid.UUID {
		t.Helper()
		select {
		case id := <-got:
			return id
		case <-time.After(15 * time.Second):
			t.Fatalf("%s: consumer did not run", what)
			return uuid.Nil
		}
	}

	t.Run("relays an event into a consumer job", func(t *testing.T) {
		e := appendEvent()
		n, err := relay.RunBatch(ctx)
		require.NoError(t, err)
		require.Equal(t, 1, n)
		require.Equal(t, e.ID, recv("first event"))
	})

	t.Run("the same event dispatched twice runs the consumer once", func(t *testing.T) {
		e := appendEvent()
		// Hand the event to the dispatcher twice in two transactions, as a
		// crashed-then-replayed relay would.
		for range 2 {
			require.NoError(t, db.WithTx(ctx, pool, func(tx db.Tx) error {
				return dispatcher.Dispatch(ctx, tx, e, reg.Consumers(e.Type))
			}))
		}
		require.Equal(t, e.ID, recv("duplicate dispatch"))

		select {
		case dup := <-got:
			t.Fatalf("consumer ran twice for %s (second id %s)", e.ID, dup)
		case <-time.After(2 * time.Second):
			// No second run: the processed-events row deduplicated it.
		}
	})
}
