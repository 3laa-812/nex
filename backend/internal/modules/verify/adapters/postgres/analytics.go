package postgres

import (
	"context"

	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// MetricAssignmentsByState counts review assignments in a state.
func (s *Store) MetricAssignmentsByState(ctx context.Context, tx db.Tx, state string) (int, error) {
	n, err := s.q.WithTx(tx).CountAssignmentsByState(ctx, state)
	return int(n), err
}

// MetricReviews counts completed reviews.
func (s *Store) MetricReviews(ctx context.Context, tx db.Tx) (int, error) {
	n, err := s.q.WithTx(tx).CountReviews(ctx)
	return int(n), err
}

// MetricAvgReviewHours is the mean hours from assignment to review.
func (s *Store) MetricAvgReviewHours(ctx context.Context, tx db.Tx) (float64, error) {
	return s.q.WithTx(tx).AvgReviewHours(ctx)
}
