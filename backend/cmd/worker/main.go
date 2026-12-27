// Command worker runs background jobs: outbox relay, notifications, confidence
// recompute, review assignment, retention sweeps. Built on River (Postgres-
// backed queue). See backend design §15.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http/pprof"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/riverqueue/river"

	adminjobs "github.com/3laa-812/nex/backend/internal/modules/admin/adapters/jobs"
	adminpg "github.com/3laa-812/nex/backend/internal/modules/admin/adapters/postgres"
	catalogjobs "github.com/3laa-812/nex/backend/internal/modules/catalog/adapters/jobs"
	catalogpg "github.com/3laa-812/nex/backend/internal/modules/catalog/adapters/postgres"
	catalogapp "github.com/3laa-812/nex/backend/internal/modules/catalog/app"
	catalogdomain "github.com/3laa-812/nex/backend/internal/modules/catalog/domain"
	evidencejobs "github.com/3laa-812/nex/backend/internal/modules/evidence/adapters/jobs"
	evidencepg "github.com/3laa-812/nex/backend/internal/modules/evidence/adapters/postgres"
	evidenceapp "github.com/3laa-812/nex/backend/internal/modules/evidence/app"
	identityjobs "github.com/3laa-812/nex/backend/internal/modules/identity/adapters/jobs"
	identitypg "github.com/3laa-812/nex/backend/internal/modules/identity/adapters/postgres"
	identityapp "github.com/3laa-812/nex/backend/internal/modules/identity/app"
	learningjobs "github.com/3laa-812/nex/backend/internal/modules/learning/adapters/jobs"
	learningpg "github.com/3laa-812/nex/backend/internal/modules/learning/adapters/postgres"
	learningapp "github.com/3laa-812/nex/backend/internal/modules/learning/app"
	learningdomain "github.com/3laa-812/nex/backend/internal/modules/learning/domain"
	mentoringjobs "github.com/3laa-812/nex/backend/internal/modules/mentoring/adapters/jobs"
	mentoringpg "github.com/3laa-812/nex/backend/internal/modules/mentoring/adapters/postgres"
	missionjobs "github.com/3laa-812/nex/backend/internal/modules/mission/adapters/jobs"
	missionpg "github.com/3laa-812/nex/backend/internal/modules/mission/adapters/postgres"
	"github.com/3laa-812/nex/backend/internal/modules/mission/adapters/repofetch"
	missionapp "github.com/3laa-812/nex/backend/internal/modules/mission/app"
	missiondomain "github.com/3laa-812/nex/backend/internal/modules/mission/domain"
	notifychannels "github.com/3laa-812/nex/backend/internal/modules/notify/adapters/channels"
	notifyjobs "github.com/3laa-812/nex/backend/internal/modules/notify/adapters/jobs"
	notifypg "github.com/3laa-812/nex/backend/internal/modules/notify/adapters/postgres"
	notifyapp "github.com/3laa-812/nex/backend/internal/modules/notify/app"
	roomsjobs "github.com/3laa-812/nex/backend/internal/modules/rooms/adapters/jobs"
	roomspg "github.com/3laa-812/nex/backend/internal/modules/rooms/adapters/postgres"
	roomsrealtime "github.com/3laa-812/nex/backend/internal/modules/rooms/adapters/realtime"
	roomsapp "github.com/3laa-812/nex/backend/internal/modules/rooms/app"
	searchjobs "github.com/3laa-812/nex/backend/internal/modules/search/adapters/jobs"
	searchpg "github.com/3laa-812/nex/backend/internal/modules/search/adapters/postgres"
	searchapp "github.com/3laa-812/nex/backend/internal/modules/search/app"
	searchdomain "github.com/3laa-812/nex/backend/internal/modules/search/domain"
	simjobs "github.com/3laa-812/nex/backend/internal/modules/sim/adapters/jobs"
	simpg "github.com/3laa-812/nex/backend/internal/modules/sim/adapters/postgres"
	verifyjobs "github.com/3laa-812/nex/backend/internal/modules/verify/adapters/jobs"
	verifypg "github.com/3laa-812/nex/backend/internal/modules/verify/adapters/postgres"
	verifyapp "github.com/3laa-812/nex/backend/internal/modules/verify/app"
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
	"github.com/3laa-812/nex/backend/internal/platform/wsgateway"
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
	tel.RegisterOutbox(pool)
	tel.RegisterRiver(pool)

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
	if cfg.IsDeployed() && store != nil && cfg.ClamAVAddr == "" {
		return fmt.Errorf("worker: NEX_CLAMAV_ADDR is required in staging and production when media is enabled")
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
		Peers:      evidenceStore,
		Confidence: evidenceStore,
		Clock:      clock.System{},
		IDs:        ids.V7{},
	})

	// The learning consumers turn confidence updates into local skill state
	// and rebuild gap report projections from the catalog role requirements.
	catalogSvc := catalogapp.New(catalogapp.Deps{
		Tx:       runner,
		Tracks:   catalogStore.Tracks,
		Skills:   catalogStore.Skills,
		Roles:    catalogStore.Roles,
		Roadmaps: catalogStore.Roadmaps,
	})
	learningStore := learningpg.New()
	learningSvc := learningapp.New(learningapp.Deps{
		Tx:         runner,
		Store:      learningStore.Progress,
		Clock:      clock.System{},
		Roadmaps:   workerRoadmapReader{svc: catalogSvc},
		Roles:      workerRoleReader{svc: catalogSvc},
		RoleLister: workerRoleLister{svc: catalogSvc},
	})

	// The verify consumer assigns a reviewer to every new submission; the
	// mission directory port reads submission facts through the mission app.
	missionSvc := missionapp.NewService(missionStore, missionapp.Options{Submissions: missionStore})
	verifyStore := verifypg.NewStore(pool)
	verifySvc := verifyapp.New(verifyapp.Deps{
		Tx:      runner,
		Store:   verifyStore,
		Events:  verifypg.NewEventAppender(),
		Mission: workerVerifyMissionDirectory{svc: missionSvc},
		Peers:   workerVerifyPeerDirectory{svc: evidenceSvc},
		Clock:   clock.System{},
		IDs:     ids.V7{},
	})

	mentoringStore := mentoringpg.NewStore(pool)
	mentoringJobs := workerMentoringJobs{store: mentoringStore}

	roomsStore := roomspg.NewStore(pool)
	rdb, err := newWorkerRedis(cfg, log)
	if err != nil {
		return err
	}
	if rdb != nil {
		defer func() { _ = rdb.Close() }()
	}
	var roomsRealtime roomsapp.TimerPublisher
	if rdb != nil {
		roomsRealtime = roomsrealtime.New(wsgateway.NewRedisBus(rdb))
	}
	roomsSvc := roomsapp.NewService(roomsapp.Deps{
		Tx: runner, Repo: roomsStore, Events: roomspg.NewEventAppender(), Realtime: roomsRealtime,
	})

	idStore := identitypg.New()
	adminStore := adminpg.New()
	searchStore := searchpg.New(pool)
	searchSvc := searchapp.New(searchStore)
	searchMentorSrc := workerSearchMentorSource{runner: runner, store: idStore}
	searchRoadmapSrc := workerSearchRoadmapSource{svc: catalogSvc}

	// Notify: inbox consumer and best-effort delivery channels.
	notifyStore := notifypg.New(pool)
	idDirectory := identityapp.NewDirectory(runner, idStore.Users, idStore.Roles, idStore.Profiles)
	idSvc, err := identityapp.New(identityapp.Deps{
		Tx:          runner,
		Users:       idStore.Users,
		Roles:       idStore.Roles,
		Tokens:      idStore.Tokens,
		Profiles:    idStore.Profiles,
		Apps:        idStore.Applications,
		Credentials: idStore.Credentials,
		Events:      identitypg.NewEventAppender(),
		Signer:      workerIdentitySigner{},
		Provider:    workerIdentityProvider{},
		Audit:       identitypg.NewAuditor(),
		Clock:       clock.System{},
		IDs:         ids.V7{},
		Config:      identityapp.Config{AppURL: cfg.AppURL},
		Log:         log.With("module", "identity"),
	})
	if err != nil {
		return fmt.Errorf("worker: identity service: %w", err)
	}
	idSvc.SetExportStore(idStore.Exports)
	idSvc.SetExports([]identityapp.ExportProvider{
		workerLearningExportProvider{store: learningStore},
		workerEvidenceExportProvider{store: evidenceStore},
		workerMentoringExportProvider{store: mentoringStore},
		workerSimExportProvider{store: simStore},
		workerNotifyExportProvider{store: notifyStore},
	})
	notifySvc := notifyapp.New(notifyapp.Deps{
		Tx: txRunnerOrDefault(runner), Store: notifyStore,
		Directory: workerNotifyDirectory{dir: idDirectory},
		Clock:     clock.System{}.Now, IDs: ids.V7{}.New,
		Config: notifyapp.Config{AppURL: cfg.AppURL},
		Log:    log.With("module", "notify"),
	})
	// Configure delivery channels once, based on available config.
	var wsPub notifyapp.NotificationPublisher
	var sock notifyapp.SocketChecker
	if rdb != nil {
		wsPub = notifychannels.NewWSPublisher(wsgateway.NewRedisBus(rdb))
		sock = notifychannels.NewRedisSocketChecker(rdb)
	}
	var push notifyapp.PushSender
	if cfg.NotifyVAPIDPublicKey != "" && cfg.NotifyVAPIDPrivateKey != "" {
		push = notifychannels.NewWebPush(cfg.NotifyVAPIDPublicKey, cfg.NotifyVAPIDPrivateKey, cfg.NotifyVAPIDSubject, nil)
	}
	var email notifyapp.EmailSender
	switch {
	case cfg.NotifyBrevoAPIKey != "" && cfg.NotifySMTPFrom != "":
		email = notifychannels.NewBrevo(cfg.NotifyBrevoAPIKey, cfg.NotifySMTPFrom, cfg.AppURL)
	case cfg.NotifySMTPAddr != "" && cfg.NotifySMTPFrom != "":
		email = notifychannels.NewSMTP(cfg.NotifySMTPAddr, cfg.NotifySMTPFrom, cfg.NotifySMTPUsername, cfg.NotifySMTPPassword, cfg.AppURL)
	}
	notifySvc.SetDeliveryChannels(wsPub, sock, push, email)

	register := func(w *river.Workers) {
		river.AddWorker(w, catalogjobs.NewReviewExpiry(runner, catalogStore.Roadmaps, log.With("job", catalogjobs.ReviewExpiryKind)))
		river.AddWorker(w, catalogjobs.NewLinksCheck(runner, catalogStore.Roadmaps, nil, log.With("job", catalogjobs.LinksCheckKind)))
		river.AddWorker(w, simjobs.NewAbandonStale(simStore, 7*24*time.Hour, log.With("job", simjobs.AbandonStaleKind)))
		river.AddWorker(w, learningjobs.NewStreakRolloverWorker(learningSvc, log.With("job", learningjobs.StreakRolloverKind)))
		river.AddWorker(w, evidencejobs.NewConfidenceRebuildWorker(evidenceSvc))
		river.AddWorker(w, evidencejobs.NewConfidenceDecayWorker(evidenceStore, evidenceSvc.RecomputeConfidence, runner, log.With("job", evidencejobs.ConfidenceDecayKind)))
		river.AddWorker(w, identityjobs.NewPurgeWorker(runner, idStore.Users, identitypg.NewEventAppender(), log.With("job", identityjobs.PurgeKind)))
		river.AddWorker(w, identityjobs.NewExportWorker(idSvc))
		river.AddWorker(w, verifyjobs.NewSweepWorker(verifySvc, log.With("job", verifyjobs.SweepKind)))
		river.AddWorker(w, verifyjobs.NewCapacityRolloverWorker(verifySvc, log.With("job", verifyjobs.CapacityRolloverKind)))
		river.AddWorker(w, mentoringjobs.NewFlipExpiredHoldsWorker(mentoringJobs, log.With("job", mentoringjobs.FlipExpiredHoldsKind)))
		river.AddWorker(w, mentoringjobs.NewSweepNoShowWorker(mentoringJobs, 15*time.Minute, log.With("job", mentoringjobs.SweepNoShowKind)))
		river.AddWorker(w, roomsjobs.NewAutoEndWorker(roomsSvc, log.With("job", roomsjobs.AutoEndKind)))
		river.AddWorker(w, roomsjobs.NewRemindersWorker(roomsSvc, log.With("job", roomsjobs.RemindersKind)))
		river.AddWorker(w, roomsjobs.NewReconcileCountersWorker(roomsSvc, log.With("job", roomsjobs.CounterReconcileKind)))
		river.AddWorker(w, notifyjobs.NewDeliverWorker(notifySvc, log.With("job", notifyjobs.DeliverKind)))
		river.AddWorker(w, notifyjobs.NewWeeklyDigestWorker(workerDigestRunner{
			tx:        runner,
			store:     notifyStore,
			directory: idDirectory,
			email:     email,
			appURL:    cfg.AppURL,
			log:       log.With("job", notifyjobs.WeeklyDigestKind),
		}, log.With("job", notifyjobs.WeeklyDigestKind)))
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
			proc.WithScanRequired(cfg.IsDeployed())
			proc.WithImageProcessor(media.NewImageProcessor(repo, store))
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

	notifySvc.SetEnqueuer(notifyjobs.NewEnqueuer(client))
	if err := notifyjobs.Subscribe(registry, notifySvc); err != nil {
		return fmt.Errorf("worker: notify inbox consumer: %w", err)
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

	if err := learningjobs.Subscribe(registry, learningSvc); err != nil {
		return fmt.Errorf("worker: learning consumers: %w", err)
	}

	searchRoomSrc := workerSearchRoomSource{runner: runner, store: roomsStore}
	searchMissionSrc := workerSearchMissionSource{svc: missionSvc}
	if err := searchjobs.Subscribe(registry, searchSvc, searchMentorSrc, searchRoadmapSrc, searchRoomSrc, searchMissionSrc); err != nil {
		return fmt.Errorf("worker: search consumers: %w", err)
	}

	// Publish mission.published events so search indexes mission docs.
	go func() {
		appender := outbox.NewAppender()
		cursor := ""
		for {
			page, err := missionSvc.ListMissions(context.Background(), nil, nil, cursor, 100)
			if err != nil {
				log.Warn("worker: mission publish list failed", "err", err)
				return
			}
			err = runner.Run(context.Background(), func(ctx context.Context, tx db.Tx) error {
				for _, m := range page.Items {
					var exists bool
					if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM platform.outbox WHERE type = 'mission.published' AND aggregate_id = $1)`, m.ID).Scan(&exists); err != nil {
						return err
					}
					if exists {
						continue
					}
					data, _ := json.Marshal(map[string]any{"missionId": m.ID})
					ev := events.Event{
						ID:          uuid.New(),
						Type:        "mission.published",
						Version:     1,
						OccurredAt:  time.Now().UTC(),
						Aggregate:   "mission",
						AggregateID: m.ID,
						AggVersion:  1,
						Data:        data,
					}
					if err := appender.Append(ctx, tx, ev); err != nil {
						return err
					}
				}
				return nil
			})
			if err != nil {
				log.Warn("worker: mission publish failed", "err", err)
				return
			}
			if page.NextCursor == nil {
				return
			}
			cursor = *page.NextCursor
		}
	}()

	if err := verifyjobs.Subscribe(registry, verifySvc); err != nil {
		return fmt.Errorf("worker: verify assignment consumer: %w", err)
	}

	// Each module erases its own data from user.purge. The handlers run in the
	// same transaction that marks the event processed and are idempotent.
	purgeSubscribers := []struct {
		name string
		err  error
	}{
		{"catalog", catalogjobs.SubscribePurge(registry, catalogStore)},
		{"learning", learningjobs.SubscribePurge(registry, learningStore)},
		{"sim", simjobs.SubscribePurge(registry, simStore)},
		{"mission", missionjobs.SubscribePurge(registry, missionStore)},
		{"verify", verifyjobs.SubscribePurge(registry, verifyStore)},
		{"evidence", evidencejobs.SubscribePurge(registry, evidenceStore)},
		{"mentoring", mentoringjobs.SubscribePurge(registry, mentoringStore)},
		{"rooms", roomsjobs.SubscribePurge(registry, roomsStore)},
		{"notify", notifyjobs.SubscribePurge(registry, notifyStore)},
		{"search", searchjobs.SubscribePurge(registry)},
		{"admin", adminjobs.SubscribePurge(registry, adminStore)},
	}
	if store != nil {
		purgeSubscribers = append(purgeSubscribers, struct {
			name string
			err  error
		}{"media", media.SubscribePurge(registry, media.NewRepository(pool), store, plog)})
	}
	for _, sub := range purgeSubscribers {
		if sub.err != nil {
			return fmt.Errorf("worker: %s purge consumer: %w", sub.name, sub.err)
		}
	}

	requiredProducedEvents := []string{
		"mentor.approved", "profile.updated", "user.purge",
		"booking.confirmed", "booking.cancelled", "action_item.created", "action_item.completed",
		"room.created", "room.session.ended",
		"evidence.added", "skill_confidence.updated", "submission.created", "review.assigned",
		"verification.completed", "mission.published", "roadmap.published",
	}
	if missing := registry.Missing(requiredProducedEvents); len(missing) > 0 {
		return fmt.Errorf("worker: required produced events have no consumer: %v", missing)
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
	readyDeps := map[string]httpx.Pinger{"postgres": pool}
	if rdb != nil {
		readyDeps["redis"] = workerRedisPinger{client: rdb}
	}
	r.Get("/healthz", httpx.Healthz)
	r.Get("/readyz", httpx.Readyz(ready, readyDeps))
	r.Handle("/metrics", tel.Handler())
	r.HandleFunc("/debug/pprof/", pprof.Index)
	r.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	r.HandleFunc("/debug/pprof/profile", pprof.Profile)
	r.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	r.HandleFunc("/debug/pprof/trace", pprof.Trace)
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
		// identity.purge.accounts emits user.purge for deleted accounts past the
		// 30-day grace period so each module erases its data.
		river.NewPeriodicJob(river.PeriodicInterval(24*time.Hour), func() (river.JobArgs, *river.InsertOpts) {
			return identityjobs.PurgeArgs{}, bulk()
		}, &river.PeriodicJobOpts{ID: identityjobs.PurgeKind}),
		// verify.assign.sweep retries unassigned submissions and expires
		// overdue assignments every 5 minutes.
		river.NewPeriodicJob(river.PeriodicInterval(5*time.Minute), func() (river.JobArgs, *river.InsertOpts) {
			return verifyjobs.SweepArgs{}, &river.InsertOpts{Queue: jobs.QueueDefault}
		}, &river.PeriodicJobOpts{ID: verifyjobs.SweepKind, RunOnStart: true}),
		// verify.capacity.rollover creates the weekly capacity rows. River's
		// simple schedule has no wall-clock time, so it runs weekly from the
		// leader's start (and on start to fill the current week).
		river.NewPeriodicJob(river.PeriodicInterval(7*24*time.Hour), func() (river.JobArgs, *river.InsertOpts) {
			return verifyjobs.CapacityRolloverArgs{}, bulk()
		}, &river.PeriodicJobOpts{ID: verifyjobs.CapacityRolloverKind, RunOnStart: true}),
		// mentoring.holds.expiry flips expired held bookings.
		river.NewPeriodicJob(river.PeriodicInterval(5*time.Minute), func() (river.JobArgs, *river.InsertOpts) {
			return mentoringjobs.FlipExpiredHoldsArgs{}, &river.InsertOpts{Queue: jobs.QueueDefault}
		}, &river.PeriodicJobOpts{ID: mentoringjobs.FlipExpiredHoldsKind, RunOnStart: true}),
		// mentoring.noshow.sweep marks no-shows past the grace window.
		river.NewPeriodicJob(river.PeriodicInterval(5*time.Minute), func() (river.JobArgs, *river.InsertOpts) {
			return mentoringjobs.SweepNoShowArgs{}, &river.InsertOpts{Queue: jobs.QueueDefault}
		}, &river.PeriodicJobOpts{ID: mentoringjobs.SweepNoShowKind, RunOnStart: true}),
		// rooms.sessions.autoend ends running sessions past their duration.
		river.NewPeriodicJob(river.PeriodicInterval(time.Minute), func() (river.JobArgs, *river.InsertOpts) {
			return roomsjobs.AutoEndArgs{}, &river.InsertOpts{Queue: jobs.QueueDefault}
		}, &river.PeriodicJobOpts{ID: roomsjobs.AutoEndKind, RunOnStart: true}),
		// rooms.sessions.reminders claims sessions starting within 10 minutes.
		river.NewPeriodicJob(river.PeriodicInterval(time.Minute), func() (river.JobArgs, *river.InsertOpts) {
			return roomsjobs.RemindersArgs{}, &river.InsertOpts{Queue: jobs.QueueDefault}
		}, &river.PeriodicJobOpts{ID: roomsjobs.RemindersKind, RunOnStart: true}),
		// rooms.counter.reconcile repairs member_count drift nightly.
		river.NewPeriodicJob(river.PeriodicInterval(24*time.Hour), func() (river.JobArgs, *river.InsertOpts) {
			return roomsjobs.ReconcileCountersArgs{}, bulk()
		}, &river.PeriodicJobOpts{ID: roomsjobs.CounterReconcileKind, RunOnStart: true}),
		// notify.digest.weekly runs the MVP Weekly Digest sweep (D-09).
		river.NewPeriodicJob(river.PeriodicInterval(7*24*time.Hour), func() (river.JobArgs, *river.InsertOpts) {
			return notifyjobs.WeeklyDigestArgs{}, bulk()
		}, &river.PeriodicJobOpts{ID: notifyjobs.WeeklyDigestKind}),
	}
	if withMedia {
		out = append(out, river.NewPeriodicJob(river.PeriodicInterval(time.Hour), func() (river.JobArgs, *river.InsertOpts) {
			return media.SweepArgs{}, bulk()
		}, &river.PeriodicJobOpts{ID: media.SweepJobKind}))
	}
	return out
}

// txRunnerOrDefault keeps the notify wiring concise: the worker always has a
// real runner.
func txRunnerOrDefault(r db.TxRunner) db.TxRunner { return r }

// workerSearchMentorSource resolves mentor document facts from identity.
type workerSearchMentorSource struct {
	runner db.TxRunner
	store  *identitypg.Store
}

func (s workerSearchMentorSource) MentorDoc(ctx context.Context, mentorID uuid.UUID) (searchdomain.MentorDoc, error) {
	var doc searchdomain.MentorDoc
	err := s.runner.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		u, err := s.store.Users.GetByID(ctx, tx, mentorID)
		if err != nil {
			return err
		}
		p, err := s.store.Profiles.GetMentor(ctx, tx, mentorID)
		if err != nil {
			return err
		}
		doc.MentorID = mentorID
		doc.Name = u.DisplayName
		doc.NameNorm = u.DisplayName
		doc.HeadlineNorm = p.Headline
		doc.TopicsNorm = strings.Join(p.Topics, " ")
		doc.Kind = string(p.Kind)
		if p.Level != nil {
			lvl := string(*p.Level)
			doc.Level = &lvl
		}
		doc.TrackIDs = p.TrackIDs
		doc.Languages = p.Languages
		doc.VerificationLevel = string(p.VerificationLevel)
		doc.Status = string(p.Status)
		doc.DocVersion = p.Version
		return nil
	})
	return doc, err
}

// workerSearchRoadmapSource resolves roadmap document facts from catalog.
type workerSearchRoadmapSource struct {
	svc *catalogapp.Service
}

func (s workerSearchRoadmapSource) RoadmapDoc(ctx context.Context, roadmapID uuid.UUID, version int) (searchdomain.RoadmapDoc, error) {
	rm, err := s.svc.Roadmap(ctx, roadmapID)
	if err != nil {
		return searchdomain.RoadmapDoc{}, err
	}
	title := rm.Title.Fallback(catalogdomain.LocaleAR)
	summary := rm.Summary.Fallback(catalogdomain.LocaleAR)
	if title == "" {
		title = rm.Title.Fallback(catalogdomain.LocaleEN)
	}
	if summary == "" {
		summary = rm.Summary.Fallback(catalogdomain.LocaleEN)
	}
	v := rm.Version
	if version > 0 {
		v = version
	}
	return searchdomain.RoadmapDoc{
		RoadmapID:   roadmapID,
		TitleNorm:   title,
		SummaryNorm: summary,
		TrackID:     rm.TrackID,
		Status:      string(catalogdomain.RoadmapPublished),
		DocVersion:  v,
	}, nil
}

// workerSearchRoomSource resolves room document facts from rooms.
type workerSearchRoomSource struct {
	runner db.TxRunner
	store  *roomspg.Store
}

func (s workerSearchRoomSource) RoomDoc(ctx context.Context, roomID uuid.UUID) (searchdomain.RoomDoc, error) {
	var doc searchdomain.RoomDoc
	err := s.runner.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		rm, err := s.store.GetRoom(ctx, tx, roomID)
		if err != nil {
			return err
		}
		doc.RoomID = roomID
		doc.TitleNorm = rm.Title
		doc.SubjectNorm = string(rm.Subject)
		doc.Status = string(rm.Status)
		doc.DocVersion = rm.Version
		if doc.DocVersion == 0 {
			doc.DocVersion = 1
		}
		return nil
	})
	return doc, err
}

// workerSearchMissionSource resolves mission document facts from mission.
type workerSearchMissionSource struct {
	svc *missionapp.Service
}

func (s workerSearchMissionSource) MissionDoc(ctx context.Context, missionID uuid.UUID) (searchdomain.MissionDoc, error) {
	m, err := s.svc.GetMission(ctx, missionID)
	if err != nil {
		return searchdomain.MissionDoc{}, err
	}
	title := missionLocalized(m.Title, "ar")
	brief := missionLocalized(m.Brief, "ar")
	if title == "" {
		title = missionLocalized(m.Title, "en")
	}
	if brief == "" {
		brief = missionLocalized(m.Brief, "en")
	}
	return searchdomain.MissionDoc{
		MissionID:  missionID,
		TitleNorm:  title,
		BriefNorm:  brief,
		TrackID:    m.TrackID,
		Status:     "published",
		DocVersion: 1,
	}, nil
}

func missionLocalized(t missiondomain.LocalizedText, locale string) string {
	if v, ok := t[locale]; ok {
		return v
	}
	return ""
}

// workerNotifyDirectory adapts identity's directory to notify's port.
type workerNotifyDirectory struct{ dir *identityapp.DirectoryService }

func (d workerNotifyDirectory) Email(ctx context.Context, userID uuid.UUID) (string, error) {
	u, err := d.dir.Get(ctx, userID)
	return u.Email, err
}

func (d workerNotifyDirectory) Timezone(ctx context.Context, userID uuid.UUID) (string, error) {
	u, err := d.dir.Get(ctx, userID)
	return u.Timezone, err
}

// workerMentoringJobs runs the scheduled mentoring jobs straight from the
// store; the worker needs no meeting, discovery or mentor-directory ports.
type workerMentoringJobs struct{ store *mentoringpg.Store }

func (j workerMentoringJobs) FlipExpiredHolds(ctx context.Context) error {
	return j.store.FlipExpiredHolds(ctx, nil)
}

func (j workerMentoringJobs) SweepNoShow(ctx context.Context, cutoff time.Time) error {
	return j.store.SweepNoShow(ctx, cutoff)
}

// workerVerifyPeerDirectory adapts verify's peer eligibility port to the
// evidence ledger read.
type workerVerifyPeerDirectory struct{ svc *evidenceapp.Service }

func (r workerVerifyPeerDirectory) EligiblePeers(ctx context.Context, tx db.Tx, skillIDs []uuid.UUID, limit int) ([]uuid.UUID, error) {
	return r.svc.EligiblePeers(ctx, tx, skillIDs, limit)
}

// workerVerifyMissionDirectory adapts the mission service to verify's
// directory port for the assignment consumer and sweep.
type workerVerifyMissionDirectory struct{ svc *missionapp.Service }

func (d workerVerifyMissionDirectory) TeamMembers(ctx context.Context, tx db.Tx, teamID uuid.UUID) ([]uuid.UUID, error) {
	return d.svc.TeamMemberIDs(ctx, tx, teamID)
}

func (d workerVerifyMissionDirectory) PreviousSubmissionIDs(ctx context.Context, tx db.Tx, missionID, studentID, excludeID uuid.UUID) ([]uuid.UUID, error) {
	return d.svc.PreviousSubmissionIDs(ctx, tx, missionID, studentID, excludeID)
}

func (d workerVerifyMissionDirectory) AwaitingReview(ctx context.Context, tx db.Tx, limit int) ([]verifyapp.SubmissionInfo, error) {
	items, err := d.svc.AwaitingReview(ctx, tx, limit)
	if err != nil {
		return nil, err
	}
	out := make([]verifyapp.SubmissionInfo, 0, len(items))
	for _, it := range items {
		out = append(out, toVerifyInfo(it))
	}
	return out, nil
}

func (d workerVerifyMissionDirectory) MarkInReview(ctx context.Context, tx db.Tx, id uuid.UUID) (bool, error) {
	return d.svc.MarkInReview(ctx, tx, id)
}

func (d workerVerifyMissionDirectory) ResetToSubmitted(ctx context.Context, tx db.Tx, id uuid.UUID) (bool, error) {
	return d.svc.ResetToSubmitted(ctx, tx, id)
}

func toVerifyInfo(info missiondomain.SubmissionInfo) verifyapp.SubmissionInfo {
	return verifyapp.SubmissionInfo{
		ID:        info.ID,
		MissionID: info.MissionID,
		StudentID: info.StudentID,
		TeamID:    info.TeamID,
		Attempt:   info.Attempt,
		SkillIDs:  info.SkillIDs,
	}
}

// workerRoadmapReader adapts catalog published snapshots to learning's port.
type workerRoadmapReader struct{ svc *catalogapp.Service }

func (r workerRoadmapReader) TopicSkillIDs(ctx context.Context, roadmapID, topicID uuid.UUID) ([]uuid.UUID, error) {
	snap, err := r.svc.Roadmap(ctx, roadmapID)
	if err != nil {
		return nil, err
	}
	for _, st := range snap.Stages {
		for _, t := range st.Topics {
			if t.ID == topicID {
				return t.SkillIDs, nil
			}
		}
	}
	return nil, nil
}

func (r workerRoadmapReader) PublishedVersion(ctx context.Context, roadmapID uuid.UUID) (int, error) {
	snap, err := r.svc.Roadmap(ctx, roadmapID)
	if err != nil {
		return 0, err
	}
	return snap.Version, nil
}

// workerRoleReader reads one role's required skills for gap reports.
type workerRoleReader struct{ svc *catalogapp.Service }

func (r workerRoleReader) RequiredSkills(ctx context.Context, roleID uuid.UUID) ([]learningdomain.RoleSkillRequirement, error) {
	role, err := r.svc.JobRole(ctx, roleID)
	if err != nil {
		return nil, err
	}
	out := make([]learningdomain.RoleSkillRequirement, 0, len(role.Skills))
	for _, rs := range role.Skills {
		out = append(out, learningdomain.RoleSkillRequirement{SkillID: rs.SkillID, RequiredLevel: rs.RequiredLevel})
	}
	return out, nil
}

// workerRoleLister lists every role for the learning.gap consumer.
type workerRoleLister struct{ svc *catalogapp.Service }

func (l workerRoleLister) AllRequirements(ctx context.Context) ([]learningdomain.RoleRequirements, error) {
	var out []learningdomain.RoleRequirements
	cursor := ""
	for {
		page, err := l.svc.JobRoles(ctx, catalogapp.PageQuery{Cursor: cursor, Limit: 100})
		if err != nil {
			return nil, err
		}
		for _, role := range page.Items {
			reqs := make([]learningdomain.RoleSkillRequirement, 0, len(role.Skills))
			for _, rs := range role.Skills {
				reqs = append(reqs, learningdomain.RoleSkillRequirement{SkillID: rs.SkillID, RequiredLevel: rs.RequiredLevel})
			}
			out = append(out, learningdomain.RoleRequirements{RoleID: role.ID, Skills: reqs})
		}
		if page.NextCursor == nil {
			return out, nil
		}
		cursor = *page.NextCursor
	}
}

type workerRedisPinger struct{ client *redis.Client }

func (p workerRedisPinger) Ping(ctx context.Context) error { return p.client.Ping(ctx).Err() }

// newWorkerRedis returns a Redis client for timer broadcasts and realtime
// delivery. In staging and production a bad URL or unreachable Redis fails fast
// at startup (D-15).
func newWorkerRedis(cfg config.Config, log *slog.Logger) (*redis.Client, error) {
	opts, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		if cfg.IsDeployed() {
			return nil, fmt.Errorf("worker: invalid NEX_REDIS_URL: %w", err)
		}
		log.Warn("worker: bad redis url, timer broadcasts disabled", "err", err)
		return nil, nil
	}
	client := redis.NewClient(opts)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		if cfg.IsDeployed() {
			return nil, fmt.Errorf("worker: redis is unreachable: %w", err)
		}
		log.Warn("worker: redis not reachable, timer broadcasts disabled", "err", err)
		return nil, nil
	}
	return client, nil
}
