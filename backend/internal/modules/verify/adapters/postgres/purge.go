package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// EraseUser deletes reviewer-owned verification data for the purged account.
func (s *Store) EraseUser(ctx context.Context, tx db.Tx, userID uuid.UUID) error {
	q := s.q.WithTx(tx)
	if err := q.PurgeVerifyReviews(ctx, userID); err != nil {
		return err
	}
	if err := q.PurgeVerifyAssignments(ctx, userID); err != nil {
		return err
	}
	if err := q.PurgeVerifyReviewerCapacity(ctx, userID); err != nil {
		return err
	}
	return q.PurgeVerifyReviewers(ctx, userID)
}
