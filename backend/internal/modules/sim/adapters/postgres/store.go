// Package postgres is the sim persistence adapter.
package postgres

import (
	"github.com/jackc/pgx/v5/pgxpool"

	simdb "github.com/3laa-812/nex/backend/internal/modules/sim/adapters/postgres/gen"
)

// Store implements sim app repositories.
type Store struct {
	q *simdb.Queries
}

// NewStore creates a Store.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{q: simdb.New(pool)}
}

// Queries exposes the generated queries for tests.
func (s *Store) Queries() *simdb.Queries { return s.q }
