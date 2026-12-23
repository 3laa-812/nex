// Package jobs runs the rooms scheduled jobs (M10-T4): session auto-end and
// session reminders.
package jobs

import (
	"context"
	"log/slog"
	"time"

	"github.com/riverqueue/river"

	"github.com/3laa-812/nex/backend/internal/modules/rooms/domain"
)

// River job kinds. Do not rename them: stored jobs carry the name.
const (
	AutoEndKind   = "rooms.sessions.autoend"
	RemindersKind = "rooms.sessions.reminders"
)

// SessionService is the subset of the rooms app service the jobs need.
type SessionService interface {
	AutoEndDue(ctx context.Context, now time.Time) ([]domain.Session, error)
	RemindDue(ctx context.Context, now time.Time) ([]domain.Session, error)
}

// AutoEndArgs has no fields: the every-minute schedule decides when to run.
type AutoEndArgs struct{}

// Kind implements river.JobArgs.
func (AutoEndArgs) Kind() string { return AutoEndKind }

// AutoEndWorker ends running sessions past their duration.
type AutoEndWorker struct {
	river.WorkerDefaults[AutoEndArgs]

	svc SessionService
	now func() time.Time
	log *slog.Logger
}

// NewAutoEndWorker builds the worker.
func NewAutoEndWorker(svc SessionService, log *slog.Logger) *AutoEndWorker {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &AutoEndWorker{svc: svc, now: func() time.Time { return time.Now().UTC() }, log: log}
}

// Work implements river.Worker.
func (w *AutoEndWorker) Work(ctx context.Context, _ *river.Job[AutoEndArgs]) error {
	ended, err := w.svc.AutoEndDue(ctx, w.now())
	if err != nil {
		return err
	}
	if len(ended) > 0 {
		w.log.InfoContext(ctx, "rooms: sessions auto-ended", "count", len(ended))
	}
	return nil
}

// RemindersArgs has no fields: the every-minute schedule decides when to run.
type RemindersArgs struct{}

// Kind implements river.JobArgs.
func (RemindersArgs) Kind() string { return RemindersKind }

// RemindersWorker claims sessions starting within ten minutes. Writing the
// notification inbox rows is wired when the notify module lands (M11); the
// claim itself is idempotent so a retry sends nothing twice.
type RemindersWorker struct {
	river.WorkerDefaults[RemindersArgs]

	svc SessionService
	now func() time.Time
	log *slog.Logger
}

// NewRemindersWorker builds the worker.
func NewRemindersWorker(svc SessionService, log *slog.Logger) *RemindersWorker {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &RemindersWorker{svc: svc, now: func() time.Time { return time.Now().UTC() }, log: log}
}

// Work implements river.Worker.
func (w *RemindersWorker) Work(ctx context.Context, _ *river.Job[RemindersArgs]) error {
	due, err := w.svc.RemindDue(ctx, w.now())
	if err != nil {
		return err
	}
	for _, s := range due {
		w.log.InfoContext(ctx, "rooms: session starts soon",
			"sessionId", s.ID, "roomId", s.RoomID, "startsAt", s.StartsAt)
	}
	return nil
}
