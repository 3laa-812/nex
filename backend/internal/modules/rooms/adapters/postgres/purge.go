package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// EraseUser removes the purged account from rooms, deletes messages it wrote,
// and deletes rooms it owns.
func (s *Store) EraseUser(ctx context.Context, tx db.Tx, userID uuid.UUID) error {
	q := s.qtx(tx)
	if err := q.PurgeRoomSessionGoalsForUser(ctx, userID); err != nil {
		return err
	}
	if err := q.PurgeRoomMessagesForUser(ctx, userID); err != nil {
		return err
	}
	if err := q.ReleaseUserRoomSeats(ctx, userID); err != nil {
		return err
	}
	if err := q.PurgeRoomMembersForUser(ctx, userID); err != nil {
		return err
	}
	if err := q.PurgeOwnedRoomSessionGoals(ctx, userID); err != nil {
		return err
	}
	if err := q.PurgeOwnedRoomSessions(ctx, userID); err != nil {
		return err
	}
	if err := q.PurgeOwnedRoomMembers(ctx, userID); err != nil {
		return err
	}
	if err := q.PurgeOwnedRoomMessages(ctx, userID); err != nil {
		return err
	}
	if err := q.PurgeOwnedRoomSeq(ctx, userID); err != nil {
		return err
	}
	return q.PurgeOwnedRooms(ctx, userID)
}
