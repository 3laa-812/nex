// Command worker runs background jobs: outbox relay, notifications, confidence
// recompute, review assignment, retention sweeps. Built on River (Postgres-
// backed queue). See backend design §15.
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/riverqueue/river"

	catalogjobs "github.com/3laa-812/nex/backend/internal/modules/catalog/adapters/jobs"
	catalogpg "github.com/3laa-812/nex/backend/internal/modules/catalog/adapters/postgres"
	evidencejobs "github.com/3laa-812/nex/backend/internal/modules/evidence/adapters/jobs"
	evidencepg "github.com/3laa-812/nex/backend/internal/modules/evidence/adapters/postgres"
	evidenceapp "github.com/3laa-812/nex/backend/internal/modules/evidence/app"
	missionjobs "github.com/3laa-812/nex/backend/internal/modules/mission/adapters/jobs"
	missionpg "github.com/3laa-812/nex/backend/internal/modules/mission/adapters/postgres"
	"github.com/3laa-812/nex/backend/internal/modules/mission/adapters/repofetch"
	missionapp "github.com/3laa-812/nex/backend/internal/modules/mission/app"
	simjobs "github.com/3laa-812/nex/backend/internal/modules/sim/adapters/jobs"
	simpg "github.com/3laa-812/nex/backend/internal/modules/sim/adapters/postgres"
	"github.com/3laa-812/nex/backend/internal/platform/clock"
	"github.com/3laa-812/nex/backend/internal/platform/config"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/events"
	"github.com/3laa-812/nex/backend/internal/platform/httpx"
	"github.com/3laa-812/nex/backend/internal/platform/ids"
	"github.com/3laa-812/nex/backend/internal/platform/jobs"
	"github.com/3laa-812/nex/backend/internal/platform/media"
	"github.com/3laa-812/nex/backend/internal/platform/obs"
	"github.com/3laa-812/nex/backend/internal/platform/outbox"
	"github.com/3laa-812/nex/backend/internal/platform/partitions"
	"github.com/3laa-812/nex/backend/internal/platform/retention"
	procrun "github.com/3laa-812/nex/backend/internal/platform/run"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "worker:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := obs.NewLogger(cfg.LogLevel, "worker")
	plog := log.With("module", "platform")

	tel, err := obs.New("worker")
	if err != nil {
		return err
	}
	defer func() {
		_ = tel.Shutdown(context.Background())
	}()

	pool, err := db.Open(context.Background(), db.Options{
		URL:              cfg.DatabaseURL,
		MaxConns:         cfg.DBMaxConns,
		StatementTimeout: 0, // workers set per-job timeouts
		LockTimeout:      cfg.DBLockTO,
		AppName:          "nex-worker",
		Tracer:           tel,
	})
	if err != nil {
		return err
	}
	defer pool.Close()
	tel.RegisterPool(pool)

	runner := db.NewRunner(pool)
	registry := events.NewRegistry()
	// Modules register their consumers here (identity, catalog, ... from M2 on).
	// A produced event with no consumer is reported at startup below.

	// Media processing and the pending-upload sweep need object storage. Without
	// an endpoint they stay unregistered, so a worker still starts for the
	// other queues.
	var store *media.Store
	if cfg.S3Endpoint != "" {
		store, err = media.NewStore(media.StoreConfig{
			Endpoint:   cfg.S3Endpoint,
			Region:     cfg.S3Region,
			Bucket:     cfg.S3Bucket,
			AccessKey:  cfg.S3AccessKey,
			SecretKey:  cfg.S3SecretKey,
			PresignTTL: cfg.S3PresignTTL,
		})
		if err != nil {
			return err
		}
	} else {
		plog.Warn("media: NEX_S3_ENDPOINT is empty, media processing and the sweep are disabled")
	}

	// The catalog jobs read the published snapshots and the roadmap review
	// dates; they need no cache and no other module.
	catalogStore := catalogpg.New()
	simStore := simpg.NewStore(pool)
	missionStore := missionpg.NewStore(pool)
	evidenceStore := evidencepg.NewStore(pool)
	evidenceSvc := evidenceapp.NewService(evidenceapp.Options{
		Tx:         runner,
		Repo:       evidenceStore,
		Confidence: evidenceStore,
		Clock:      clock.System{},
		IDs:        ids.V7{},
	})

	register := func(w *river.Workers) {
		river.AddWorker(w, catalogjobs.NewReviewExpiry(runner, catalogStore.Roadmaps, log.With("job", catalogjobs.ReviewExpiryKind)))
		river.AddWorker(w, catalogjobs.NewLinksCheck(runner, catalogStore.Roadmaps, nil, log.With("job", catalogjobs.LinksCheckKind)))
		river.AddWorker(w, simjobs.NewAbandonStale(simStore, 24*time.Hour, log.With("job", simjobs.AbandonStaleKind)))
		river.AddWorker(w, evidencejobs.NewConfidenceRebuildWorker(evidenceSvc))
		river.AddWorker(w, evidencejobs.NewConfidenceDecayWorker(evidenceStore, evidenceSvc.RecomputeConfidence, runner, log.With("job", evidencejobs.ConfidenceDecayKind)))
		if store != nil {
			// The repository snapshot lands in the same bucket as the uploads.
			snapshots := missionapp.NewService(missionStore, missionapp.Options{
				Tx:            runner,
				Snapshots:     missionStore,
				Archives:      repofetch.New(repofetch.Options{}),
				SnapshotStore: store,
			})
			river.AddWorker(w, missionjobs.NewSnapshotWorker(snapshots, log.With("job", missionjobs.SnapshotKind)))
		}
		river.AddWorker(w, partitions.NewEnsureWorker(pool, plog))
		river.AddWorker(w, retention.NewIdempotencyCleaner(pool, plog))
		river.AddWorker(w, retention.NewOutboxCleaner(pool, plog))
		river.AddWorker(w, retention.NewProcessedCleaner(pool, plog))
		if store != nil {
			repo := media.NewRepository(pool)
			proc := media.NewProcessor(repo, store, media.NewSniffVerifier(store), plog)
			if cfg.ClamAVAddr != "" {
				proc.WithScanner(media.NewClamAVScanner(store, cfg.ClamAVAddr))
			} else {
				plog.Warn("media: NEX_CLAMAV_ADDR is empty, upload scans are skipped")
			}
			river.AddWorker(w, proc)
			river.AddWorker(w, media.NewSweeper(repo, store, plog))
		}
	}

	client, err := jobs.NewClient(pool, registry, runner, log, jobs.Config{
		Queues: map[string]int{
			jobs.QueueCritical: cfg.QueueCritical,
			jobs.QueueDefault:  cfg.QueueDefault,
			jobs.QueueBulk:     cfg.QueueBulk,
		},
		Register: register,
	})
	if err != nil {
		return err
	}

	// The snapshot consumer turns submission.created into a snapshot job. It
	// needs object storage, so it registers only when the store exists.
	if store != nil {
		if err := missionjobs.Subscribe(registry, client); err != nil {
			return fmt.Errorf("worker: mission snapshot consumer: %w", err)
		}
	}

	// The confidence consumer recomputes the projection inline: it is a pure
	// function of the ledger, so no job is enqueued.
	if err := evidencejobs.Subscribe(registry, evidenceSvc); err != nil {
		return fmt.Errorf("worker: evidence confidence consumer: %w", err)
	}

	if err := jobs.AddPeriodic(client, periodicJobs(store != nil)); err != nil {
		return err
	}

	ready := &httpx.Readiness{}
	services := make([]procrun.Service, 0, cfg.OutboxRelays+2)

	// River works the consumer jobs; it stops when ctx is cancelled.
	services = append(services, client.Start)

	relayCfg := outbox.RelayConfig{Batch: cfg.OutboxBatch, PollInterval: cfg.OutboxPoll}
	dispatcher := jobs.NewDispatcher(client)
	for i := range cfg.OutboxRelays {
		relay := outbox.NewRelay(pool, registry, dispatcher, plog.With("relay", i), relayCfg)
		services = append(services, relay.Run)
	}

	r := chi.NewRouter()
	r.Get("/healthz", httpx.Healthz)
	r.Get("/readyz", httpx.Readyz(ready, map[string]httpx.Pinger{"postgres": pool}))
	r.Handle("/metrics", tel.Handler())
	services = append(services, func(ctx context.Context) error {
		return httpx.Serve(ctx, log, httpx.NewServer(cfg.OpsAddr, r), ready, cfg.ShutdownTimeout)
	})

	return procrun.Notify(log, ready, cfg.ShutdownTimeout, services...)
}

// periodicJobs is the documented schedule (docs/BE/06-events-and-jobs.md §8).
// The daily jobs run on a 24 h interval from the leader's start, not at a fixed
// hour: River's simple schedule has no wall-clock time, and a fixed hour would
// need a cron dependency that is not pinned.
func periodicJobs(withMedia bool) []*river.PeriodicJob {
	bulk := func() *river.InsertOpts {
		return &river.InsertOpts{Queue: jobs.QueueBulk}
	}
	out := []*river.PeriodicJob{
		river.NewPeriodicJob(river.PeriodicInterval(24*time.Hour), func() (river.JobArgs, *river.InsertOpts) {
			return partitions.EnsureArgs{}, bulk()
		}, &river.PeriodicJobOpts{ID: partitions.EnsureJobKind, RunOnStart: true}),
		river.NewPeriodicJob(river.PeriodicInterval(time.Hour), func() (river.JobArgs, *river.InsertOpts) {
			return retention.IdempotencyArgs{}, bulk()
		}, &river.PeriodicJobOpts{ID: retention.IdempotencyJobKind, RunOnStart: true}),
		river.NewPeriodicJob(river.PeriodicInterval(24*time.Hour), func() (river.JobArgs, *river.InsertOpts) {
			return retention.OutboxArgs{}, bulk()
		}, &river.PeriodicJobOpts{ID: retention.OutboxJobKind}),
		river.NewPeriodicJob(river.PeriodicInterval(24*time.Hour), func() (river.JobArgs, *river.InsertOpts) {
			return retention.ProcessedArgs{}, bulk()
		}, &river.PeriodicJobOpts{ID: retention.ProcessedJobKind}),
		river.NewPeriodicJob(river.PeriodicInterval(24*time.Hour), func() (river.JobArgs, *river.InsertOpts) {
			return catalogjobs.ReviewExpiryArgs{}, bulk()
		}, &river.PeriodicJobOpts{ID: catalogjobs.ReviewExpiryKind}),
		river.NewPeriodicJob(river.PeriodicInterval(7*24*time.Hour), func() (river.JobArgs, *river.InsertOpts) {
			return catalogjobs.LinksCheckArgs{}, bulk()
		}, &river.PeriodicJobOpts{ID: catalogjobs.LinksCheckKind}),
		river.NewPeriodicJob(river.PeriodicInterval(24*time.Hour), func() (river.JobArgs, *river.InsertOpts) {
			return simjobs.AbandonStaleArgs{}, bulk()
		}, &river.PeriodicJobOpts{ID: simjobs.AbandonStaleKind, RunOnStart: true}),
		// The nightly decay sweep (06-events-and-jobs §8). River's simple
		// schedule has no wall-clock time, so it runs on a 24 h interval
		// from the leader's start, like the other daily jobs.
		river.NewPeriodicJob(river.PeriodicInterval(24*time.Hour), func() (river.JobArgs, *river.InsertOpts) {
			return evidencejobs.ConfidenceDecayArgs{}, bulk()
		}, &river.PeriodicJobOpts{ID: evidencejobs.ConfidenceDecayKind}),
	}
	if withMedia {
		out = append(out, river.NewPeriodicJob(river.PeriodicInterval(time.Hour), func() (river.JobArgs, *river.InsertOpts) {
			return media.SweepArgs{}, bulk()
		}, &river.PeriodicJobOpts{ID: media.SweepJobKind}))
	}
	return out
}
