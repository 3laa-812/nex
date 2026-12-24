// Command ws serves the realtime WebSocket gateway (/v1 and /ws). One
// connection per tab, ticket auth, room fan-out via Redis pub/sub. See backend
// design §12.
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http/pprof"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	roomspg "github.com/3laa-812/nex/backend/internal/modules/rooms/adapters/postgres"
	roomsapp "github.com/3laa-812/nex/backend/internal/modules/rooms/app"
	roomsdomain "github.com/3laa-812/nex/backend/internal/modules/rooms/domain"
	"github.com/3laa-812/nex/backend/internal/platform/clock"
	"github.com/3laa-812/nex/backend/internal/platform/config"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/httpx"
	"github.com/3laa-812/nex/backend/internal/platform/obs"
	procrun "github.com/3laa-812/nex/backend/internal/platform/run"
	"github.com/3laa-812/nex/backend/internal/platform/wsgateway"
	"github.com/3laa-812/nex/backend/internal/platform/wsticket"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "ws:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := obs.NewLogger(cfg.LogLevel, "ws")

	tel, err := obs.New("ws")
	if err != nil {
		return err
	}
	defer func() { _ = tel.Shutdown(context.Background()) }()

	ctx := context.Background()
	pool, err := db.Open(ctx, db.Options{
		URL:              cfg.DatabaseURL,
		MaxConns:         cfg.DBMaxConns,
		StatementTimeout: cfg.DBStatementTO,
		LockTimeout:      cfg.DBLockTO,
		AppName:          "nex-ws",
		Tracer:           tel,
	})
	if err != nil {
		return err
	}
	defer pool.Close()
	tel.RegisterPool(pool)

	redisOpts, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		return fmt.Errorf("ws: bad redis url: %w", err)
	}
	redisClient := redis.NewClient(redisOpts)
	defer func() { _ = redisClient.Close() }()
	pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	err = redisClient.Ping(pingCtx).Err()
	cancel()
	if err != nil {
		return fmt.Errorf("ws: redis is required for tickets and fan-out: %w", err)
	}

	roomsSvc := roomsapp.NewService(roomsapp.Deps{
		Tx:   db.NewRunner(pool),
		Repo: roomspg.NewStore(pool),
	})
	issuer := wsticket.NewIssuer(wsticket.NewRedisStore(redisClient), clock.System{})
	gateway := wsgateway.NewGateway(wsgateway.Options{
		Log:            log,
		Rooms:          roomPort{svc: roomsSvc},
		Tickets:        issuer,
		Bus:            wsgateway.NewRedisBus(redisClient),
		Presence:       wsgateway.NewRedisPresence(redisClient),
		Online:         wsgateway.NewRedisOnline(redisClient),
		OriginPatterns: cfg.CORSAllowedOrigins,
		OnConnect:      tel.WSConnected,
		OnDisconnect:   tel.WSDisconnected,
	})

	ready := &httpx.Readiness{}
	r := chi.NewRouter()
	r.Use(middleware.RequestID, httpx.Recoverer(log), httpx.SecurityHeaders)
	r.Use(tel.Middleware)
	r.Get("/healthz", httpx.Healthz)
	r.Get("/readyz", httpx.Readyz(ready, map[string]httpx.Pinger{
		"postgres": dbPinger{pool: pool},
		"redis":    redisPinger{client: redisClient},
	}))
	r.Get("/v1", gateway.ServeHTTP)
	r.Get("/ws", gateway.ServeHTTP)

	services := []procrun.Service{
		func(ctx context.Context) error {
			srv := httpx.NewServer(cfg.WSAddr, r)
			srv.WriteTimeout = 0 // long-lived connections; per-message deadlines instead
			errCh := make(chan error, 1)
			go func() { errCh <- httpx.Serve(ctx, log, srv, ready, cfg.ShutdownTimeout) }()
			select {
			case err := <-errCh:
				return err
			case <-ctx.Done():
				// Ask clients to reconnect with a jittered delay, then let the
				// HTTP shutdown finish once every handler has returned.
				gateway.Drain()
				serveErr := <-errCh
				gateway.Wait()
				return procrun.IgnoreCancel(serveErr)
			}
		},
		func(ctx context.Context) error {
			// Internal-only listener: metrics and pprof.
			ir := chi.NewRouter()
			ir.Handle("/metrics", tel.Handler())
			ir.HandleFunc("/debug/pprof/", pprof.Index)
			ir.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
			ir.HandleFunc("/debug/pprof/profile", pprof.Profile)
			ir.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
			ir.HandleFunc("/debug/pprof/trace", pprof.Trace)
			return httpx.Serve(ctx, log, httpx.NewServer(cfg.OpsAddr, ir), ready, cfg.ShutdownTimeout)
		},
	}
	return procrun.Notify(log, ready, cfg.ShutdownTimeout, services...)
}

// roomPort adapts the rooms app service to the gateway port.
type roomPort struct{ svc *roomsapp.Service }

func (p roomPort) IsMember(ctx context.Context, roomID, userID uuid.UUID) (bool, error) {
	return p.svc.IsMember(ctx, roomID, userID)
}

func (p roomPort) SendMessage(ctx context.Context, authorID, roomID uuid.UUID, kind, body string, clientID uuid.UUID) (wsgateway.Message, error) {
	m, err := p.svc.SendMessage(ctx, authorID, roomID, roomsdomain.MessageKind(kind), body, clientID)
	if err != nil {
		return wsgateway.Message{}, mapRoomsError(err)
	}
	return toGatewayMessage(m), nil
}

func (p roomPort) ListMessages(ctx context.Context, callerID, roomID uuid.UUID, afterSeq int64, limit int) ([]wsgateway.Message, error) {
	msgs, err := p.svc.ListMessages(ctx, callerID, roomID, afterSeq, limit)
	if err != nil {
		return nil, mapRoomsError(err)
	}
	out := make([]wsgateway.Message, 0, len(msgs))
	for _, m := range msgs {
		out = append(out, toGatewayMessage(m))
	}
	return out, nil
}

func toGatewayMessage(m roomsdomain.Message) wsgateway.Message {
	return wsgateway.Message{
		ID:        m.ID,
		RoomID:    m.RoomID,
		Seq:       m.Seq,
		AuthorID:  m.AuthorID,
		Kind:      string(m.Kind),
		Body:      m.Body,
		ClientID:  m.ClientID,
		CreatedAt: m.CreatedAt,
	}
}

func mapRoomsError(err error) error {
	switch {
	case errors.Is(err, roomsdomain.ErrNotMember), errors.Is(err, roomsdomain.ErrMuted):
		return wsgateway.ErrForbidden
	case errors.Is(err, roomsdomain.ErrInvalidMessage), errors.Is(err, roomsdomain.ErrInvalidRoom):
		return wsgateway.ErrInvalidMessage
	case errors.Is(err, roomsdomain.ErrRoomNotFound):
		return wsgateway.ErrRoomNotFound
	default:
		return err
	}
}

type dbPinger struct {
	pool interface{ Ping(context.Context) error }
}

func (p dbPinger) Ping(ctx context.Context) error { return p.pool.Ping(ctx) }

type redisPinger struct{ client *redis.Client }

func (p redisPinger) Ping(ctx context.Context) error { return p.client.Ping(ctx).Err() }
