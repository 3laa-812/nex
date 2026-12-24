// Package postgres is the notify persistence adapter.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	notifydb "github.com/3laa-812/nex/backend/internal/modules/notify/adapters/postgres/gen"
	"github.com/3laa-812/nex/backend/internal/modules/notify/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// Store implements the notify app repository.
type Store struct {
	pool *pgxpool.Pool
	q    *notifydb.Queries
}

// New creates a Store over pool.
func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, q: notifydb.New(pool)}
}

// NewTxQueries creates a Store for use inside a transaction only; pool may be nil.
func NewTxQueries() *Store {
	return &Store{q: nil}
}

func (s *Store) qtx(tx db.Tx) *notifydb.Queries {
	if tx != nil {
		return s.q.WithTx(tx)
	}
	return notifydb.New(s.pool)
}

// LockUser takes the per-user advisory lock for the transaction.
func (s *Store) LockUser(ctx context.Context, tx db.Tx, userID uuid.UUID) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1::text))`, userID)
	return err
}

// NextSeq returns the next per-user sequence number.
func (s *Store) NextSeq(ctx context.Context, tx db.Tx, userID uuid.UUID) (int64, error) {
	return s.qtx(tx).NextUserSeq(ctx, userID)
}

// GetCursor returns the latest allocated sequence, 0 when none.
func (s *Store) GetCursor(ctx context.Context, tx db.Tx, userID uuid.UUID) (int64, error) {
	seq, err := s.qtx(tx).GetUserCursor(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return seq, err
}

// FindByDedupe looks up an existing notification with the same dedupe key.
func (s *Store) FindByDedupe(ctx context.Context, tx db.Tx, userID uuid.UUID, typ, key string) (uuid.UUID, bool, error) {
	id, err := s.qtx(tx).FindNotificationByDedupe(ctx, notifydb.FindNotificationByDedupeParams{
		UserID: userID, Type: typ, DedupeKey: &key,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, false, nil
	}
	if err != nil {
		return uuid.Nil, false, err
	}
	return id, true, nil
}

// InsertNotification writes one inbox row.
func (s *Store) InsertNotification(ctx context.Context, tx db.Tx, n domain.Notification) error {
	return s.qtx(tx).InsertNotification(ctx, notifydb.InsertNotificationParams{
		ID: n.ID, UserID: n.UserID, Seq: n.Seq, Type: n.Type,
		Payload: n.Payload, DedupeKey: n.DedupeKey, CreatedAt: n.CreatedAt,
		ReadAt: timestamptz(n.ReadAt),
	})
}

// GetNotification returns one notification.
func (s *Store) GetNotification(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.Notification, error) {
	row, err := s.qtx(tx).GetNotificationByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Notification{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Notification{}, err
	}
	return toNotification(row), nil
}

// ListNotifications returns rows newest first, before beforeSeq when positive.
func (s *Store) ListNotifications(ctx context.Context, tx db.Tx, userID uuid.UUID, beforeSeq int64, limit int) ([]domain.Notification, error) {
	rows, err := s.qtx(tx).ListNotifications(ctx, notifydb.ListNotificationsParams{
		UserID: userID, Column2: beforeSeq, Limit: int32(limit), // #nosec G115 -- bounded
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Notification, 0, len(rows))
	for _, r := range rows {
		out = append(out, toNotification(r))
	}
	return out, nil
}

// CountUnread returns the unread count.
func (s *Store) CountUnread(ctx context.Context, tx db.Tx, userID uuid.UUID) (int, error) {
	n, err := s.qtx(tx).CountUnreadNotifications(ctx, userID)
	return int(n), err
}

// MarkRead marks rows up to upToSeq read.
func (s *Store) MarkRead(ctx context.Context, tx db.Tx, userID uuid.UUID, upToSeq int64, at time.Time) (int64, error) {
	return s.qtx(tx).MarkNotificationsRead(ctx, notifydb.MarkNotificationsReadParams{
		UserID: userID, Seq: upToSeq, ReadAt: timestamptz(&at),
	})
}

// CancelPendingDeliveries cancels queued push/email rows up to upToSeq.
func (s *Store) CancelPendingDeliveries(ctx context.Context, tx db.Tx, userID uuid.UUID, upToSeq int64) error {
	return s.qtx(tx).CancelPendingDeliveries(ctx, notifydb.CancelPendingDeliveriesParams{UserID: userID, Seq: upToSeq})
}

// InsertSyncLog appends one change-feed row.
func (s *Store) InsertSyncLog(ctx context.Context, tx db.Tx, c domain.SyncChange) error {
	return s.qtx(tx).InsertSyncLog(ctx, notifydb.InsertSyncLogParams{
		UserID: c.UserID, Seq: c.Seq, Entity: c.Entity, EntityID: c.EntityID,
		Op: c.Op, Version: c.Version, ChangedAt: c.ChangedAt,
	})
}

// ListSyncSince returns rows after since in ascending order.
func (s *Store) ListSyncSince(ctx context.Context, tx db.Tx, userID uuid.UUID, since int64, limit int) ([]domain.SyncChange, error) {
	rows, err := s.qtx(tx).ListSyncSince(ctx, notifydb.ListSyncSinceParams{
		UserID: userID, Seq: since, Limit: int32(limit), // #nosec G115 -- bounded
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.SyncChange, 0, len(rows))
	for _, r := range rows {
		out = append(out, domain.SyncChange{
			UserID: r.UserID, Seq: r.Seq, Entity: r.Entity, EntityID: r.EntityID,
			Op: r.Op, Version: r.Version, ChangedAt: r.ChangedAt,
		})
	}
	return out, nil
}

// HasSyncOlderThan reports whether changes after since are older than cutoff.
func (s *Store) HasSyncOlderThan(ctx context.Context, tx db.Tx, userID uuid.UUID, since int64, cutoff time.Time) (bool, error) {
	return s.qtx(tx).HasSyncOlderThan(ctx, notifydb.HasSyncOlderThanParams{
		UserID: userID, Seq: since, ChangedAt: cutoff,
	})
}

// ClaimMutation inserts the idempotency row; false when the id already exists.
func (s *Store) ClaimMutation(ctx context.Context, tx db.Tx, userID, mutationID uuid.UUID, kind string, at time.Time) (bool, error) {
	n, err := s.qtx(tx).ClaimSyncMutation(ctx, notifydb.ClaimSyncMutationParams{
		UserID: userID, MutationID: mutationID, Kind: kind, AppliedAt: at,
	})
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// ReleaseMutation removes a claim so a transient failure can retry.
func (s *Store) ReleaseMutation(ctx context.Context, tx db.Tx, userID, mutationID uuid.UUID) error {
	return s.qtx(tx).DeleteSyncMutation(ctx, notifydb.DeleteSyncMutationParams{UserID: userID, MutationID: mutationID})
}

// InsertDelivery writes a delivery row.
func (s *Store) InsertDelivery(ctx context.Context, tx db.Tx, d domain.Delivery) error {
	_, err := s.qtx(tx).InsertDelivery(ctx, notifydb.InsertDeliveryParams{
		ID: d.ID, NotificationID: d.NotificationID, UserID: d.UserID,
		Channel: d.Channel, DeviceID: d.DeviceID, State: d.State,
		ScheduledAt: d.ScheduledAt, CreatedAt: d.CreatedAt,
	})
	return err
}

// ListDeliveries returns every delivery row of a notification.
func (s *Store) ListDeliveries(ctx context.Context, tx db.Tx, notificationID uuid.UUID) ([]domain.Delivery, error) {
	rows, err := s.qtx(tx).ListDeliveriesForNotification(ctx, notificationID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Delivery, 0, len(rows))
	for _, r := range rows {
		out = append(out, domain.Delivery{
			ID: r.ID, NotificationID: r.NotificationID, UserID: r.UserID,
			Channel: r.Channel, DeviceID: r.DeviceID, State: r.State,
			Attempts: r.Attempts, LastError: r.LastError, ScheduledAt: r.ScheduledAt,
			SentAt: timePtr(r.SentAt), CreatedAt: r.CreatedAt,
		})
	}
	return out, nil
}

// UpdateDeliveryState records the attempt result.
func (s *Store) UpdateDeliveryState(ctx context.Context, tx db.Tx, id uuid.UUID, state string, lastError *string, sentAt *time.Time) error {
	return s.qtx(tx).UpdateDeliveryState(ctx, notifydb.UpdateDeliveryStateParams{
		ID: id, State: state, LastError: lastError, SentAt: timestamptz(sentAt),
	})
}

// UpsertDevice inserts or refreshes a push subscription by endpoint.
func (s *Store) UpsertDevice(ctx context.Context, tx db.Tx, d domain.Device) (domain.Device, error) {
	row, err := s.qtx(tx).UpsertDevice(ctx, notifydb.UpsertDeviceParams{
		ID: d.ID, UserID: d.UserID, Platform: d.Platform, Endpoint: d.Endpoint,
		P256dh: d.P256dh, Auth: d.Auth, LastSeen: d.LastSeen, CreatedAt: d.CreatedAt,
	})
	if err != nil {
		return domain.Device{}, err
	}
	return toDevice(row), nil
}

// DeleteDevice removes one device owned by userID.
func (s *Store) DeleteDevice(ctx context.Context, tx db.Tx, userID, id uuid.UUID) (bool, error) {
	n, err := s.qtx(tx).DeleteDevice(ctx, notifydb.DeleteDeviceParams{ID: id, UserID: userID})
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// ListDevices returns a user's push subscriptions.
func (s *Store) ListDevices(ctx context.Context, tx db.Tx, userID uuid.UUID) ([]domain.Device, error) {
	rows, err := s.qtx(tx).ListDevices(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Device, 0, len(rows))
	for _, r := range rows {
		out = append(out, toDevice(r))
	}
	return out, nil
}

// ListPreferences returns stored preference rows for userID.
func (s *Store) ListPreferences(ctx context.Context, tx db.Tx, userID uuid.UUID) ([]domain.Preference, error) {
	rows, err := s.qtx(tx).ListPreferences(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Preference, 0, len(rows))
	for _, r := range rows {
		out = append(out, domain.Preference{
			UserID: r.UserID, Type: r.Type, Channel: r.Channel, Enabled: r.Enabled,
			QuietStart: clockString(r.QuietStart), QuietEnd: clockString(r.QuietEnd),
		})
	}
	return out, nil
}

// ReplacePreferences replaces all preference rows for userID in tx.
func (s *Store) ReplacePreferences(ctx context.Context, tx db.Tx, userID uuid.UUID, items []domain.Preference) error {
	q := s.qtx(tx)
	if err := q.DeletePreferences(ctx, userID); err != nil {
		return err
	}
	for _, p := range items {
		if err := q.InsertPreference(ctx, notifydb.InsertPreferenceParams{
			UserID: userID, Type: p.Type, Channel: p.Channel, Enabled: p.Enabled,
			QuietStart: pgTime(p.QuietStart), QuietEnd: pgTime(p.QuietEnd),
		}); err != nil {
			return err
		}
	}
	return nil
}

func toNotification(r notifydb.NotifyNotification) domain.Notification {
	return domain.Notification{
		ID: r.ID, UserID: r.UserID, Seq: r.Seq, Type: r.Type, Payload: r.Payload,
		DedupeKey: r.DedupeKey, CreatedAt: r.CreatedAt, ReadAt: timePtr(r.ReadAt),
	}
}

func toDevice(r notifydb.NotifyDevice) domain.Device {
	return domain.Device{
		ID: r.ID, UserID: r.UserID, Platform: r.Platform, Endpoint: r.Endpoint,
		P256dh: r.P256dh, Auth: r.Auth, LastSeen: r.LastSeen, CreatedAt: r.CreatedAt,
	}
}

func timestamptz(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *t, Valid: true}
}

func timePtr(v pgtype.Timestamptz) *time.Time {
	if !v.Valid {
		return nil
	}
	t := v.Time
	return &t
}

func clockString(v pgtype.Time) string {
	if !v.Valid {
		return ""
	}
	sec := v.Microseconds / 1_000_000
	h := sec / 3600
	m := (sec % 3600) / 60
	return fmt.Sprintf("%02d:%02d", h, m)
}

func pgTime(s string) pgtype.Time {
	mins, ok := domain.ParseClock(s)
	if !ok {
		return pgtype.Time{}
	}
	return pgtype.Time{Microseconds: int64(mins) * 60 * 1_000_000, Valid: true}
}
