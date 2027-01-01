package app

import (
	"context"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/rooms/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// SetMemberMuted mutes or unmutes a room member. Only the host can call it.
func (s *Service) SetMemberMuted(ctx context.Context, callerID, roomID, targetID uuid.UUID, muted bool) error {
	return s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		if _, err := s.repo.GetRoom(ctx, tx, roomID); err != nil {
			return err
		}
		if err := s.requireHost(ctx, tx, roomID, callerID); err != nil {
			return err
		}
		role, ok, err := s.repo.GetMemberRole(ctx, tx, roomID, targetID)
		if err != nil {
			return err
		}
		if !ok {
			return domain.ErrMemberNotFound
		}
		if role == domain.RoleHost {
			return domain.ErrCannotModerateHost
		}
		updated, err := s.repo.SetMemberMuted(ctx, tx, roomID, targetID, muted)
		if err != nil {
			return err
		}
		if !updated {
			return domain.ErrMemberNotFound
		}
		return nil
	})
}

// RemoveMember removes a member from a room and frees their seat. Only the
// host can call it. Removing a user who is not a member is a no-op.
func (s *Service) RemoveMember(ctx context.Context, callerID, roomID, targetID uuid.UUID) error {
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		if _, err := s.repo.GetRoom(ctx, tx, roomID); err != nil {
			return err
		}
		if err := s.requireHost(ctx, tx, roomID, callerID); err != nil {
			return err
		}
		role, ok, err := s.repo.GetMemberRole(ctx, tx, roomID, targetID)
		if err != nil {
			return err
		}
		if !ok {
			return nil
		}
		if role == domain.RoleHost {
			return domain.ErrCannotModerateHost
		}
		removed, err := s.repo.DeleteMember(ctx, tx, roomID, targetID)
		if err != nil {
			return err
		}
		if !removed {
			return nil
		}
		_, err = s.repo.ReleaseSeat(ctx, tx, roomID)
		return err
	})
	if err != nil {
		return err
	}
	s.evict(ctx, roomID, &targetID)
	return nil
}

// ReconcileCounters repairs member_count drift in keyset batches. It returns
// the number of rooms whose counter changed. It is safe to run again.
func (s *Service) ReconcileCounters(ctx context.Context, batchSize int) (int, error) {
	if batchSize <= 0 {
		batchSize = 500
	}
	var after *uuid.UUID
	total := 0
	for {
		var ids []uuid.UUID
		if err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
			var err error
			ids, err = s.repo.ListRoomIDsAfter(ctx, tx, after, batchSize)
			return err
		}); err != nil {
			return total, err
		}
		if len(ids) == 0 {
			return total, nil
		}
		for _, id := range ids {
			fixed := false
			if err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
				count, err := s.repo.CountRoomMembers(ctx, tx, id)
				if err != nil {
					return err
				}
				fixed, err = s.repo.ReconcileRoomMemberCount(ctx, tx, id, count)
				return err
			}); err != nil {
				return total, err
			}
			if fixed {
				total++
			}
		}
		last := ids[len(ids)-1]
		after = &last
		if len(ids) < batchSize {
			return total, nil
		}
	}
}
