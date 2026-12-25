package postgres

import (
	"context"

	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// MetricActiveUsersByRole counts active accounts holding a role.
func (r *Users) MetricActiveUsersByRole(ctx context.Context, tx db.Tx, role string) (int, error) {
	n, err := q(tx).CountActiveUsersByRole(ctx, role)
	return int(n), err
}

// MetricApplicationsByState counts mentor applications in a state.
func (r *Users) MetricApplicationsByState(ctx context.Context, tx db.Tx, state string) (int, error) {
	n, err := q(tx).CountApplicationsByState(ctx, state)
	return int(n), err
}
