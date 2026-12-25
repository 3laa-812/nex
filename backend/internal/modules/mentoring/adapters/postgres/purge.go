package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// EraseUser deletes mentoring data for the purged mentor or student.
func (s *Store) EraseUser(ctx context.Context, tx db.Tx, userID uuid.UUID) error {
	q := s.q
	if tx != nil {
		q = q.WithTx(tx)
	}
	if err := q.PurgeMentoringFeedback(ctx, userID); err != nil {
		return err
	}
	if err := q.PurgeMentoringActionItems(ctx, userID); err != nil {
		return err
	}
	if err := q.PurgeMentoringSessionNotes(ctx, userID); err != nil {
		return err
	}
	if err := q.PurgeMentoringBookings(ctx, userID); err != nil {
		return err
	}
	if err := q.PurgeMentoringAvailabilityRules(ctx, userID); err != nil {
		return err
	}
	return q.PurgeMentoringTimeOff(ctx, userID)
}
