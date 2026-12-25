package postgres

import (
	"context"

	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// MetricEnrollments counts all mission enrollments.
func (s *Store) MetricEnrollments(ctx context.Context, tx db.Tx) (int, error) {
	n, err := s.q.WithTx(tx).CountEnrollments(ctx)
	return int(n), err
}

// MetricEnrollmentsByState counts enrollments in a state.
func (s *Store) MetricEnrollmentsByState(ctx context.Context, tx db.Tx, state string) (int, error) {
	n, err := s.q.WithTx(tx).CountEnrollmentsByState(ctx, state)
	return int(n), err
}

// MetricSubmissions counts all submissions.
func (s *Store) MetricSubmissions(ctx context.Context, tx db.Tx) (int, error) {
	n, err := s.q.WithTx(tx).CountSubmissions(ctx)
	return int(n), err
}

// MetricSubmissionsByState counts submissions in a state.
func (s *Store) MetricSubmissionsByState(ctx context.Context, tx db.Tx, state string) (int, error) {
	n, err := s.q.WithTx(tx).CountSubmissionsByState(ctx, state)
	return int(n), err
}
