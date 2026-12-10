//go:build integration

// Package testkit starts real dependencies for repository tests.
// Containers are started per test for now; share them per package once a
// module has more than one integration test.
package testkit

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/database"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/jobs"
	"github.com/3laa-812/nex/backend/migrations"
)

// NewPostgres starts Postgres 19, applies every migration in migrations.Order,
// and returns a pool closed when the test ends.
func NewPostgres(t *testing.T) *pgxpool.Pool {
	t.Helper()
	if testing.Short() {
		t.Skip("integration test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	container, err := postgres.Run(ctx,
		"postgres:19",
		postgres.WithDatabase("nex"),
		postgres.WithUsername("nex"),
		postgres.WithPassword("nex"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		t.Fatalf("postgres: %v", err)
	}
	t.Cleanup(func() {
		if err := container.Terminate(context.Background()); err != nil {
			t.Errorf("terminate postgres: %v", err)
		}
	})

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("postgres dsn: %v", err)
	}

	pool, err := db.Open(ctx, db.Options{
		URL:              dsn,
		MaxConns:         4,
		StatementTimeout: 5 * time.Second,
		LockTimeout:      2 * time.Second,
		AppName:          "nex-test",
	})
	if err != nil {
		t.Fatalf("db open: %v", err)
	}
	t.Cleanup(pool.Close)

	if err := migrate(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	// River's tables are part of the schema every worker test needs.
	if err := jobs.Migrate(ctx, pool, nil); err != nil {
		t.Fatalf("river migrate: %v", err)
	}
	return pool
}

func migrate(ctx context.Context, pool *pgxpool.Pool) (err error) {
	sqlDB := stdlib.OpenDBFromPool(pool)
	defer func() {
		if cerr := sqlDB.Close(); err == nil {
			err = cerr
		}
	}()

	for _, module := range migrations.Order {
		if err = up(ctx, sqlDB, module); err != nil {
			return fmt.Errorf("%s: %w", module, err)
		}
	}
	return nil
}

func up(ctx context.Context, sqlDB *sql.DB, module string) error {
	sub, err := fs.Sub(migrations.FS, module)
	if err != nil {
		return err
	}
	store, err := database.NewStore(database.DialectPostgres, "goose_"+module)
	if err != nil {
		return err
	}
	provider, err := goose.NewProvider("", sqlDB, sub, goose.WithStore(store))
	if err != nil {
		return err
	}
	_, err = provider.Up(ctx)
	return err
}
