// Package postgres provides admin support.
package postgres

import (
	admindb "github.com/3laa-812/nex/backend/internal/modules/admin/adapters/postgres/gen"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// Store is part of the admin module.
type Store struct {
	Reports *Reports
}

// New is part of the admin module.
func New() *Store {
	return &Store{Reports: &Reports{}}
}

func q(tx db.Tx) *admindb.Queries { return admindb.New(tx) }
