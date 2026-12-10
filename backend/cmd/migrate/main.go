// Command migrate applies embedded goose migrations module by module, each
// with its own version table (goose_<module>). Run it as a one-off job
// before rolling out api/ws/worker. Usage: migrate [up|status]
package main

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"os"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/database"

	"github.com/3laa-812/nex/backend/internal/platform/config"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/jobs"
	"github.com/3laa-812/nex/backend/internal/platform/obs"
	"github.com/3laa-812/nex/backend/migrations"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "migrate:", err)
		os.Exit(1)
	}
}

func run() error {
	cmd := "up"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := obs.NewLogger(cfg.LogLevel, "migrate")
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := db.Open(ctx, db.Options{
		URL:         cfg.DatabaseURL,
		MaxConns:    2,
		LockTimeout: cfg.DBLockTO,
		AppName:     "nex-migrate",
	})
	if err != nil {
		return err
	}
	defer pool.Close()
	sqlDB := stdlib.OpenDBFromPool(pool)
	defer func() {
		if err := sqlDB.Close(); err != nil {
			log.Error("close db", "err", err)
		}
	}()

	for _, module := range migrations.Order {
		p, err := provider(sqlDB, module)
		if err != nil {
			return fmt.Errorf("%s: %w", module, err)
		}
		switch cmd {
		case "up":
			results, err := p.Up(ctx)
			if err != nil {
				return fmt.Errorf("%s: %w", module, err)
			}
			for _, r := range results {
				log.Info("applied", "module", module, "version", r.Source.Version, "path", r.Source.Path, "took", r.Duration)
			}
		case "status":
			statuses, err := p.Status(ctx)
			if err != nil {
				return fmt.Errorf("%s: %w", module, err)
			}
			for _, s := range statuses {
				log.Info("status", "module", module, "version", s.Source.Version, "state", s.State)
			}
		default:
			return fmt.Errorf("unknown command %q (want up or status)", cmd)
		}
	}

	// River's job tables come after the module migrations.
	switch cmd {
	case "up":
		if err := jobs.Migrate(ctx, pool, log); err != nil {
			return err
		}
	case "status":
		if err := jobs.Validate(ctx, pool); err != nil {
			return err
		}
		log.Info("river schema is current")
	}
	return nil
}

func provider(sqlDB *sql.DB, module string) (*goose.Provider, error) {
	sub, err := fs.Sub(migrations.FS, module)
	if err != nil {
		return nil, err
	}
	store, err := database.NewStore(database.DialectPostgres, "goose_"+module)
	if err != nil {
		return nil, err
	}
	// Dialect must be empty when a custom store is supplied.
	return goose.NewProvider("", sqlDB, sub, goose.WithStore(store))
}
