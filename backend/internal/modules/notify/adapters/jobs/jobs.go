// Package jobs holds the notify inbox consumer and delivery worker.
package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/riverqueue/river"

	notifyapp "github.com/3laa-812/nex/backend/internal/modules/notify/app"
	"github.com/3laa-812/nex/backend/internal/modules/notify/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/events"
	platformjobs "github.com/3laa-812/nex/backend/internal/platform/jobs"
)

// ConsumerInbox is the consumer name from docs/BE/06-events-and-jobs.md §5.
const ConsumerInbox = "notify.inbox"

// DeliverKind is the River job kind for best-effort notification delivery.
const DeliverKind = "notify.deliver"

// subscribed event types (05-domain-rules §11).
var inboxEvents = []string{
	domain.TypeBookingConfirmed,
	domain.TypeBookingCancelled,
	domain.TypeActionItemCreated,
	domain.TypeActionItemCompleted,
	domain.TypeReviewAssigned,
	domain.TypeVerificationCompleted,
	domain.TypeMentorApproved,
}

// Service is the subset of the notify app the consumer uses.
type Service interface {
	IngestEvent(ctx context.Context, tx db.Tx, eventType string, data json.RawMessage, at time.Time) error
	DeliverNotification(ctx context.Context, notificationID uuid.UUID) error
}

// EnqueueDelivery implements notifyapp.Enqueuer over the River client.
type EnqueueDelivery struct {
	client *platformjobs.Client
}

// NewEnqueuer returns a notifyapp.Enqueuer backed by client.
func NewEnqueuer(client *platformjobs.Client) *EnqueueDelivery {
	return &EnqueueDelivery{client: client}
}

// EnqueueDelivery inserts the deliver job in the caller's transaction.
func (e *EnqueueDelivery) EnqueueDelivery(ctx context.Context, tx db.Tx, notificationID uuid.UUID) error {
	_, err := e.client.InsertTx(ctx, tx, DeliverArgs{NotificationID: notificationID}, &river.InsertOpts{
		Queue:      platformjobs.QueueDefault,
		UniqueOpts: river.UniqueOpts{ByArgs: true},
	})
	if err != nil {
		return fmt.Errorf("notify: enqueue delivery of %s: %w", notificationID, err)
	}
	return nil
}

// Subscribe registers notify.inbox for the event-driven notification types.
// The handler writes the inbox row, sync log and delivery job in the same
// transaction that marks the event processed.
func Subscribe(reg *events.Registry, svc Service) error {
	for _, typ := range inboxEvents {
		eventType := typ
		if err := reg.Subscribe(eventType, ConsumerInbox, func(ctx context.Context, tx db.Tx, e events.Event) error {
			return svc.IngestEvent(ctx, tx, e.Type, e.Data, e.OccurredAt)
		}); err != nil {
			return err
		}
	}
	return nil
}

// DeliverArgs names the notification to deliver.
type DeliverArgs struct {
	NotificationID uuid.UUID `json:"notificationId"`
}

// Kind implements river.JobArgs.
func (DeliverArgs) Kind() string { return DeliverKind }

// DeliverWorker runs the best-effort channels of a notification.
type DeliverWorker struct {
	river.WorkerDefaults[DeliverArgs]

	svc Service
	log *slog.Logger
}

// NewDeliverWorker builds the worker.
func NewDeliverWorker(svc Service, log *slog.Logger) *DeliverWorker {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &DeliverWorker{svc: svc, log: log}
}

// Work implements river.Worker.
func (w *DeliverWorker) Work(ctx context.Context, job *river.Job[DeliverArgs]) error {
	if job.Args.NotificationID == uuid.Nil {
		return nil
	}
	err := w.svc.DeliverNotification(ctx, job.Args.NotificationID)
	var de *notifyapp.DeferError
	if errors.As(err, &de) {
		wait := time.Until(de.Until)
		if wait <= 0 {
			wait = time.Second
		}
		return river.JobSnooze(wait)
	}
	if err != nil {
		return err
	}
	return nil
}
