package postgres

import (
	"context"

	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// MetricBookingsTotal counts all bookings.
func (s *Store) MetricBookingsTotal(ctx context.Context, tx db.Tx) (int, error) {
	q := s.q
	if tx != nil {
		q = q.WithTx(tx)
	}
	n, err := q.CountBookingsTotal(ctx)
	return int(n), err
}

// MetricBookingsByState counts bookings in a state.
func (s *Store) MetricBookingsByState(ctx context.Context, tx db.Tx, state string) (int, error) {
	q := s.q
	if tx != nil {
		q = q.WithTx(tx)
	}
	n, err := q.CountBookingsByState(ctx, state)
	return int(n), err
}
