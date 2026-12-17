// Command api serves the public REST API (/v1). See docs/AGENT_BACKEND_PROMPT.md.
package main

import (
	"context"
	"crypto/ed25519"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	cataloghttp "github.com/3laa-812/nex/backend/internal/modules/catalog/adapters/http"
	catalogpg "github.com/3laa-812/nex/backend/internal/modules/catalog/adapters/postgres"
	catalogapp "github.com/3laa-812/nex/backend/internal/modules/catalog/app"
	identityhttp "github.com/3laa-812/nex/backend/internal/modules/identity/adapters/http"
	identitypg "github.com/3laa-812/nex/backend/internal/modules/identity/adapters/postgres"
	identityprovider "github.com/3laa-812/nex/backend/internal/modules/identity/adapters/provider"
	identityapp "github.com/3laa-812/nex/backend/internal/modules/identity/app"
	identitydomain "github.com/3laa-812/nex/backend/internal/modules/identity/domain"
	learninghttp "github.com/3laa-812/nex/backend/internal/modules/learning/adapters/http"
	learningpg "github.com/3laa-812/nex/backend/internal/modules/learning/adapters/postgres"
	learningapp "github.com/3laa-812/nex/backend/internal/modules/learning/app"
	learningdomain "github.com/3laa-812/nex/backend/internal/modules/learning/domain"
	missionhttp "github.com/3laa-812/nex/backend/internal/modules/mission/adapters/http"
	missionpg "github.com/3laa-812/nex/backend/internal/modules/mission/adapters/postgres"
	missionapp "github.com/3laa-812/nex/backend/internal/modules/mission/app"
	missiondomain "github.com/3laa-812/nex/backend/internal/modules/mission/domain"
	simhttp "github.com/3laa-812/nex/backend/internal/modules/sim/adapters/http"
	simpg "github.com/3laa-812/nex/backend/internal/modules/sim/adapters/postgres"
	simapp "github.com/3laa-812/nex/backend/internal/modules/sim/app"
	"github.com/3laa-812/nex/backend/internal/platform/api"
	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/auth"
	"github.com/3laa-812/nex/backend/internal/platform/clock"
	"github.com/3laa-812/nex/backend/internal/platform/config"
	"github.com/3laa-812/nex/backend/internal/platform/db"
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
		KID:        cfg.AuthKID,
		Issuer:     cfg.AuthIssuer,
		Audience:   cfg.AuthAudience,
		TTL:        cfg.AuthAccessTTL,
	}, clock.System{}, ids.V7{})
	if err != nil {
		return fmt.Errorf("api: auth signer: %w", err)
	}
	verifier, err := auth.NewVerifier(auth.VerifierConfig{PublicKeys: pubKeys, Issuer: cfg.AuthIssuer, Audience: cfg.AuthAudience})
	if err != nil {
		return fmt.Errorf("api: auth verifier: %w", err)
	}

	redisClient := newRedisClient(cfg, log)
	defer func() {
		if redisClient != nil {
			_ = redisClient.Close()
		}
	}()
	limiter, err := newLimiter(cfg, log, redisClient)
	if err != nil {
		return err
	}

	// Flags are read from a snapshot that is refreshed in the background, so a
	// flag check never touches the database on the request path.
	flagManager := flags.NewManager(flags.NewPostgres(pool), flags.DefaultRefresh, log)
	var ticketIssuer *wsticket.Issuer
	if redisClient != nil {
		ticketIssuer = wsticket.NewIssuer(wsticket.NewRedisStore(redisClient), clock.System{})
	}

	txRunner := db.NewRunner(pool)
	store := identitypg.New()
	idSvc, err := identityapp.New(identityapp.Deps{
		Tx:        txRunner,
		Users:     store.Users,
		Roles:     store.Roles,
		Tokens:    store.Tokens,
		Profiles:  store.Profiles,
		Apps:      store.Applications,
		Events:    identitypg.NewEventAppender(),
		Signer:    signer,
		Provider:  newIdentityProvider(cfg),
		Audit:     identitypg.NewAuditor(),
		Flags:     flagResolver{manager: flagManager},
		WSTickets: ticketAdapter{issuer: ticketIssuer},
		Clock:     clock.System{},
		IDs:       ids.V7{},
		Config:    identityapp.Config{},
		Log:       log,
	})
	if err != nil {
		return fmt.Errorf("api: identity service: %w", err)
	}
	idHandler := identityhttp.New(log, idSvc)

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
		Tx:       txRunner,
		Store:    learningStore.Progress,
		Clock:    clock.System{},
		Roadmaps: learningRoadmapReader{svc: catalogSvc},
		Roles:    learningRoleReader{svc: catalogSvc},
	})
	learningHandler := learninghttp.New(log, learningSvc)

	simStore := simpg.NewStore(pool)
	simSkillProvider := simSkillReader{svc: learningSvc}
	simSvc := simapp.NewService(simStore, simStore, simSkillProvider)
	simHandler := simhttp.New(log, simSvc)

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

	var mediaHandler *mediaplatform.Handler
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

	ready := &httpx.Readiness{}
	deps := map[string]httpx.Pinger{"postgres": pool}
	if redisClient != nil {
		deps["redis"] = redisPinger{client: redisClient}
	}
	// Retried admin creates replay their first response instead of creating a
	// second draft.
	idemStore := idempotency.NewStore(pool, 0)
	return procrun.Notify(log, ready, cfg.ShutdownTimeout, func(ctx context.Context) error {
		_ = flagManager.Start(ctx)
		srv := httpx.NewServer(cfg.HTTPAddr, router(cfg, log, tel, ready, deps, jwks, limiter, verifier, idHandler, catalogHandler, learningHandler, simHandler, missionHandler, mediaHandler, idemStore))
		return httpx.Serve(ctx, log, srv, ready, cfg.ShutdownTimeout)
	})
}

func router(cfg config.Config, log *slog.Logger, tel *obs.Telemetry, ready *httpx.Readiness, deps map[string]httpx.Pinger, jwks *apigen.Jwks, limiter ratelimit.Limiter, verifier auth.TokenVerifier, idHandler *identityhttp.Handler, catalogHandler *cataloghttp.Handler, learningHandler *learninghttp.Handler, simHandler *simhttp.Handler, missionHandler *missionhttp.Handler, mediaHandler *mediaplatform.Handler, idem *idempotency.Store) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(httpx.Recoverer(log))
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
	}

	// chi requires every middleware before the first route, so the auth gate
	// and the metrics route stay in this order. Under the auth gate, the admin
	// CMS adds a role gate, and its two create routes add idempotent replay.
	authMW := auth.Middleware(verifier)
	adminMW := auth.RequireRoles("admin")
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

	r.Handle("/metrics", tel.Handler())

	srv := api.NewServer(log, ready, deps, jwks)
	srv.SetIdentity(idHandler)
	srv.SetCatalog(catalogHandler)
	srv.SetLearning(learningHandler)
	srv.SetSim(simHandler)
	srv.SetMission(missionHandler)
	if mediaHandler != nil {
		srv.SetUploads(mediaHandler)
	}
	srv.Mount(r)

	r.NotFound(func(w http.ResponseWriter, req *http.Request) {
		httpx.WriteProblem(w, req, httpx.ProblemNotFound)
	})
	return r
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

// redisPinger adapts the Redis client to httpx.Pinger for /readyz.
type redisPinger struct{ client *redis.Client }

func (p redisPinger) Ping(ctx context.Context) error { return p.client.Ping(ctx).Err() }

// flagResolver adapts the flags manager to the identity module's Flags port.
type flagResolver struct{ manager *flags.Manager }

func (f flagResolver) Resolve(ctx context.Context, userID uuid.UUID, roles []string, locale string) map[string]bool {
	return f.manager.Resolve(ctx, flags.Subject{UserID: userID.String(), Roles: roles, Locale: locale})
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

// newRedisClient returns the shared client. A failed ping is a warning only:
// the limiter falls back in process, and the ws ticket route answers 503.
func newRedisClient(cfg config.Config, log *slog.Logger) *redis.Client {
	opts, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		log.Warn("redis: bad url, connection features will fail", "err", err)
		return nil
	}
	client := redis.NewClient(opts)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		log.Warn("redis: not reachable, using in-process fallbacks", "err", err)
	}
	return client
}

// newLimiter builds the Redis limiter with an in-process fallback. With rate
// limiting disabled it returns nil, and no middleware is mounted.
func newLimiter(cfg config.Config, log *slog.Logger, client *redis.Client) (ratelimit.Limiter, error) {
	if !cfg.RateLimitEnabled {
		log.Warn("ratelimit: disabled by NEX_RATE_LIMIT_ENABLED")
		return nil, nil
	}
	if client == nil {
		log.Warn("ratelimit: no redis client, using the in-process limiter")
		return ratelimit.NewMemory(10_000, nil), nil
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
	if path := cfg.AuthPrivateKeyFile; path != "" {
		raw, err := os.ReadFile(path) // #nosec G304 -- operator-supplied config path
		if err != nil {
			return nil, nil, fmt.Errorf("api: read auth key: %w", err)
		}
		priv, err := auth.ParsePrivateKeyPEM(raw)
		if err != nil {
			return nil, nil, fmt.Errorf("api: auth key: %w", err)
		}
		return priv, map[string]ed25519.PublicKey{cfg.AuthKID: priv.Public().(ed25519.PublicKey)}, nil
	}
	pub, priv, err := auth.GenerateKey()
	if err != nil {
		return nil, nil, err
	}
	log.Warn("auth: using an ephemeral development key; set NEX_AUTH_PRIVATE_KEY_FILE to keep tokens valid across restarts")
	return priv, map[string]ed25519.PublicKey{cfg.AuthKID: pub}, nil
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

func isPublicPath(p string) bool {
	switch p {
	case "/healthz", "/readyz", "/metrics", "/v1/ping", "/.well-known/jwks.json":
		return true
	case "/v1/auth/exchange", "/v1/auth/refresh":
		return true
	case "/v1/tracks", "/v1/skills", "/v1/job-roles", "/v1/roadmaps":
		return true
	}
	// A single published roadmap is public too.
	if rest, ok := strings.CutPrefix(p, "/v1/roadmaps/"); ok && rest != "" && !strings.Contains(rest, "/") {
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
