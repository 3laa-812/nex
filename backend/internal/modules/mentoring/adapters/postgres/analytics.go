package postgres

import (
	"context"

	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// MetricBookingsTotal counts all bookings.
func (s *Store) MetricBookingsTotal(ctx context.Context, tx db.Tx) (int, error) {
	n, err := s.q.WithTx(tx).CountBookingsTotal(ctx)
	return int(n), err
}

// MetricBookingsByState counts bookings in a state.
func (s *Store) MetricBookingsByState(ctx context.Context, tx db.Tx, state string) (int, error) {
	n, err := s.q.WithTx(tx).CountBookingsByState(ctx, state)
	return int(n), err
}
