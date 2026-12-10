package jobs

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"

	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/events"
)

// Client is the River client with the pgx transaction type.
type Client = river.Client[pgx.Tx]

// Config is what the worker binary needs to build the client.
type Config struct {
	// Queues maps a queue name to its maximum worker count.
	Queues map[string]int
	// Register adds workers beyond the event consumer, for example the media
	// processing job. It runs once, before the client starts.
	Register func(*river.Workers)
}

// NewClient builds a River client that works jobs from every registry
// consumer and the given queues.
func NewClient(pool *pgxpool.Pool, reg *events.Registry, runner db.TxRunner, log *slog.Logger, cfg Config) (*Client, error) {
	if len(cfg.Queues) == 0 {
		return nil, fmt.Errorf("jobs: at least one queue is required")
	}
	workers := river.NewWorkers()
	river.AddWorker(workers, NewEventWorker(reg, runner, log))
	if cfg.Register != nil {
		cfg.Register(workers)
	}

	queues := make(map[string]river.QueueConfig, len(cfg.Queues))
	for name, maxWorkers := range cfg.Queues {
		if maxWorkers < 1 {
			return nil, fmt.Errorf("jobs: queue %q needs at least one worker", name)
		}
		queues[name] = river.QueueConfig{MaxWorkers: maxWorkers}
	}
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}

	client, err := river.NewClient[pgx.Tx](riverpgxv5.New(pool), &river.Config{
		Logger:  log,
		Queues:  queues,
		Workers: workers,
	})
	if err != nil {
		return nil, fmt.Errorf("jobs: new client: %w", err)
	}
	return client, nil
}

// Migrate applies River's own migrations. cmd/migrate runs it after the module
// migrations so the job tables exist before any worker starts.
func Migrate(ctx context.Context, pool *pgxpool.Pool, log *slog.Logger) error {
	migrator, err := rivermigrate.New[pgx.Tx](riverpgxv5.New(pool), nil)
	if err != nil {
		return fmt.Errorf("jobs: migrator: %w", err)
	}
	res, err := migrator.Migrate(ctx, rivermigrate.DirectionUp, nil)
	if err != nil {
		return fmt.Errorf("jobs: migrate: %w", err)
	}
	for _, v := range res.Versions {
		if log != nil {
			log.Info("river migration applied", "version", v.Version)
		}
	}
	return nil
}

// Validate checks that River's schema is applied and current. cmd/migrate
// status uses it so a missed River migration is visible.
func Validate(ctx context.Context, pool *pgxpool.Pool) error {
	migrator, err := rivermigrate.New[pgx.Tx](riverpgxv5.New(pool), nil)
	if err != nil {
		return fmt.Errorf("jobs: migrator: %w", err)
	}
	res, err := migrator.Validate(ctx, nil)
	if err != nil {
		return fmt.Errorf("jobs: validate: %w", err)
	}
	if !res.OK {
		return fmt.Errorf("jobs: river schema is not current: %v", res.Messages)
	}
	return nil
}
