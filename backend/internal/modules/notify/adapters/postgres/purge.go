package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// EraseUser deletes notifications, devices, preferences and sync state for the
// purged account.
func (s *Store) EraseUser(ctx context.Context, tx db.Tx, userID uuid.UUID) error {
	q := s.qtx(tx)
	if err := q.PurgeNotifyDeliveries(ctx, userID); err != nil {
		return err
	}
	if err := q.PurgeNotifyNotifications(ctx, userID); err != nil {
		return err
	}
	if err := q.PurgeNotifySyncLog(ctx, userID); err != nil {
		return err
	}
	if err := q.PurgeNotifySyncMutations(ctx, userID); err != nil {
		return err
	}
	if err := q.PurgeNotifyDevices(ctx, userID); err != nil {
		return err
	}
	if err := q.PurgeNotifyPreferences(ctx, userID); err != nil {
		return err
	}
	return q.PurgeNotifyUserCursor(ctx, userID)
}
