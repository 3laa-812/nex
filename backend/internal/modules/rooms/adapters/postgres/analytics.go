package postgres

import (
	"context"
	"time"

	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// MetricRoomsByStatus counts rooms in a status.
func (s *Store) MetricRoomsByStatus(ctx context.Context, tx db.Tx, status string) (int, error) {
	n, err := s.qtx(tx).CountRoomsByStatus(ctx, status)
	return int(n), err
}

// MetricMessagesSince counts messages at or after a time.
func (s *Store) MetricMessagesSince(ctx context.Context, tx db.Tx, since time.Time) (int, error) {
	n, err := s.qtx(tx).CountMessagesSince(ctx, since)
	return int(n), err
}
