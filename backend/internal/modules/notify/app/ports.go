package app

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/notify/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// Store is the persistence port of the notify module.
type Store interface {
	LockUser(ctx context.Context, tx db.Tx, userID uuid.UUID) error
	NextSeq(ctx context.Context, tx db.Tx, userID uuid.UUID) (int64, error)
	GetCursor(ctx context.Context, tx db.Tx, userID uuid.UUID) (int64, error)
	FindByDedupe(ctx context.Context, tx db.Tx, userID uuid.UUID, typ, key string) (uuid.UUID, bool, error)
	InsertNotification(ctx context.Context, tx db.Tx, n domain.Notification) error
	GetNotification(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.Notification, error)
	ListNotifications(ctx context.Context, tx db.Tx, userID uuid.UUID, beforeSeq int64, limit int) ([]domain.Notification, error)
	CountUnread(ctx context.Context, tx db.Tx, userID uuid.UUID) (int, error)
	MarkRead(ctx context.Context, tx db.Tx, userID uuid.UUID, upToSeq int64, at time.Time) (int64, error)
	CancelPendingDeliveries(ctx context.Context, tx db.Tx, userID uuid.UUID, upToSeq int64) error

	InsertSyncLog(ctx context.Context, tx db.Tx, c domain.SyncChange) error
	ListSyncSince(ctx context.Context, tx db.Tx, userID uuid.UUID, since int64, limit int) ([]domain.SyncChange, error)
	HasSyncOlderThan(ctx context.Context, tx db.Tx, userID uuid.UUID, since int64, cutoff time.Time) (bool, error)

	ClaimMutation(ctx context.Context, tx db.Tx, userID, mutationID uuid.UUID, kind string, at time.Time) (bool, error)
	ReleaseMutation(ctx context.Context, tx db.Tx, userID, mutationID uuid.UUID) error

	InsertDelivery(ctx context.Context, tx db.Tx, d domain.Delivery) error
	ListDeliveries(ctx context.Context, tx db.Tx, notificationID uuid.UUID) ([]domain.Delivery, error)
	UpdateDeliveryState(ctx context.Context, tx db.Tx, id uuid.UUID, state string, lastError *string, sentAt *time.Time) error

	UpsertDevice(ctx context.Context, tx db.Tx, d domain.Device) (domain.Device, error)
	DeleteDevice(ctx context.Context, tx db.Tx, userID, id uuid.UUID) (bool, error)
	ListDevices(ctx context.Context, tx db.Tx, userID uuid.UUID) ([]domain.Device, error)

	ListPreferences(ctx context.Context, tx db.Tx, userID uuid.UUID) ([]domain.Preference, error)
	ReplacePreferences(ctx context.Context, tx db.Tx, userID uuid.UUID, items []domain.Preference) error
}

// Enqueuer inserts the delivery job in the caller's transaction.
type Enqueuer interface {
	EnqueueDelivery(ctx context.Context, tx db.Tx, notificationID uuid.UUID) error
}

// LearningPort applies offline learning mutations through the learning app API.
type LearningPort interface {
	ApplyTopicStatus(ctx context.Context, userID, roadmapID, topicID uuid.UUID, status string, baseVersion int) error
	AppendTopicNote(ctx context.Context, userID, roadmapID, topicID, clientID uuid.UUID, body string) error
}

// MissionPort appends offline mission process-log entries.
type MissionPort interface {
	AppendProcessLog(ctx context.Context, userID, submissionID, clientID uuid.UUID, kind, body string) error
}

// SimPort submits offline simulation steps.
type SimPort interface {
	SubmitSimulationStep(ctx context.Context, userID, runID uuid.UUID, stepKey, optionID string) error
}

// Directory resolves user contact fields without querying the identity schema.
type Directory interface {
	Email(ctx context.Context, userID uuid.UUID) (string, error)
	Timezone(ctx context.Context, userID uuid.UUID) (string, error)
}

// NotificationPublisher pushes an event frame to a user's WebSocket channel.
type NotificationPublisher interface {
	PublishNotification(ctx context.Context, n domain.Notification) error
}

// SocketChecker reports whether the user has an active WebSocket in any node.
type SocketChecker interface {
	IsOnline(ctx context.Context, userID uuid.UUID) (bool, error)
}

// PushSender sends one Web Push message. gone is true when the endpoint is
// dead (HTTP 404/410) and must be pruned.
type PushSender interface {
	Send(ctx context.Context, d domain.Device, payload []byte) (gone bool, err error)
}

// EmailSender sends one notification email. The adapter adds the unsubscribe
// link required by the rules.
type EmailSender interface {
	SendNotification(ctx context.Context, to, subject, body string) error
}

// Clock returns the current time.
type Clock interface {
	Now() time.Time
}
