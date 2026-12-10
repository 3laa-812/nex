// Command api serves the public REST API (/v1). See docs/AGENT_BACKEND_PROMPT.md.
package main

import (
	"context"
	"crypto/ed25519"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/redis/go-redis/v9"

	identityhttp "github.com/3laa-812/nex/backend/internal/modules/identity/adapters/http"
	identitypg "github.com/3laa-812/nex/backend/internal/modules/identity/adapters/postgres"
	identityprovider "github.com/3laa-812/nex/backend/internal/modules/identity/adapters/provider"
	identityapp "github.com/3laa-812/nex/backend/internal/modules/identity/app"
	"github.com/3laa-812/nex/backend/internal/platform/api"
	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
	"github.com/3laa-812/nex/backend/internal/platform/auth"
	"github.com/3laa-812/nex/backend/internal/platform/clock"
	"github.com/3laa-812/nex/backend/internal/platform/config"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/httpx"
	"github.com/3laa-812/nex/backend/internal/platform/ids"
	"github.com/3laa-812/nex/backend/internal/platform/obs"
	"github.com/3laa-812/nex/backend/internal/platform/ratelimit"
	procrun "github.com/3laa-812/nex/backend/internal/platform/run"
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

	txRunner := db.NewRunner(pool)
	store := identitypg.New()
	idSvc, err := identityapp.New(identityapp.Deps{
		Tx:       txRunner,
		Users:    store.Users,
		Roles:    store.Roles,
		Tokens:   store.Tokens,
		Profiles: store.Profiles,
		Apps:     store.Applications,
		Events:   identitypg.NewEventAppender(),
		Signer:   signer,
		Provider: identityprovider.Noop{},
		Audit:    identitypg.NewAuditor(),
		Clock:    clock.System{},
		IDs:      ids.V7{},
		Config:   identityapp.Config{},
		Log:      log,
	})
	if err != nil {
		return fmt.Errorf("api: identity service: %w", err)
	}
	idHandler := identityhttp.New(log, idSvc)

	limiter, redisClient, err := newLimiter(cfg, log)
	if err != nil {
		return err
	}
	if redisClient != nil {
		defer func() { _ = redisClient.Close() }()
	}

	ready := &httpx.Readiness{}
	deps := map[string]httpx.Pinger{"postgres": pool}
	if redisClient != nil {
		deps["redis"] = redisPinger{client: redisClient}
	}
	return procrun.Notify(log, ready, cfg.ShutdownTimeout, func(ctx context.Context) error {
		srv := httpx.NewServer(cfg.HTTPAddr, router(cfg, log, tel, ready, deps, jwks, limiter, verifier, idHandler))
		return httpx.Serve(ctx, log, srv, ready, cfg.ShutdownTimeout)
	})
}

func router(cfg config.Config, log *slog.Logger, tel *obs.Telemetry, ready *httpx.Readiness, deps map[string]httpx.Pinger, jwks *apigen.Jwks, limiter ratelimit.Limiter, verifier auth.TokenVerifier, idHandler *identityhttp.Handler) http.Handler {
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

	r.Handle("/metrics", tel.Handler())

	authMW := auth.Middleware(verifier)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if isPublicPath(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}
			authMW(next).ServeHTTP(w, r)
		})
	})

	srv := api.NewServer(log, ready, deps, jwks)
	srv.SetIdentity(idHandler)
	srv.Mount(r)

	r.NotFound(func(w http.ResponseWriter, req *http.Request) {
		httpx.WriteProblem(w, req, httpx.ProblemNotFound)
	})
	return r
}

// redisPinger adapts the Redis client to httpx.Pinger for /readyz.
type redisPinger struct{ client *redis.Client }

func (p redisPinger) Ping(ctx context.Context) error { return p.client.Ping(ctx).Err() }

// newLimiter builds the Redis limiter with an in-process fallback. With rate
// limiting disabled it returns nil, and no middleware is mounted.
func newLimiter(cfg config.Config, log *slog.Logger) (ratelimit.Limiter, *redis.Client, error) {
	if !cfg.RateLimitEnabled {
		log.Warn("ratelimit: disabled by NEX_RATE_LIMIT_ENABLED")
		return nil, nil, nil
	}
	opts, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		return nil, nil, fmt.Errorf("api: redis url: %w", err)
	}
	client := redis.NewClient(opts)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		// Keep serving: the guarded limiter falls back to in-process buckets.
		log.Warn("ratelimit: redis is not reachable, using the in-process fallback", "err", err)
	}
	guarded := &ratelimit.Guarded{
		Primary:  ratelimit.NewRedis(client, nil),
		Fallback: ratelimit.NewMemory(10_000, nil),
		OnError: func(err error) {
			log.Debug("ratelimit: redis check failed, using fallback", "err", err)
		},
	}
	return guarded, client, nil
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

func isPublicPath(p string) bool {
	switch p {
	case "/healthz", "/readyz", "/metrics", "/v1/ping", "/.well-known/jwks.json":
		return true
	}
	if p == "/v1/auth/exchange" || p == "/v1/auth/refresh" {
		return true
	}
	return false
}
