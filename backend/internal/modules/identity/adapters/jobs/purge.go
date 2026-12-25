// Package jobs holds identity background jobs.
package jobs

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/riverqueue/river"

	identitypg "github.com/3laa-812/nex/backend/internal/modules/identity/adapters/postgres"
	"github.com/3laa-812/nex/backend/internal/modules/identity/app"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// PurgeKind is the River job kind of the daily deletion purge sweep.
const PurgeKind = "identity.purge.accounts"

// PurgeArgs has no fields.
type PurgeArgs struct{}

// Kind implements river.JobArgs.
func (PurgeArgs) Kind() string { return PurgeKind }

// PurgeWorker emits user.purge for deleted accounts past the 30-day grace
// period and marks them purged, so each module can erase its data.
type PurgeWorker struct {
	river.WorkerDefaults[PurgeArgs]

	tx     db.TxRunner
	users  *identitypg.Users
	events *identitypg.EventAppender
	log    *slog.Logger
}

// NewPurgeWorker builds the worker.
func NewPurgeWorker(tx db.TxRunner, users *identitypg.Users, events *identitypg.EventAppender, log *slog.Logger) *PurgeWorker {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &PurgeWorker{tx: tx, users: users, events: events, log: log}
}

// Work implements river.Worker.
func (w *PurgeWorker) Work(ctx context.Context, _ *river.Job[PurgeArgs]) error {
	now := time.Now().UTC()
	cutoff := now.Add(-app.DeletionGracePeriod)
	var due []uuid.UUID
	if err := w.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		due, err = w.users.ListDueForPurge(ctx, tx, cutoff, 100)
		return err
	}); err != nil {
		return err
	}
	count := 0
	for _, id := range due {
		userID := id
		if err := w.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
			data, err := json.Marshal(map[string]any{"userId": userID})
			if err != nil {
				return err
			}
			eventID, err := uuid.NewV7()
			if err != nil {
				eventID = uuid.New()
			}
			if err := w.events.Append(ctx, tx, app.Event{
				ID:          eventID,
				Type:        app.EventUserPurge,
				Version:     1,
				OccurredAt:  now,
				Aggregate:   app.AggregateUser,
				AggregateID: userID,
				AggVersion:  1,
				Data:        data,
			}); err != nil {
				return err
			}
			if _, err := w.users.PurgeAccountData(ctx, tx, userID, now); err != nil {
				return err
			}
			return nil
		}); err != nil {
			return err
		}
		count++
	}
	w.log.InfoContext(ctx, "identity: purge sweep done", "accounts", count)
	return nil
}
