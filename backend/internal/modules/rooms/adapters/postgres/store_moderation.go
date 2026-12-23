package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	roomsdb "github.com/3laa-812/nex/backend/internal/modules/rooms/adapters/postgres/gen"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// IsMemberMuted reports whether the member is muted. Non-members are not muted.
func (s *Store) IsMemberMuted(ctx context.Context, tx db.Tx, roomID, userID uuid.UUID) (bool, error) {
	muted, err := s.qtx(tx).MemberMuted(ctx, roomsdb.MemberMutedParams{RoomID: roomID, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return muted, nil
}

// SetMemberMuted updates the muted flag; false means there is no such member.
func (s *Store) SetMemberMuted(ctx context.Context, tx db.Tx, roomID, userID uuid.UUID, muted bool) (bool, error) {
	n, err := s.qtx(tx).SetMemberMuted(ctx, roomsdb.SetMemberMutedParams{
		Muted:  muted,
		RoomID: roomID,
		UserID: userID,
	})
	return n > 0, err
}

// ListRoomIDsAfter returns room ids after the cursor in ascending order.
func (s *Store) ListRoomIDsAfter(ctx context.Context, tx db.Tx, afterID *uuid.UUID, limit int) ([]uuid.UUID, error) {
	return s.qtx(tx).ListRoomIDsAfter(ctx, roomsdb.ListRoomIDsAfterParams{
		AfterID: afterID,
		Lim:     int32(limit), // #nosec G115 -- small batch limit
	})
}

// CountRoomMembers counts real membership rows for a room.
func (s *Store) CountRoomMembers(ctx context.Context, tx db.Tx, roomID uuid.UUID) (int, error) {
	n, err := s.qtx(tx).CountRoomMembers(ctx, roomID)
	return int(n), err
}

// ReconcileRoomMemberCount sets member_count from the real row count. The
// count is capped at capacity to satisfy the table check constraint.
func (s *Store) ReconcileRoomMemberCount(ctx context.Context, tx db.Tx, roomID uuid.UUID, count int) (bool, error) {
	n, err := s.qtx(tx).ReconcileRoomMemberCount(ctx, roomsdb.ReconcileRoomMemberCountParams{
		MemberCount: int32(count), // #nosec G115 -- bounded by capacity
		ID:          roomID,
	})
	return n > 0, err
}
