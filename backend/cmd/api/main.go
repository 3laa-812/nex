// Command api serves the public REST API (/v1). See docs/AGENT_BACKEND_PROMPT.md.
package main

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/pprof"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/redis/go-redis/v9"

	adminhttp "github.com/3laa-812/nex/backend/internal/modules/admin/adapters/http"
	adminpg "github.com/3laa-812/nex/backend/internal/modules/admin/adapters/postgres"
	adminapp "github.com/3laa-812/nex/backend/internal/modules/admin/app"
	cataloghttp "github.com/3laa-812/nex/backend/internal/modules/catalog/adapters/http"
	catalogpg "github.com/3laa-812/nex/backend/internal/modules/catalog/adapters/postgres"
	catalogapp "github.com/3laa-812/nex/backend/internal/modules/catalog/app"
	catalogdomain "github.com/3laa-812/nex/backend/internal/modules/catalog/domain"
	evidencehttp "github.com/3laa-812/nex/backend/internal/modules/evidence/adapters/http"
	evidencepg "github.com/3laa-812/nex/backend/internal/modules/evidence/adapters/postgres"
	evidenceapp "github.com/3laa-812/nex/backend/internal/modules/evidence/app"
	evidencedomain "github.com/3laa-812/nex/backend/internal/modules/evidence/domain"
	identityhttp "github.com/3laa-812/nex/backend/internal/modules/identity/adapters/http"
	identityjobs "github.com/3laa-812/nex/backend/internal/modules/identity/adapters/jobs"
	identitymailer "github.com/3laa-812/nex/backend/internal/modules/identity/adapters/mailer"
	identitypg "github.com/3laa-812/nex/backend/internal/modules/identity/adapters/postgres"
	identityprovider "github.com/3laa-812/nex/backend/internal/modules/identity/adapters/provider"
	identityapp "github.com/3laa-812/nex/backend/internal/modules/identity/app"
	identitydomain "github.com/3laa-812/nex/backend/internal/modules/identity/domain"
	learninghttp "github.com/3laa-812/nex/backend/internal/modules/learning/adapters/http"
	learningpg "github.com/3laa-812/nex/backend/internal/modules/learning/adapters/postgres"
	learningapp "github.com/3laa-812/nex/backend/internal/modules/learning/app"
	learningdomain "github.com/3laa-812/nex/backend/internal/modules/learning/domain"
	mentoringhttp "github.com/3laa-812/nex/backend/internal/modules/mentoring/adapters/http"
	mentoringmeeting "github.com/3laa-812/nex/backend/internal/modules/mentoring/adapters/meeting"
	mentoringpg "github.com/3laa-812/nex/backend/internal/modules/mentoring/adapters/postgres"
	mentoringapp "github.com/3laa-812/nex/backend/internal/modules/mentoring/app"
	mentoringdomain "github.com/3laa-812/nex/backend/internal/modules/mentoring/domain"
	missionhttp "github.com/3laa-812/nex/backend/internal/modules/mission/adapters/http"
	missionpg "github.com/3laa-812/nex/backend/internal/modules/mission/adapters/postgres"
	missionapp "github.com/3laa-812/nex/backend/internal/modules/mission/app"
	missiondomain "github.com/3laa-812/nex/backend/internal/modules/mission/domain"
	notifyhttp "github.com/3laa-812/nex/backend/internal/modules/notify/adapters/http"
	notifypg "github.com/3laa-812/nex/backend/internal/modules/notify/adapters/postgres"
	notifyapp "github.com/3laa-812/nex/backend/internal/modules/notify/app"
	roomshttp "github.com/3laa-812/nex/backend/internal/modules/rooms/adapters/http"
	roomspg "github.com/3laa-812/nex/backend/internal/modules/rooms/adapters/postgres"
	roomsrealtime "github.com/3laa-812/nex/backend/internal/modules/rooms/adapters/realtime"
	roomsapp "github.com/3laa-812/nex/backend/internal/modules/rooms/app"
	searchhttp "github.com/3laa-812/nex/backend/internal/modules/search/adapters/http"
	searchpg "github.com/3laa-812/nex/backend/internal/modules/search/adapters/postgres"
	searchapp "github.com/3laa-812/nex/backend/internal/modules/search/app"
	simhttp "github.com/3laa-812/nex/backend/internal/modules/sim/adapters/http"
	simpg "github.com/3laa-812/nex/backend/internal/modules/sim/adapters/postgres"
	simapp "github.com/3laa-812/nex/backend/internal/modules/sim/app"
	verifyhttp "github.com/3laa-812/nex/backend/internal/modules/verify/adapters/http"
	verifypg "github.com/3laa-812/nex/backend/internal/modules/verify/adapters/postgres"
	verifyapp "github.com/3laa-812/nex/backend/internal/modules/verify/app"
	verifydomain "github.com/3laa-812/nex/backend/internal/modules/verify/domain"
	"github.com/3laa-812/nex/backend/internal/platform/api"
	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/audit"
	"github.com/3laa-812/nex/backend/internal/platform/auth"
	"github.com/3laa-812/nex/backend/internal/platform/clock"
	"github.com/3laa-812/nex/backend/internal/platform/config"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	platformdb "github.com/3laa-812/nex/backend/internal/platform/db/gen"
	"github.com/3laa-812/nex/backend/internal/platform/events"
	"github.com/3laa-812/nex/backend/internal/platform/flags"
	"github.com/3laa-812/nex/backend/internal/platform/httpx"
	"github.com/3laa-812/nex/backend/internal/platform/idempotency"
	"github.com/3laa-812/nex/backend/internal/platform/ids"
	"github.com/3laa-812/nex/backend/internal/platform/jobs"
	mediaplatform "github.com/3laa-812/nex/backend/internal/platform/media"
	"github.com/3laa-812/nex/backend/internal/platform/obs"
	"github.com/3laa-812/nex/backend/internal/platform/ratelimit"
	procrun "github.com/3laa-812/nex/backend/internal/platform/run"
	"github.com/3laa-812/nex/backend/internal/platform/wsgateway"
	"github.com/3laa-812/nex/backend/internal/platform/wsticket"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "api:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := obs.NewLogger(cfg.LogLevel, "api")

	tel, err := obs.New("api")
	if err != nil {
		return err
	}
	defer func() {
		_ = tel.Shutdown(context.Background())
	}()

	pool, err := db.Open(context.Background(), db.Options{
		URL:              cfg.DatabaseURL,
		MaxConns:         cfg.DBMaxConns,
		StatementTimeout: cfg.DBStatementTO,
		LockTimeout:      cfg.DBLockTO,
		AppName:          "nex-api",
		Tracer:           tel,
	})
	if err != nil {
		return err
	}
	defer pool.Close()
	tel.RegisterPool(pool)
	tel.RegisterOutbox(pool)

	privKey, pubKeys, err := authKeys(cfg, log)
	if err != nil {
		return err
	}
	jwks, err := jwksDocument(pubKeys)
	if err != nil {
		return err
	}
	signer, err := auth.NewSigner(auth.SignerConfig{
		PrivateKey: privKey,
		KID: func() string {
			if cfg.AuthActiveKID != "" {
				return cfg.AuthActiveKID
			}
			return cfg.AuthKID
		}(),
		Issuer:   cfg.AuthIssuer,
		Audience: cfg.AuthAudience,
		TTL:      cfg.AuthAccessTTL,
	}, clock.System{}, ids.V7{})
	if err != nil {
		return fmt.Errorf("api: auth signer: %w", err)
	}
	verifier, err := auth.NewVerifier(auth.VerifierConfig{PublicKeys: pubKeys, Issuer: cfg.AuthIssuer, Audience: cfg.AuthAudience})
	if err != nil {
		return fmt.Errorf("api: auth verifier: %w", err)
	}

	redisClient, err := newRedisClient(cfg, log)
	if err != nil {
		return err
	}
	defer func() {
		if redisClient != nil {
			_ = redisClient.Close()
		}
	}()
	limiter, err := newLimiter(cfg, log, redisClient)
	if err != nil {
		return err
	}
	ratelimit.SetTrustedProxies(cfg.TrustedProxies)

	// Flags are read from a snapshot that is refreshed in the background, so a
	// flag check never touches the database on the request path.
	flagManager := flags.NewManager(flags.NewPostgres(pool), flags.DefaultRefresh, log)
	var ticketIssuer *wsticket.Issuer
	if redisClient != nil {
		ticketIssuer = wsticket.NewIssuer(wsticket.NewRedisStore(redisClient), clock.System{})
	}

	txRunner := db.NewRunner(pool)
	idemStore := idempotency.NewStore(pool, 0)
	store := identitypg.New()
	idExportJobs, err := jobs.NewClient(pool, events.NewRegistry(), txRunner, log, jobs.Config{
		Queues: map[string]int{jobs.QueueDefault: 1},
	})
	if err != nil {
		log.Warn("identity: export job client unavailable", "err", err)
		idExportJobs = nil
	}
	var identityMailer identityapp.Mailer
	switch {
	case cfg.NotifyBrevoAPIKey != "" && cfg.NotifySMTPFrom != "":
		identityMailer = identitymailer.NewBrevo(cfg.NotifyBrevoAPIKey, cfg.NotifySMTPFrom)
	case cfg.NotifySMTPAddr != "" && cfg.NotifySMTPFrom != "":
		identityMailer = identitymailer.NewSMTP(cfg.NotifySMTPAddr, cfg.NotifySMTPFrom, cfg.NotifySMTPUsername, cfg.NotifySMTPPassword)
	default:
		log.Warn("identity: no email transport configured (NEX_BREVO_API_KEY or NEX_SMTP_ADDR), verification links are logged only")
	}
	idSvc, err := identityapp.New(identityapp.Deps{
		Tx:          txRunner,
		Users:       store.Users,
		Roles:       store.Roles,
		Tokens:      store.Tokens,
		Profiles:    store.Profiles,
		Apps:        store.Applications,
		Credentials: store.Credentials,
		Mailer:      identityMailer,
		Events:      identitypg.NewEventAppender(),
		Signer:      signer,
		Provider:    newIdentityProvider(cfg),
		Audit:       identitypg.NewAuditor(),
		Flags:       flagResolver{manager: flagManager},
		WSTickets:   ticketAdapter{issuer: ticketIssuer},
		ExportStore: store.Exports,
		ExportEnqueuer: func() identityapp.ExportJobEnqueuer {
			if idExportJobs == nil {
				return nil
			}
			return identityExportEnqueuer{client: idExportJobs}
		}(),
		Clock:  clock.System{},
		IDs:    ids.V7{},
		Config: identityapp.Config{AppURL: cfg.AppURL},
		Log:    log,
	})
	if err != nil {
		return fmt.Errorf("api: identity service: %w", err)
	}
	idHandler := identityhttp.New(log, idSvc)
	idDirectory := identityapp.NewDirectory(txRunner, store.Users, store.Roles, store.Profiles)

	// The catalog public reads share the api's transaction runner and keep a
	// short in-process cache, so a hot roadmap read never touches Postgres.
	catalogStore := catalogpg.New()
	catalogSvc := catalogapp.New(catalogapp.Deps{
		Tx:            txRunner,
		Tracks:        catalogStore.Tracks,
		Skills:        catalogStore.Skills,
		Roles:         catalogStore.Roles,
		Roadmaps:      catalogStore.Roadmaps,
		AdminRoadmaps: catalogStore.Roadmaps,
		Rubrics:       catalogStore.Rubrics,
		RubricWriter:  catalogStore.Rubrics,
		Events:        catalogpg.NewEventAppender(),
		Reviewers:     reviewerDirectory{svc: idSvc},
		Clock:         clock.System{},
		IDs:           ids.V7{},
	})
	catalogHandler := cataloghttp.New(log, catalogSvc)

	learningStore := learningpg.New()
	learningSvc := learningapp.New(learningapp.Deps{
		Tx:              txRunner,
		Store:           learningStore.Progress,
		Clock:           clock.System{},
		Roadmaps:        learningRoadmapReader{svc: catalogSvc},
		Roles:           learningRoleReader{svc: catalogSvc},
		RoleLister:      learningRoleLister{svc: catalogSvc},
		AdvisorRoadmaps: learningAdvisorRoadmaps{svc: catalogSvc},
		AdvisorProfile:  learningAdvisorProfile{svc: idSvc},
		Timezones:       learningTimezoneReader{dir: idDirectory},
	})
	learningHandler := learninghttp.New(log, learningSvc)
	learningHandler.SetTargetsStore(txRunner, learningStore.Progress)

	simStore := simpg.NewStore(pool)
	simSkillProvider := simSkillReader{svc: learningSvc}
	simSvc := simapp.NewService(simStore, simStore, simSkillProvider, simapp.Options{
		Tx: txRunner, Events: simpg.NewEventAppender(), Clock: clock.System{},
	})
	simHandler := simhttp.New(log, simSvc)
	simHandler.SetCMSStore(txRunner, simStore)

	// The media repository is needed even without object storage: a submission
	// links stored uploads and releases their staged bytes.
	mediaRepo := mediaplatform.NewRepository(pool)
	missionStore := missionpg.NewStore(pool)
	missionSvc := missionapp.NewService(missionStore, missionapp.Options{
		Tx:          txRunner,
		Submissions: missionStore,
		Media:       submissionMedia{repo: mediaRepo},
		ProcessLog:  missionStore,
		Events:      missionpg.NewEventAppender(),
		Clock:       clock.System{},
		IDs:         ids.V7{},
	})
	missionHandler := missionhttp.New(log, missionSvc)
	missionHandler.SetPolicyStore(txRunner, missionStore)
	missionHandler.SetCMSStore(txRunner, missionStore)

	mentoringStore := mentoringpg.NewStore(pool)
	mentoringMentors := mentoringMentorDirectory{svc: idSvc}
	mentoringMeetings, err := mentoringmeeting.New(cfg.MeetingBaseURL)
	if err != nil {
		return fmt.Errorf("meeting provider: %w", err)
	}
	searchStore := searchpg.New(pool)
	searchSvc := searchapp.New(searchStore)
	searchHandler := searchhttp.New(log.With("module", "search"), searchSvc)
	mentoringDiscovery := searchMentoringDiscovery{svc: searchSvc}
	mentoringTx := db.NewRunner(pool)
	mentoringSvc := mentoringapp.NewService(mentoringStore, mentoringMentors, mentoringMeetings, mentoringDiscovery, mentoringTx)
	mentoringSvc.SetEvents(mentoringpg.NewEventAppender())
	mentoringSvc.SetAudit(mentoringpg.NewAuditor())
	mentoringSvc.SetIdempotency(idemStore)
	mentoringSvc.SetLifecycleStore(mentoringStore)
	mentoringSvc.SetBriefSources(mentoringapp.BriefSources{
		Learning: mentoringLearningBrief{svc: learningSvc},
		Sim:      mentoringSimBrief{svc: simSvc},
		Catalog:  mentoringCatalogBrief{svc: catalogSvc},
	})
	mentoringHandler := mentoringhttp.New(log, mentoringSvc)
	learningSvc.SetMentoring(learningMentoringAdapter{svc: mentoringSvc})

	roomsStore := roomspg.NewStore(pool)
	var roomsTickets roomsapp.TicketIssuer
	if ticketIssuer != nil {
		roomsTickets = roomTicketIssuer{issuer: ticketIssuer}
	}
	var roomsRealtime roomsapp.TimerPublisher
	var roomsAccess roomsapp.AccessPublisher
	if redisClient != nil {
		publisher := roomsrealtime.New(wsgateway.NewRedisBus(redisClient))
		roomsRealtime, roomsAccess = publisher, publisher
	}
	roomsSvc := roomsapp.NewService(roomsapp.Deps{
		Tx: txRunner, Repo: roomsStore, Tickets: roomsTickets,
		Events: roomspg.NewEventAppender(), Realtime: roomsRealtime, Access: roomsAccess,
		Members: idDirectory,
	})
	roomsHandler := roomshttp.New(log, roomsSvc)

	adminStore := adminpg.New()
	adminSvc := adminapp.NewService(adminapp.Deps{
		Tx:          txRunner,
		Reports:     adminStore.Reports,
		Identity:    adminIdentityAdapter{svc: idSvc},
		Rooms:       adminRoomAdapter{svc: roomsSvc},
		Flags:       flags.NewPostgres(pool),
		FlagWriter:  flags.NewPostgres(pool),
		FlagManager: flagManager,
		Audit:       audit.NewAppender(),
		AuditReader: adminAuditReader{},
		Analytics: adminAnalyticsAdapter{
			tx:         txRunner,
			users:      store.Users,
			missions:   missionStore,
			verifies:   verifypg.NewStore(pool),
			mentorings: mentoringStore,
			rooms:      roomsStore,
			reports:    adminStore.Reports,
		},
		Clock: clock.System{},
		IDs:   ids.V7{},
	})
	adminHandler := adminhttp.New(log, adminSvc)

	// Notify: inbox, sync feed, offline mutations, preferences and devices.
	notifyStore := notifypg.New(pool)
	notifySvc := notifyapp.New(notifyapp.Deps{
		Tx:        txRunner,
		Store:     notifyStore,
		Learning:  notifyLearningAdapter{svc: learningSvc},
		Mission:   notifyMissionAdapter{svc: missionSvc},
		Sim:       notifySimAdapter{svc: simSvc},
		Directory: notifyDirectoryAdapter{dir: idDirectory},
		Clock:     clock.System{}.Now,
		IDs:       ids.V7{}.New,
		Config:    notifyapp.Config{AppURL: cfg.AppURL},
		Log:       log.With("module", "notify"),
	})
	notifyHandler := notifyhttp.New(log.With("module", "notify"), notifySvc)
	idSvc.SetNotify(notifyReader{svc: notifySvc})

	// Verify: reviewer settings, capacity and assignment. The mission adapter
	// below reads the review-facing submission facts through the mission app
	// API, never its schema.
	verifyStore := verifypg.NewStore(pool)
	// Evidence: append-only ledger, confidence projection and the public proof
	// profile. The identity and catalog adapters below resolve handles and
	// skill names without the evidence module querying their schemas.
	evidenceStore := evidencepg.NewStore(pool)
	evidenceSvc := evidenceapp.NewService(evidenceapp.Options{
		Tx:         txRunner,
		Repo:       evidenceStore,
		Peers:      evidenceStore,
		Confidence: evidenceStore,
		Identity:   evidenceIdentityReader{svc: idSvc},
		Skills:     evidenceSkillReader{svc: catalogSvc},
		Events:     evidencepg.NewEventAppender(),
		Clock:      clock.System{},
		IDs:        ids.V7{},
	})
	evidenceHandler := evidencehttp.New(log, evidenceSvc)
	evidenceHandler.SetLifecycleStore(txRunner, evidenceStore)
	idSvc.SetExports([]identityapp.ExportProvider{
		learningExportProvider{store: learningStore},
		evidenceExportProvider{store: evidenceStore},
		mentoringExportProvider{store: mentoringStore},
		simExportProvider{store: simStore},
		notifyExportProvider{store: notifyStore},
	})
	var mediaHandler *mediaplatform.Handler
	var snapshotLinks verifyapp.SnapshotLinker
	if cfg.S3Endpoint != "" {
		mediaStore, err := mediaplatform.NewStore(mediaplatform.StoreConfig{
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
		snapshotLinks = verifySnapshotLinker{store: mediaStore}
		mediaJobs, err := jobs.NewClient(pool, events.NewRegistry(), txRunner, log, jobs.Config{
			Queues: map[string]int{jobs.QueueBulk: 1},
		})
		if err != nil {
			return fmt.Errorf("api: media job client: %w", err)
		}
		mediaSvc := mediaplatform.NewService(txRunner, mediaRepo, mediaStore, mediaJobs, cfg.UploadDailyLimit)
		mediaHandler = mediaplatform.NewHandler(log, mediaSvc)
	} else {
		log.Warn("media: NEX_S3_ENDPOINT is empty, upload routes are disabled")
	}

	verifySvc := verifyapp.New(verifyapp.Deps{
		Tx:            txRunner,
		Store:         verifyStore,
		Events:        verifypg.NewEventAppender(),
		Mission:       verifyMissionDirectory{svc: missionSvc},
		ReviewMission: verifyMissionDirectory{svc: missionSvc},
		Rubrics:       verifyRubricReader{svc: catalogSvc},
		Evidence:      verifyEvidenceRecorder{svc: evidenceSvc},
		Peers:         verifyPeerDirectory{svc: evidenceSvc},
		Snapshots:     snapshotLinks,
		Clock:         clock.System{},
		IDs:           ids.V7{},
	})
	verifyHandler := verifyhttp.New(log, verifySvc)
	verifyHandler.SetGovernanceStore(txRunner, verifyStore)

	ready := &httpx.Readiness{}
	deps := map[string]httpx.Pinger{"postgres": pool}
	if redisClient != nil {
		deps["redis"] = redisPinger{client: redisClient}
	}
	// Retried admin creates replay their first response instead of creating a
	// second draft.
	services := []procrun.Service{
		func(ctx context.Context) error {
			_ = flagManager.Start(ctx)
			srv := httpx.NewServer(cfg.HTTPAddr, router(cfg, log, tel, ready, deps, jwks, limiter, verifier, idHandler, catalogHandler, learningHandler, simHandler, missionHandler, evidenceHandler, verifyHandler, mentoringHandler, roomsHandler, mediaHandler, idemStore, flagManager, adminHandler, notifyHandler, searchHandler))
			return httpx.Serve(ctx, log, srv, ready, cfg.ShutdownTimeout)
		},
		func(ctx context.Context) error {
			// Internal-only listener: Prometheus metrics and pprof. Never exposed
			// publicly (docs/BE/09-security-ops-ci.md §5, §6).
			r := chi.NewRouter()
			r.Handle("/metrics", tel.Handler())
			r.HandleFunc("/debug/pprof/", pprof.Index)
			r.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
			r.HandleFunc("/debug/pprof/profile", pprof.Profile)
			r.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
			r.HandleFunc("/debug/pprof/trace", pprof.Trace)
			return httpx.Serve(ctx, log, httpx.NewServer(cfg.OpsAddr, r), ready, cfg.ShutdownTimeout)
		},
	}
	return procrun.Notify(log, ready, cfg.ShutdownTimeout, services...)
}

func router(cfg config.Config, log *slog.Logger, tel *obs.Telemetry, ready *httpx.Readiness, deps map[string]httpx.Pinger, jwks *apigen.Jwks, limiter ratelimit.Limiter, verifier auth.TokenVerifier, idHandler *identityhttp.Handler, catalogHandler *cataloghttp.Handler, learningHandler *learninghttp.Handler, simHandler *simhttp.Handler, missionHandler *missionhttp.Handler, evidenceHandler *evidencehttp.Handler, verifyHandler *verifyhttp.Handler, mentoringHandler *mentoringhttp.Handler, roomsHandler *roomshttp.Handler, mediaHandler *mediaplatform.Handler, idem *idempotency.Store, flagManager *flags.Manager, adminHandler *adminhttp.Handler, notifyHandler *notifyhttp.Handler, searchHandler *searchhttp.Handler) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(httpx.Recoverer(log))
	r.Use(httpx.SecurityHeaders)
	r.Use(tel.Middleware)
	r.Use(httpx.AccessLog(log))
	r.Use(httpx.CORS(cfg.CORSAllowedOrigins))
	r.Use(middleware.Timeout(cfg.RequestTimeout))
	if limiter != nil {
		ipPolicy := ratelimit.Policy{
			Name:   "api_ip",
			Limit:  cfg.RateLimitIPLimit,
			Window: cfg.RateLimitIPWindow,
		}
		r.Use(httpx.SkipPaths(ratelimit.Middleware(limiter, ipPolicy, log), "/healthz", "/readyz", "/metrics"))
		authPolicy := ratelimit.Policy{
			Name:       "auth_ip",
			Limit:      cfg.RateLimitAuthLimit,
			Window:     cfg.RateLimitAuthWindow,
			FailClosed: true,
		}
		authLimit := ratelimit.Middleware(limiter, authPolicy, log)
		r.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if strings.HasPrefix(r.URL.Path, "/v1/auth/") {
					authLimit(next).ServeHTTP(w, r)
					return
				}
				if isPublicPath(r.URL.Path) && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
					ratelimit.Middleware(limiter, ratelimit.PublicRead, log)(next).ServeHTTP(w, r)
					return
				}
				next.ServeHTTP(w, r)
			})
		})
	}

	// chi requires every middleware before the first route, so the auth gate
	// and the metrics route stay in this order. Under the auth gate, the admin
	// CMS adds a role gate, and its two create routes add idempotent replay.
	authMW := auth.Middleware(verifier)
	adminMW := auth.RequireRoles("admin")
	reviewerMW := auth.RequireRoles("reviewer")
	var idemMW func(http.Handler) http.Handler
	if idem != nil {
		idemMW = idempotency.Middleware(idem, log)
	}
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if isPublicPath(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}
			authMW(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if limiter != nil {
					policy := routeRateLimitPolicy(r)
					decision, err := limiter.Allow(r.Context(), ratelimit.SubjectFor(r), policy)
					if err == nil {
						w.Header().Set("RateLimit-Limit", strconv.Itoa(decision.Limit))
						w.Header().Set("RateLimit-Remaining", strconv.Itoa(max(decision.Remaining, 0)))
						if !decision.Allowed {
							retry := int(decision.RetryAfter.Seconds()) + 1
							w.Header().Set("Retry-After", strconv.Itoa(retry))
							httpx.WriteProblem(w, r, httpx.Problem{
								Status: http.StatusTooManyRequests,
								Code:   "rate_limited",
								Detail: "Too many requests. Try again later.",
							})
							return
						}
					} else if policy.FailClosed {
						httpx.WriteProblem(w, r, httpx.Problem{
							Status: http.StatusTooManyRequests,
							Code:   "rate_limited",
							Detail: "Too many requests. Try again later.",
						})
						return
					}
				}
				// Read-only mode: block writes for non-admins. Admins can still
				// toggle the flag off.
				if flagManager != nil {
					p, _ := auth.PrincipalFrom(r.Context())
					if !p.HasAny("admin") && flagManager.Bool(r.Context(), "api.read_only", flags.Subject{}, false) {
						switch r.Method {
						case http.MethodGet, http.MethodHead, http.MethodOptions:
						default:
							detail := "read only mode"
							w.Header().Set("Content-Type", "application/problem+json")
							w.WriteHeader(http.StatusServiceUnavailable)
							_, _ = w.Write([]byte(`{"type":"about:blank","title":"Service Unavailable","status":503,"code":"read_only_mode","detail":"` + detail + `"}`))
							return
						}
					}
				}
				if isReviewerOnly(r) {
					reviewerMW(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						if idemMW != nil && isIdempotentWrite(r) {
							idemMW(next).ServeHTTP(w, r)
							return
						}
						next.ServeHTTP(w, r)
					})).ServeHTTP(w, r)
					return
				}
				if !strings.HasPrefix(r.URL.Path, "/v1/admin/") {
					if idemMW != nil && isIdempotentWrite(r) {
						idemMW(next).ServeHTTP(w, r)
						return
					}
					next.ServeHTTP(w, r)
					return
				}
				adminMW(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if idemMW != nil && isAdminCreate(r) {
						idemMW(next).ServeHTTP(w, r)
						return
					}
					next.ServeHTTP(w, r)
				})).ServeHTTP(w, r)
			})).ServeHTTP(w, r)
		})
	})

	srv := api.NewServer(log, ready, deps, jwks)
	srv.SetIdentity(idHandler)
	srv.SetCatalog(catalogHandler)
	srv.SetLearning(learningHandler)
	srv.SetSim(simHandler)
	srv.SetMission(missionHandler)
	srv.SetEvidence(evidenceHandler)
	srv.SetVerify(verifyHandler)
	srv.SetMentoring(mentoringHandler)
	srv.SetRooms(roomsHandler)
	srv.SetAdmin(adminHandler)
	srv.SetNotify(notifyHandler)
	srv.SetSearch(searchHandler)
	if mediaHandler != nil {
		srv.SetUploads(mediaHandler)
	}
	srv.Mount(r)
	api.MountDocs(r)

	r.NotFound(func(w http.ResponseWriter, req *http.Request) {
		httpx.WriteProblem(w, req, httpx.ProblemNotFound)
	})
	return r
}

// isReviewerOnly reports the routes that require the reviewer role.
func isReviewerOnly(r *http.Request) bool {
	if r.Method == http.MethodPut && r.URL.Path == "/v1/me/reviewer-settings" {
		return true
	}
	if r.Method == http.MethodPost && isSubmissionReviewPath(r.URL.Path) {
		return true
	}
	if r.Method == http.MethodGet && r.URL.Path == "/v1/reviewer/queue" {
		return true
	}
	return r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/v1/reviewer/assignments/")
}

func isSubmissionReviewPath(path string) bool {
	if !strings.HasPrefix(path, "/v1/submissions/") || !strings.HasSuffix(path, "/reviews") {
		return false
	}
	middle := strings.TrimSuffix(strings.TrimPrefix(path, "/v1/submissions/"), "/reviews")
	return middle != "" && !strings.Contains(middle, "/")
}

// isIdempotentWrite reports the mission, submission and upload writes that
// carry an Idempotency-Key, so a retry replays the first response.
func isIdempotentWrite(r *http.Request) bool {
	if r.Method != http.MethodPost {
		return false
	}
	if strings.HasPrefix(r.URL.Path, "/v1/uploads/") {
		return true
	}
	if r.URL.Path == "/v1/submissions" {
		return true
	}
	if r.URL.Path == "/v1/bookings" {
		return true
	}
	if strings.HasPrefix(r.URL.Path, "/v1/bookings/") && (strings.Contains(r.URL.Path, "/reschedule") || strings.HasSuffix(r.URL.Path, "/cancel")) {
		return true
	}
	if r.URL.Path == "/v1/me/deletion" || r.URL.Path == "/v1/me/exports" {
		return true
	}
	if isSubmissionReviewPath(r.URL.Path) {
		return true
	}
	if strings.HasSuffix(r.URL.Path, "/process-log") {
		return true
	}
	if strings.HasPrefix(r.URL.Path, "/v1/teams/") && strings.HasSuffix(r.URL.Path, "/join") {
		return true
	}
	if !strings.HasPrefix(r.URL.Path, "/v1/missions/") {
		return false
	}
	return strings.HasSuffix(r.URL.Path, "/enrollments") || strings.HasSuffix(r.URL.Path, "/teams")
}

// isAdminCreate reports the admin routes that carry an Idempotency-Key. A
// retried create must not write a second draft.
func isAdminCreate(r *http.Request) bool {
	if r.Method != http.MethodPost {
		return false
	}
	switch r.URL.Path {
	case "/v1/admin/roadmaps", "/v1/admin/rubrics":
		return true
	default:
		return false
	}
}

// notifyReader adapts the notify service to identity's bootstrap port.
type notifyReader struct{ svc *notifyapp.Service }

func (r notifyReader) UnreadCount(ctx context.Context, userID uuid.UUID) (int, error) {
	return r.svc.UnreadCount(ctx, userID)
}

func (r notifyReader) SyncCursor(ctx context.Context, userID uuid.UUID) (int64, error) {
	return r.svc.SyncCursor(ctx, userID)
}

// notifyDirectoryAdapter resolves email and timezone through identity's port.
type notifyDirectoryAdapter struct{ dir *identityapp.DirectoryService }

func (a notifyDirectoryAdapter) Email(ctx context.Context, userID uuid.UUID) (string, error) {
	u, err := a.dir.Get(ctx, userID)
	return u.Email, err
}

func (a notifyDirectoryAdapter) Timezone(ctx context.Context, userID uuid.UUID) (string, error) {
	u, err := a.dir.Get(ctx, userID)
	return u.Timezone, err
}

// notifyLearningAdapter bridges offline learning mutations to the learning app.
type notifyLearningAdapter struct{ svc *learningapp.Service }

func (a notifyLearningAdapter) ApplyTopicStatus(ctx context.Context, userID, roadmapID, topicID uuid.UUID, status string, baseVersion int) error {
	return a.svc.ApplyTopicStatus(ctx, userID, roadmapID, topicID, status, baseVersion)
}

func (a notifyLearningAdapter) AppendTopicNote(ctx context.Context, userID, _, topicID, clientID uuid.UUID, body string) error {
	_, err := a.svc.AppendTopicNote(ctx, userID, topicID, clientID, body)
	return err
}

// notifyMissionAdapter bridges offline process-log mutations to the mission app.
type notifyMissionAdapter struct{ svc *missionapp.Service }

func (a notifyMissionAdapter) AppendProcessLog(ctx context.Context, userID, submissionID, clientID uuid.UUID, kind, body string) error {
	_, err := a.svc.AppendProcessLog(ctx, submissionID, userID, missiondomain.ProcessLogInput{
		ClientID: clientID, Kind: missiondomain.ProcessLogKind(kind), Text: body,
	})
	return err
}

// notifySimAdapter bridges offline simulation step mutations to the sim app.
type notifySimAdapter struct{ svc *simapp.Service }

func (a notifySimAdapter) SubmitSimulationStep(ctx context.Context, userID, runID uuid.UUID, stepKey, optionID string) error {
	_, err := a.svc.SubmitStep(ctx, userID, runID, stepKey, optionID)
	return err
}

// submissionMedia adapts the platform media repository to the mission
// MediaLinker port. An upload that cannot join the submission becomes a
// mission rule error, so the handler shows a 400 instead of a 500.
type submissionMedia struct{ repo *mediaplatform.Repository }

func (m submissionMedia) Link(ctx context.Context, tx db.Tx, submissionID, ownerID uuid.UUID, ids []uuid.UUID) (int64, error) {
	total, err := m.repo.AttachToSubmission(ctx, tx, ownerID, submissionID, ids)
	if errors.Is(err, mediaplatform.ErrMediaUnavailable) || errors.Is(err, mediaplatform.ErrInvalidUpload) {
		return 0, fmt.Errorf("%w: %w", missiondomain.ErrMediaInvalid, err)
	}
	if err != nil {
		return 0, err
	}
	return total, nil
}

// verifyMissionDirectory adapts the mission service to verify's directory
// port. All calls share the caller's transaction where the consumer or sweep
// passes one.
type verifyMissionDirectory struct{ svc *missionapp.Service }

func (d verifyMissionDirectory) TeamMembers(ctx context.Context, tx db.Tx, teamID uuid.UUID) ([]uuid.UUID, error) {
	return d.svc.TeamMemberIDs(ctx, tx, teamID)
}

func (d verifyMissionDirectory) PreviousSubmissionIDs(ctx context.Context, tx db.Tx, missionID, studentID, excludeID uuid.UUID) ([]uuid.UUID, error) {
	return d.svc.PreviousSubmissionIDs(ctx, tx, missionID, studentID, excludeID)
}

func (d verifyMissionDirectory) AwaitingReview(ctx context.Context, tx db.Tx, limit int) ([]verifyapp.SubmissionInfo, error) {
	items, err := d.svc.AwaitingReview(ctx, tx, limit)
	if err != nil {
		return nil, err
	}
	out := make([]verifyapp.SubmissionInfo, 0, len(items))
	for _, it := range items {
		out = append(out, toVerifySubmissionInfo(it))
	}
	return out, nil
}

func (d verifyMissionDirectory) MarkInReview(ctx context.Context, tx db.Tx, id uuid.UUID) (bool, error) {
	return d.svc.MarkInReview(ctx, tx, id)
}

func (d verifyMissionDirectory) ResetToSubmitted(ctx context.Context, tx db.Tx, id uuid.UUID) (bool, error) {
	return d.svc.ResetToSubmitted(ctx, tx, id)
}

func (d verifyMissionDirectory) ReviewContext(ctx context.Context, tx db.Tx, submissionID uuid.UUID) (verifydomain.ReviewContext, error) {
	rc, err := d.svc.ReviewContext(ctx, tx, submissionID)
	if err != nil {
		if errors.Is(err, missiondomain.ErrSubmissionNotFound) {
			return verifydomain.ReviewContext{}, verifydomain.ErrSubmissionNotFound
		}
		return verifydomain.ReviewContext{}, err
	}
	return verifydomain.ReviewContext{
		SubmissionID: rc.SubmissionID,
		MissionID:    rc.MissionID,
		MissionTitle: rc.MissionTitle,
		StudentID:    rc.StudentID,
		TeamID:       rc.TeamID,
		Attempt:      rc.Attempt,
		State:        string(rc.State),
		Summary:      rc.Summary,
		RepoURL:      rc.RepoURL,
		CommitSHA:    rc.CommitSHA,
		SnapshotKey:  rc.SnapshotKey,
		SubmittedAt:  rc.SubmittedAt,
		RubricID:     rc.RubricID,
		Difficulty:   rc.Difficulty,
		SkillIDs:     rc.SkillIDs,
		Contributors: rc.Contributors,
	}, nil
}

func (d verifyMissionDirectory) ReviewArtifacts(ctx context.Context, tx db.Tx, submissionID uuid.UUID) ([]verifydomain.Artifact, error) {
	items, err := d.svc.ReviewArtifacts(ctx, tx, submissionID)
	if err != nil {
		return nil, err
	}
	out := make([]verifydomain.Artifact, 0, len(items))
	for _, it := range items {
		out = append(out, verifydomain.Artifact{MediaID: it.MediaID, DeliverableKey: it.DeliverableKey})
	}
	return out, nil
}

func (d verifyMissionDirectory) ReviewProcessLog(ctx context.Context, tx db.Tx, submissionID uuid.UUID, limit int) ([]verifydomain.ProcessLogEntry, error) {
	items, err := d.svc.ReviewProcessLog(ctx, tx, submissionID, limit)
	if err != nil {
		return nil, err
	}
	out := make([]verifydomain.ProcessLogEntry, 0, len(items))
	for _, it := range items {
		out = append(out, verifydomain.ProcessLogEntry{
			ID:           it.ID,
			SubmissionID: it.SubmissionID,
			AuthorID:     it.AuthorID,
			ClientID:     it.ClientID,
			Kind:         string(it.Kind),
			Text:         it.Body.Text,
			CreatedAt:    it.CreatedAt,
		})
	}
	return out, nil
}

func (d verifyMissionDirectory) MarkReviewed(ctx context.Context, tx db.Tx, submissionID uuid.UUID, state string) (bool, error) {
	return d.svc.MarkReviewed(ctx, tx, submissionID, state)
}

// verifySnapshotLinker signs temporary GET URLs for stored snapshots.
type verifySnapshotLinker struct{ store *mediaplatform.Store }

func (l verifySnapshotLinker) SnapshotURL(_ context.Context, key string) (string, time.Time, error) {
	p, err := l.store.PresignGet(key, 0)
	if err != nil {
		return "", time.Time{}, err
	}
	return p.URL, p.ExpiresAt, nil
}

// verifyRubricReader adapts the catalog rubric read to verify's port.
type verifyRubricReader struct{ svc *catalogapp.Service }

func (r verifyRubricReader) GetRubric(ctx context.Context, id uuid.UUID) (verifydomain.Rubric, error) {
	rubric, err := r.svc.GetRubric(ctx, id)
	if err != nil {
		if errors.Is(err, catalogdomain.ErrRubricNotFound) {
			return verifydomain.Rubric{}, verifydomain.ErrRubricNotFound
		}
		return verifydomain.Rubric{}, err
	}
	criteria := make([]verifydomain.RubricCriterion, 0, len(rubric.Criteria))
	for _, c := range rubric.Criteria {
		levels := make([]verifydomain.RubricLevel, 0, len(c.Levels))
		for _, l := range c.Levels {
			levels = append(levels, verifydomain.RubricLevel{
				Score:       l.Score,
				Description: map[string]string{"ar": l.Description.AR, "en": l.Description.EN},
			})
		}
		criteria = append(criteria, verifydomain.RubricCriterion{
			Key:     c.Key,
			Label:   map[string]string{"ar": c.Label.AR, "en": c.Label.EN},
			SkillID: c.SkillID,
			Weight:  c.Weight,
			Levels:  levels,
		})
	}
	return verifydomain.Rubric{
		ID:       rubric.ID,
		Slug:     rubric.Slug,
		Version:  rubric.Version,
		Title:    map[string]string{"ar": rubric.Title.AR, "en": rubric.Title.EN},
		Status:   string(rubric.Status),
		Criteria: criteria,
	}, nil
}

// verifyPeerDirectory adapts verify's peer eligibility port to the evidence
// ledger read.
type verifyPeerDirectory struct{ svc *evidenceapp.Service }

func (r verifyPeerDirectory) EligiblePeers(ctx context.Context, tx db.Tx, skillIDs []uuid.UUID, limit int) ([]uuid.UUID, error) {
	return r.svc.EligiblePeers(ctx, tx, skillIDs, limit)
}

// verifyEvidenceRecorder adapts verify's evidence port to evidence.Record.
type verifyEvidenceRecorder struct{ svc *evidenceapp.Service }

func (r verifyEvidenceRecorder) Record(ctx context.Context, tx db.Tx, in verifyapp.EvidenceInput) (uuid.UUID, error) {
	item, err := r.svc.Record(ctx, tx, evidencedomain.RecordInput{
		StudentID:    in.StudentID,
		SkillID:      in.SkillID,
		Kind:         evidencedomain.Kind(in.Kind),
		ReviewID:     in.ReviewID,
		SubmissionID: in.SubmissionID,
		ReviewerID:   in.ReviewerID,
		Level:        evidencedomain.Level(in.Level), // #nosec G115 -- verify validates and caps 1..4
		OccurredAt:   in.OccurredAt,
		Content:      in.Content,
	}, nil)
	if err != nil {
		return uuid.Nil, err
	}
	return item.ID, nil
}

func toVerifySubmissionInfo(info missiondomain.SubmissionInfo) verifyapp.SubmissionInfo {
	return verifyapp.SubmissionInfo{
		ID:        info.ID,
		MissionID: info.MissionID,
		StudentID: info.StudentID,
		TeamID:    info.TeamID,
		Attempt:   info.Attempt,
		SkillIDs:  info.SkillIDs,
	}
}

// learningAdvisorRoadmaps adapts the catalog catalog to the learning advisor.
type learningAdvisorRoadmaps struct{ svc *catalogapp.Service }

func (a learningAdvisorRoadmaps) AdvisorCandidates(ctx context.Context) ([]learningdomain.AdvisorCandidate, error) {
	rows, err := a.svc.AdvisorCandidates(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]learningdomain.AdvisorCandidate, 0, len(rows))
	for _, r := range rows {
		title := r.Title.EN
		if title == "" {
			title = r.Title.AR
		}
		levels := make([]string, 0, len(r.AdvisorMeta.Levels))
		for _, l := range r.AdvisorMeta.Levels {
			levels = append(levels, string(l))
		}
		out = append(out, learningdomain.AdvisorCandidate{
			RoadmapID: r.ID, TrackID: r.TrackID, Slug: r.Slug, Title: title,
			Levels: levels, Goals: append([]string{}, r.AdvisorMeta.Goals...),
			WeeklyHoursMin: r.AdvisorMeta.WeeklyHoursMin, WeeklyHoursIdeal: r.AdvisorMeta.WeeklyHoursIdeal,
		})
	}
	return out, nil
}

// learningAdvisorProfile fills advisor answers from the student profile.
type learningAdvisorProfile struct{ svc *identityapp.Service }

func (p learningAdvisorProfile) AdvisorProfile(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, int, string, error) {
	view, err := p.svc.GetStudentProfile(ctx, userID)
	if err != nil {
		return nil, 0, "", err
	}
	hours := 0
	if view.Profile.WeeklyHours != nil {
		hours = *view.Profile.WeeklyHours
	}
	goal := ""
	if view.Profile.Goal != nil {
		goal = string(*view.Profile.Goal)
	}
	return view.Profile.TrackInterest, hours, goal, nil
}

// learningTimezoneReader adapts the identity directory to learning's timezone port.
type learningTimezoneReader struct{ dir *identityapp.DirectoryService }

func (r learningTimezoneReader) Timezone(ctx context.Context, userID uuid.UUID) (string, error) {
	view, err := r.dir.Get(ctx, userID)
	if err != nil {
		return "", err
	}
	return view.Timezone, nil
}

// evidenceIdentityReader adapts the identity service to the evidence port.
type evidenceIdentityReader struct{ svc *identityapp.Service }

func (r evidenceIdentityReader) PublicUserByHandle(ctx context.Context, handle string) (identityapp.PublicUser, error) {
	return r.svc.PublicUserByHandle(ctx, handle)
}

// evidenceSkillReader adapts the catalog service to the evidence port.
type evidenceSkillReader struct{ svc *catalogapp.Service }

func (r evidenceSkillReader) Skill(ctx context.Context, id uuid.UUID) (evidenceapp.SkillInfo, error) {
	sk, err := r.svc.Skill(ctx, id)
	if err != nil {
		return evidenceapp.SkillInfo{}, err
	}
	name := sk.Name.AR
	if name == "" {
		name = sk.Name.EN
	}
	return evidenceapp.SkillInfo{ID: sk.ID, Name: name}, nil
}

// reviewerDirectory adapts the identity module's mentor profile read to the
// catalog ReviewerDirectory port. A roadmap reviewer must be a mentor with an
// approved (published) profile.
type reviewerDirectory struct{ svc *identityapp.Service }

// HasPublishedMentorProfile implements the catalog port.
func (d reviewerDirectory) HasPublishedMentorProfile(ctx context.Context, userID uuid.UUID) (bool, error) {
	view, err := d.svc.GetMentorProfile(ctx, userID)
	if err != nil {
		var ae *apperr.Error
		if errors.As(err, &ae) && ae.Kind == apperr.KindNotFound {
			return false, nil
		}
		return false, err
	}
	return view.Profile.Status == identitydomain.MentorApproved, nil
}

// mentoringMentorDirectory adapts identity to the mentoring MentorDirectory port.
type mentoringMentorDirectory struct{ svc *identityapp.Service }

func (d mentoringMentorDirectory) MentorProfile(ctx context.Context, userID uuid.UUID) (string, int, error) {
	view, err := d.svc.GetMentorProfile(ctx, userID)
	if err != nil {
		return "", 0, err
	}
	return string(view.Profile.Status), view.Profile.MaxSessionsPerWeek, nil
}

// searchMentoringDiscovery bridges the search module to mentoring discovery.
type searchMentoringDiscovery struct{ svc *searchapp.Service }

func (a searchMentoringDiscovery) Search(ctx context.Context, query string, limit int) ([]mentoringdomain.MentorCard, error) {
	docs, err := a.svc.SearchMentors(ctx, query, nil, "", "approved", limit)
	if err != nil {
		return nil, err
	}
	out := make([]mentoringdomain.MentorCard, 0, len(docs))
	for _, d := range docs {
		name := d.Name
		if name == "" {
			name = d.NameNorm
		}
		card := mentoringdomain.MentorCard{ID: d.MentorID, Name: name, Topics: strings.Fields(d.TopicsNorm)}
		if d.HeadlineNorm != "" {
			h := d.HeadlineNorm
			card.Headline = &h
		}
		out = append(out, card)
	}
	return out, nil
}

// mentoringLearningBrief adapts learning progress and the latest gap report
// to mentoring's brief port.
type mentoringLearningBrief struct{ svc *learningapp.Service }

func (a mentoringLearningBrief) Progress(ctx context.Context, userID uuid.UUID) ([]mentoringdomain.BriefProgressItem, []mentoringdomain.BriefTopicNote, error) {
	rows, err := a.svc.ListProgress(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	progress := make([]mentoringdomain.BriefProgressItem, 0, len(rows))
	notes := make([]mentoringdomain.BriefTopicNote, 0, len(rows))
	for _, r := range rows {
		if r.Status == learningdomain.TopicInProgress || r.Status == learningdomain.TopicDone {
			progress = append(progress, mentoringdomain.BriefProgressItem{
				RoadmapID: r.RoadmapID,
				TopicID:   r.TopicID,
				Status:    string(r.Status),
				UpdatedAt: r.UpdatedAt,
			})
		}
		if strings.TrimSpace(r.Note) != "" {
			notes = append(notes, mentoringdomain.BriefTopicNote{
				RoadmapID: r.RoadmapID,
				TopicID:   r.TopicID,
				Note:      r.Note,
				UpdatedAt: r.UpdatedAt,
			})
		}
	}
	return progress, notes, nil
}

func (a mentoringLearningBrief) LatestGap(ctx context.Context, userID uuid.UUID) (*mentoringdomain.BriefGap, error) {
	report, err := a.svc.LatestGapReport(ctx, userID)
	if err != nil || report == nil {
		return nil, err
	}
	out := &mentoringdomain.BriefGap{RoleID: report.RoleID, Items: make([]mentoringdomain.BriefGapItem, 0, len(report.Items))}
	for _, it := range report.Items {
		out.Items = append(out.Items, mentoringdomain.BriefGapItem{
			SkillID:       it.SkillID,
			RequiredLevel: it.RequiredLevel,
			CurrentLevel:  it.CurrentLevel,
			Gap:           it.Gap,
		})
	}
	return out, nil
}

// mentoringSimBrief adapts the newest completed simulation run to the brief.
type mentoringSimBrief struct{ svc *simapp.Service }

func (a mentoringSimBrief) RecentSimulation(ctx context.Context, userID uuid.UUID) (*mentoringdomain.BriefSimulation, error) {
	run, err := a.svc.RecentCompletedRun(ctx, userID)
	if err != nil || run == nil || run.CompletedAt == nil {
		return nil, err
	}
	return &mentoringdomain.BriefSimulation{
		SimulationID: run.SimulationID,
		Score:        run.Score,
		CompletedAt:  run.CompletedAt.UTC(),
	}, nil
}

// mentoringCatalogBrief resolves roadmap and role titles for the brief.
type mentoringCatalogBrief struct{ svc *catalogapp.Service }

func (a mentoringCatalogBrief) RoadmapTitle(ctx context.Context, roadmapID uuid.UUID) (string, error) {
	rm, err := a.svc.Roadmap(ctx, roadmapID)
	if err != nil {
		return "", err
	}
	return rm.Title.Fallback(catalogdomain.LocaleAR), nil
}

func (a mentoringCatalogBrief) RoleTitle(ctx context.Context, roleID uuid.UUID) (string, error) {
	role, err := a.svc.JobRole(ctx, roleID)
	if err != nil {
		return "", err
	}
	return role.Name.Fallback(catalogdomain.LocaleAR), nil
}

// learningMentoringAdapter adapts mentoring to the learning MentoringPort.
type learningMentoringAdapter struct{ svc *mentoringapp.Service }

func (a learningMentoringAdapter) UpcomingBookings(ctx context.Context, userID uuid.UUID, limit int) ([]learningdomain.MentoringSession, error) {
	bs, err := a.svc.UpcomingBookings(ctx, userID, limit)
	if err != nil {
		return nil, err
	}
	out := make([]learningdomain.MentoringSession, 0, len(bs))
	for _, b := range bs {
		out = append(out, learningdomain.MentoringSession{
			ID:         b.ID,
			MentorID:   b.MentorID,
			StudentID:  b.StudentID,
			Start:      b.Start,
			End:        b.End,
			Kind:       b.Kind,
			State:      string(b.State),
			MeetingURL: b.MeetingURL,
		})
	}
	return out, nil
}

func (a learningMentoringAdapter) OpenActionItems(ctx context.Context, userID uuid.UUID, limit int) ([]learningdomain.MentoringActionItem, error) {
	ais, err := a.svc.OpenActionItems(ctx, userID, limit)
	if err != nil {
		return nil, err
	}
	out := make([]learningdomain.MentoringActionItem, 0, len(ais))
	for _, a := range ais {
		out = append(out, learningdomain.MentoringActionItem{
			ID:        a.ID,
			BookingID: a.BookingID,
			Title:     a.Title,
			State:     string(a.State),
			DueAt:     a.DueAt,
			CreatedAt: a.CreatedAt,
		})
	}
	return out, nil
}

// redisPinger adapts the Redis client to httpx.Pinger for /readyz.
type redisPinger struct{ client *redis.Client }

func (p redisPinger) Ping(ctx context.Context) error { return p.client.Ping(ctx).Err() }

// flagResolver adapts the flags manager to the identity module's Flags port.
type flagResolver struct{ manager *flags.Manager }

func (f flagResolver) Resolve(ctx context.Context, userID uuid.UUID, roles []string, locale string) map[string]bool {
	return f.manager.Resolve(ctx, flags.Subject{UserID: userID.String(), Roles: roles, Locale: locale})
}

// roomTicketIssuer adapts the platform wsticket issuer to the rooms port.
type roomTicketIssuer struct{ issuer *wsticket.Issuer }

func (t roomTicketIssuer) IssueRoomTicket(ctx context.Context, userID, roomID uuid.UUID) (string, time.Time, error) {
	room := roomID
	ticket, err := t.issuer.Issue(ctx, wsticket.Claim{UserID: userID, RoomID: &room})
	if err != nil {
		return "", time.Time{}, err
	}
	return ticket.Value, ticket.ExpiresAt, nil
}

// adminIdentityAdapter adapts identity to admin's IdentityPort.
type adminIdentityAdapter struct{ svc *identityapp.Service }

func (a adminIdentityAdapter) SuspendUser(ctx context.Context, userID uuid.UUID) error {
	return a.svc.SuspendUser(ctx, userID)
}

func (a adminIdentityAdapter) SuspendUserWithReason(ctx context.Context, actorID, userID uuid.UUID, reason string) error {
	return a.svc.SuspendUserWithReason(ctx, actorID, userID, reason)
}

func (a adminIdentityAdapter) ReactivateUser(ctx context.Context, actorID, userID uuid.UUID, reason string) error {
	return a.svc.ReactivateUser(ctx, actorID, userID, reason)
}

func (a adminIdentityAdapter) GrantRole(ctx context.Context, actorID, targetUserID uuid.UUID, role, reason string) error {
	return a.svc.GrantRole(ctx, actorID, targetUserID, identitydomain.Role(role), reason)
}

func (a adminIdentityAdapter) RevokeRole(ctx context.Context, actorID, targetUserID uuid.UUID, role, reason string) error {
	return a.svc.RevokeRole(ctx, actorID, targetUserID, identitydomain.Role(role), reason)
}

// adminAnalyticsAdapter composes per-module metrics for admin analytics.
type adminAnalyticsAdapter struct {
	tx         db.TxRunner
	users      *identitypg.Users
	missions   *missionpg.Store
	verifies   *verifypg.Store
	mentorings *mentoringpg.Store
	rooms      *roomspg.Store
	reports    *adminpg.Reports
}

func (a adminAnalyticsAdapter) Analytics(ctx context.Context) (adminapp.Analytics, error) {
	now := time.Now().UTC()
	out := adminapp.Analytics{GeneratedAt: now}
	err := a.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		if out.ActiveStudents, err = a.users.MetricActiveUsersByRole(ctx, tx, "student"); err != nil {
			return err
		}
		if out.ActiveMentors, err = a.users.MetricActiveUsersByRole(ctx, tx, "mentor"); err != nil {
			return err
		}
		if out.PendingMentorApplications, err = a.users.MetricApplicationsByState(ctx, tx, "submitted"); err != nil {
			return err
		}
		if out.MissionEnrollments, err = a.missions.MetricEnrollments(ctx, tx); err != nil {
			return err
		}
		if out.MissionCompletions, err = a.missions.MetricEnrollmentsByState(ctx, tx, "completed"); err != nil {
			return err
		}
		if out.SubmissionsTotal, err = a.missions.MetricSubmissions(ctx, tx); err != nil {
			return err
		}
		if out.SubmissionsVerified, err = a.missions.MetricSubmissionsByState(ctx, tx, "verified"); err != nil {
			return err
		}
		if out.BookingsTotal, err = a.mentorings.MetricBookingsTotal(ctx, tx); err != nil {
			return err
		}
		if out.BookingsCompleted, err = a.mentorings.MetricBookingsByState(ctx, tx, "completed"); err != nil {
			return err
		}
		if out.BookingsCancelled, err = a.mentorings.MetricBookingsByState(ctx, tx, "cancelled"); err != nil {
			return err
		}
		if out.VerificationPending, err = a.verifies.MetricAssignmentsByState(ctx, tx, "assigned"); err != nil {
			return err
		}
		if out.ReviewsCompleted, err = a.verifies.MetricReviews(ctx, tx); err != nil {
			return err
		}
		if out.AvgReviewHours, err = a.verifies.MetricAvgReviewHours(ctx, tx); err != nil {
			return err
		}
		if out.OpenRooms, err = a.rooms.MetricRoomsByStatus(ctx, tx, "open"); err != nil {
			return err
		}
		if out.MessagesLast24H, err = a.rooms.MetricMessagesSince(ctx, tx, now.Add(-24*time.Hour)); err != nil {
			return err
		}
		out.OpenReports, err = a.reports.CountByState(ctx, tx, "open")
		return err
	})
	if err != nil {
		return adminapp.Analytics{}, err
	}
	return out, nil
}

// adminRoomAdapter adapts rooms to admin's RoomPort.
type adminRoomAdapter struct{ svc *roomsapp.Service }

func (a adminRoomAdapter) CloseRoom(ctx context.Context, roomID uuid.UUID) error {
	_, err := a.svc.CloseRoomAdmin(ctx, roomID)
	return err
}

// adminAuditReader reads platform.audit_log for the admin module.
type adminAuditReader struct{}

func (adminAuditReader) List(ctx context.Context, tx db.Tx, limit int, cursorCreated *time.Time, cursorID *uuid.UUID) ([]audit.Entry, error) {
	params := platformdb.ListAuditEntriesParams{Limit: int32(limit)} // #nosec G115 -- limit is bounded by httpx
	if cursorCreated != nil {
		params.CursorCreated = pgtype.Timestamptz{Time: cursorCreated.UTC(), Valid: true}
	}
	params.CursorID = cursorID
	rows, err := platformdb.New(tx).ListAuditEntries(ctx, params)
	if err != nil {
		return nil, err
	}
	out := make([]audit.Entry, 0, len(rows))
	for _, r := range rows {
		e := audit.Entry{
			ID:     r.ID,
			Action: r.Action,
			TargetType: func() string {
				if r.TargetType != nil {
					return *r.TargetType
				}
				return ""
			}(),
			TargetID:  r.TargetID,
			CreatedAt: r.CreatedAt.UTC(),
			Meta:      map[string]any{},
		}
		if r.ActorID != nil {
			a := *r.ActorID
			e.ActorID = &a
		}
		if len(r.Meta) > 0 {
			_ = json.Unmarshal(r.Meta, &e.Meta)
		}
		out = append(out, e)
	}
	return out, nil
}

// ticketAdapter adapts the platform wsticket issuer to the identity port.
type ticketAdapter struct{ issuer *wsticket.Issuer }

func (t ticketAdapter) Issue(ctx context.Context, userID uuid.UUID) (string, time.Time, error) {
	if t.issuer == nil {
		return "", time.Time{}, errors.New("api: ws tickets need redis")
	}
	ticket, err := t.issuer.Issue(ctx, wsticket.Claim{UserID: userID})
	if err != nil {
		return "", time.Time{}, err
	}
	return ticket.Value, ticket.ExpiresAt, nil
}

// newRedisClient returns the shared client. In staging and production a bad URL
// or unreachable Redis fails fast at startup (D-15).
func newRedisClient(cfg config.Config, log *slog.Logger) (*redis.Client, error) {
	opts, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		if cfg.IsDeployed() {
			return nil, fmt.Errorf("api: invalid NEX_REDIS_URL: %w", err)
		}
		log.Warn("redis: bad url, connection features will fail", "err", err)
		return nil, nil
	}
	client := redis.NewClient(opts)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		if cfg.IsDeployed() {
			_ = client.Close()
			return nil, fmt.Errorf("api: redis is unreachable: %w", err)
		}
		log.Warn("redis: not reachable, using in-process fallbacks", "err", err)
	}
	return client, nil
}

// newLimiter builds the Redis limiter. In staging and production Redis is used
// directly with no silent in-process fallback (D-15). Local/test may fall back.
func newLimiter(cfg config.Config, log *slog.Logger, client *redis.Client) (ratelimit.Limiter, error) {
	if !cfg.RateLimitEnabled {
		log.Warn("ratelimit: disabled by NEX_RATE_LIMIT_ENABLED")
		return nil, nil
	}
	if client == nil {
		if cfg.IsDeployed() {
			return nil, fmt.Errorf("api: redis is required for distributed rate limiting in staging and production")
		}
		log.Warn("ratelimit: no redis client, using the in-process limiter")
		return ratelimit.NewMemory(10_000, nil), nil
	}
	if cfg.IsDeployed() {
		return ratelimit.NewRedis(client, nil), nil
	}
	guarded := &ratelimit.Guarded{
		Primary:  ratelimit.NewRedis(client, nil),
		Fallback: ratelimit.NewMemory(10_000, nil),
		OnError: func(err error) {
			log.Debug("ratelimit: redis check failed, using fallback", "err", err)
		},
	}
	return guarded, nil
}

// authPublicKeys loads the signing key and returns the verification keys to
// publish. Locally, with no key file set, it makes an ephemeral key so
// `make run-api` works; production requires NEX_AUTH_PRIVATE_KEY_FILE.
func authKeys(cfg config.Config, log *slog.Logger) (ed25519.PrivateKey, map[string]ed25519.PublicKey, error) {
	activeKID := cfg.AuthActiveKID
	if activeKID == "" {
		activeKID = cfg.AuthKID
	}
	if activeKID == "" {
		return nil, nil, errors.New("api: auth active key id is required")
	}
	priv, both, err := auth.LoadPrivateKey(cfg.AuthPrivateKeyPEM, cfg.AuthPrivateKeyFile)
	if err != nil {
		// Local and test environments may fall back to an ephemeral key only
		// when no key is configured at all. A configured invalid key must fail.
		if cfg.IsDeployed() || cfg.AuthPrivateKeyPEM != "" || cfg.AuthPrivateKeyFile != "" {
			return nil, nil, fmt.Errorf("api: auth key: %w", err)
		}
		pub, priv2, genErr := auth.GenerateKey()
		if genErr != nil {
			return nil, nil, genErr
		}
		log.Warn("auth: using an ephemeral development key; set NEX_AUTH_PRIVATE_KEY_PEM or NEX_AUTH_PRIVATE_KEY_FILE to keep tokens valid across restarts")
		return priv2, map[string]ed25519.PublicKey{activeKID: pub}, nil
	}
	if both {
		log.Warn("auth: both NEX_AUTH_PRIVATE_KEY_PEM and NEX_AUTH_PRIVATE_KEY_FILE are set; using the environment PEM")
	}
	pubKeys := map[string]ed25519.PublicKey{activeKID: priv.Public().(ed25519.PublicKey)}
	if cfg.AuthPublicKeysFile != "" {
		rawKeys, err := os.ReadFile(cfg.AuthPublicKeysFile) // #nosec G304 -- operator-supplied config path
		if err != nil {
			return nil, nil, fmt.Errorf("api: read auth public keys: %w", err)
		}
		extra, err := auth.ParsePublicKeysJSON(rawKeys)
		if err != nil {
			return nil, nil, fmt.Errorf("api: auth public keys: %w", err)
		}
		for kid, key := range extra {
			pubKeys[kid] = key
		}
	}
	if err := auth.ValidateKeyRing(activeKID, priv, pubKeys); err != nil {
		return nil, nil, fmt.Errorf("api: auth key ring: %w", err)
	}
	return priv, pubKeys, nil
}

// jwksDocument renders the public keys in the shape of the OpenAPI Jwks schema.
func jwksDocument(keys map[string]ed25519.PublicKey) (*apigen.Jwks, error) {
	set, err := auth.PublicKeysJWKS(keys)
	if err != nil {
		return nil, err
	}
	out := &apigen.Jwks{Keys: make([]apigen.Jwk, 0, len(set.Keys))}
	for _, k := range set.Keys {
		out.Keys = append(out.Keys, apigen.Jwk{
			Kty: k.Kty,
			Crv: k.Crv,
			X:   k.X,
			Kid: k.Kid,
			Use: k.Use,
			Alg: k.Alg,
		})
	}
	return out, nil
}

// newIdentityProvider selects the configured sign-in provider. Google is used
// when NEX_GOOGLE_CLIENT_ID is set; otherwise the API stays runnable with
// the no-op provider (local development and tests).
func newIdentityProvider(cfg config.Config) identityapp.IdentityProvider {
	if cfg.GoogleClientID != "" {
		return &identityprovider.Google{ClientID: cfg.GoogleClientID}
	}
	return identityprovider.Noop{}
}

func routeRateLimitPolicy(r *http.Request) ratelimit.Policy {
	if strings.HasPrefix(r.URL.Path, "/v1/uploads") || strings.HasPrefix(r.URL.Path, "/v1/submissions") {
		return ratelimit.Upload
	}
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		return ratelimit.AuthenticatedRead
	}
	return ratelimit.Write
}

func isPublicPath(p string) bool {
	switch p {
	case "/healthz", "/readyz", "/v1/ping", "/.well-known/jwks.json",
		"/docs", "/docs/", "/docs/openapi.yaml":
		return true
	case "/v1/auth/exchange", "/v1/auth/refresh",
		"/v1/auth/email/register", "/v1/auth/email/verify", "/v1/auth/email/login",
		"/v1/auth/email/resend", "/v1/auth/password/forgot", "/v1/auth/password/reset",
		"/v1/auth/account/restore":
		return true
	case "/v1/tracks", "/v1/skills", "/v1/job-roles", "/v1/roadmaps":
		return true
	case "/v1/search/mentors", "/v1/search/roadmaps", "/v1/search/rooms":
		return true
	}
	// A single published roadmap is public too.
	if rest, ok := strings.CutPrefix(p, "/v1/roadmaps/"); ok && rest != "" && !strings.Contains(rest, "/") {
		return true
	}
	// Public proof profiles are public.
	if rest, ok := strings.CutPrefix(p, "/v1/profiles/"); ok && rest != "" && !strings.Contains(rest, "/") {
		return true
	}
	return false
}

// learningRoadmapReader adapts catalog published snapshots to learning's port.
type learningRoadmapReader struct {
	svc *catalogapp.Service
}

func (r learningRoadmapReader) TopicSkillIDs(ctx context.Context, roadmapID, topicID uuid.UUID) ([]uuid.UUID, error) {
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

func (r learningRoadmapReader) PublishedVersion(ctx context.Context, roadmapID uuid.UUID) (int, error) {
	snap, err := r.svc.Roadmap(ctx, roadmapID)
	if err != nil {
		return 0, err
	}
	return snap.Version, nil
}

// learningRoleReader adapts catalog job roles to learning's port.
type learningRoleReader struct {
	svc *catalogapp.Service
}

func (r learningRoleReader) RequiredSkills(ctx context.Context, roleID uuid.UUID) ([]learningdomain.RoleSkillRequirement, error) {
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

// learningRoleLister lists every role for the learning.gap consumer.
type learningRoleLister struct {
	svc *catalogapp.Service
}

func (l learningRoleLister) AllRequirements(ctx context.Context) ([]learningdomain.RoleRequirements, error) {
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

// simSkillReader adapts learning skill state to sim's port.
type simSkillReader struct {
	svc *learningapp.Service
}

func (r simSkillReader) SkillScores(ctx context.Context, userID uuid.UUID) (map[uuid.UUID]float64, error) {
	states, err := r.svc.GetSkillState(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]float64, len(states))
	for _, st := range states {
		out[st.SkillID] = float64(st.Level) + st.Confidence
	}
	return out, nil
}

// ---- account export providers ----

type learningExportProvider struct{ store *learningpg.Store }

func (learningExportProvider) Name() string { return "learning" }

func (p learningExportProvider) Export(ctx context.Context, tx db.Tx, userID uuid.UUID) (any, error) {
	progress, err := p.store.Progress.ListTopicProgressByUser(ctx, tx, userID)
	if err != nil {
		return nil, err
	}
	return map[string]any{"topicProgress": progress}, nil
}

type evidenceExportProvider struct{ store *evidencepg.Store }

func (evidenceExportProvider) Name() string { return "evidence" }

func (p evidenceExportProvider) Export(ctx context.Context, tx db.Tx, userID uuid.UUID) (any, error) {
	items, err := p.store.ListEvidenceByStudent(ctx, tx, userID)
	if err != nil {
		return nil, err
	}
	confidence, err := p.store.ListStudentConfidence(ctx, tx, userID)
	if err != nil {
		return nil, err
	}
	settings, _ := p.store.GetProfileSettings(ctx, tx, userID)
	_ = settings
	return map[string]any{
		"evidenceItems":   items,
		"skillConfidence": confidence,
		"profileSettings": settings,
	}, nil
}

type mentoringExportProvider struct{ store *mentoringpg.Store }

func (mentoringExportProvider) Name() string { return "mentoring" }

func (p mentoringExportProvider) Export(ctx context.Context, _ db.Tx, userID uuid.UUID) (any, error) {
	bookings, err := p.store.ListBookingsForUser(ctx, userID, "", time.Time{}, uuid.Nil, false, 100)
	if err != nil {
		return nil, err
	}
	items, err := p.store.ListActionItemsForUser(ctx, userID, "", 100)
	if err != nil {
		return nil, err
	}
	return map[string]any{"bookings": bookings, "actionItems": items}, nil
}

type simExportProvider struct{ store *simpg.Store }

func (simExportProvider) Name() string { return "sim" }

func (p simExportProvider) Export(ctx context.Context, tx db.Tx, userID uuid.UUID) (any, error) {
	runs, err := p.store.ListReflectedRuns(ctx, tx, userID)
	if err != nil {
		return nil, err
	}
	fit, ok, err := p.store.GetCareerFit(ctx, tx, userID)
	if err != nil {
		return nil, err
	}
	out := map[string]any{"reflectedRuns": runs}
	if ok {
		out["careerFit"] = fit
	}
	return out, nil
}

type notifyExportProvider struct{ store *notifypg.Store }

func (notifyExportProvider) Name() string { return "notify" }

func (p notifyExportProvider) Export(ctx context.Context, tx db.Tx, userID uuid.UUID) (any, error) {
	notifications, err := p.store.ListNotifications(ctx, tx, userID, 0, 100)
	if err != nil {
		return nil, err
	}
	devices, err := p.store.ListDevices(ctx, tx, userID)
	if err != nil {
		return nil, err
	}
	prefs, err := p.store.ListPreferences(ctx, tx, userID)
	if err != nil {
		return nil, err
	}
	return map[string]any{"notifications": notifications, "devices": devices, "preferences": prefs}, nil
}

// identityExportEnqueuer adapts the River client to the identity app port.
type identityExportEnqueuer struct{ client *jobs.Client }

func (e identityExportEnqueuer) EnqueueExport(ctx context.Context, tx db.Tx, exportID, userID uuid.UUID) error {
	return identityjobs.EnqueueExport(ctx, e.client, tx, exportID, userID)
}
