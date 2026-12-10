package flags

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	platformdb "github.com/3laa-812/nex/backend/internal/platform/db/gen"
)

// DefaultRefresh is the polling interval from the design.
const DefaultRefresh = 15 * time.Second

// Provider resolves flags for a subject. Every caller depends on this
// interface, never on the store.
type Provider interface {
	Bool(ctx context.Context, key string, s Subject, def bool) bool
	Resolve(ctx context.Context, s Subject) map[string]bool
}

// Loader reads every flag. Postgres implements it; tests use a stub.
type Loader interface {
	List(ctx context.Context) ([]Flag, error)
}

// Postgres loads the flag table for a snapshot.
type Postgres struct {
	pool *pgxpool.Pool
}

// NewPostgres returns a loader over platform.flags.
func NewPostgres(pool *pgxpool.Pool) *Postgres { return &Postgres{pool: pool} }

// List reads the whole table. It is intentionally one query: the table is
// small and a snapshot must be consistent.
func (p *Postgres) List(ctx context.Context) ([]Flag, error) {
	rows, err := platformdb.New(p.pool).ListFlags(ctx)
	if err != nil {
		return nil, fmt.Errorf("flags: list: %w", err)
	}
	out := make([]Flag, 0, len(rows))
	for _, row := range rows {
		rules, err := ParseRules(row.Rules)
		if err != nil {
			return nil, fmt.Errorf("flags: %q: %w", row.Key, err)
		}
		f := Flag{
			Key:        row.Key,
			Kind:       row.Kind,
			Enabled:    row.Enabled,
			RolloutBPS: int(row.RolloutBps),
			Rules:      rules,
			Owner:      row.Owner,
			Version:    int(row.Version),
			UpdatedAt:  row.UpdatedAt,
		}
		if row.ExpiresAt.Valid {
			expires := row.ExpiresAt.Time
			f.ExpiresAt = &expires
		}
		if err := f.Validate(); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, nil
}

// Snapshot is an immutable view of every flag at one version. Readers never
// block a refresh: the manager swaps a pointer.
type Snapshot struct {
	flags    map[string]Flag
	version  int64
	loadedAt time.Time
}

// NewSnapshot builds a snapshot and rejects duplicate keys.
func NewSnapshot(list []Flag, loadedAt time.Time) (*Snapshot, error) {
	s := &Snapshot{flags: make(map[string]Flag, len(list)), loadedAt: loadedAt}
	for _, f := range list {
		if err := f.Validate(); err != nil {
			return nil, err
		}
		if _, dup := s.flags[f.Key]; dup {
			return nil, fmt.Errorf("flags: duplicate key %q", f.Key)
		}
		s.flags[f.Key] = f
		if v := int64(f.Version); v > s.version {
			s.version = v
		}
	}
	return s, nil
}

// Lookup returns one flag.
func (s *Snapshot) Lookup(key string) (Flag, bool) {
	f, ok := s.flags[key]
	return f, ok
}

// Len is the number of flags.
func (s *Snapshot) Len() int { return len(s.flags) }

// Version is the highest row version in the snapshot.
func (s *Snapshot) Version() int64 { return s.version }

// Manager keeps the snapshot fresh. A failed load keeps the previous snapshot,
// so a database blip degrades to the last known behaviour, never to an error.
// When no snapshot loaded yet, Bool returns the caller's safe default.
type Manager struct {
	loader   Loader
	interval time.Duration
	log      *slog.Logger
	now      func() time.Time

	snap atomic.Pointer[Snapshot]

	refresh chan struct{}
	lastMu  sync.Mutex
	lastErr error
}

// NewManager returns a manager. An interval of zero uses DefaultRefresh.
func NewManager(loader Loader, interval time.Duration, log *slog.Logger) *Manager {
	if interval <= 0 {
		interval = DefaultRefresh
	}
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &Manager{
		loader:   loader,
		interval: interval,
		log:      log,
		now:      time.Now,
		refresh:  make(chan struct{}, 1),
	}
}

// Start loads the snapshot once and then polls until ctx ends. It returns when
// the first load finishes, not when polling stops, so a slow database cannot
// block startup for long.
func (m *Manager) Start(ctx context.Context) error {
	if err := m.Refresh(ctx); err != nil {
		m.log.Error("flags: first load failed, callers get their safe defaults", "err", err)
	}
	go m.loop(ctx)
	return nil
}

// Refresh reloads every flag. On error the previous snapshot stays in place.
func (m *Manager) Refresh(ctx context.Context) error {
	list, err := m.loader.List(ctx)
	if err != nil {
		m.recordError(err)
		return err
	}
	snap, err := NewSnapshot(list, m.now().UTC())
	if err != nil {
		m.recordError(err)
		return err
	}
	prev := m.snap.Load()
	m.snap.Store(snap)
	m.recordError(nil)
	if prev == nil || prev.version != snap.version {
		m.log.Info("flags: snapshot loaded", "flags", snap.Len(), "version", snap.version)
	}
	return nil
}

// Invalidate asks for an immediate reload, for example after an admin write.
// It never blocks and coalesces repeated calls.
func (m *Manager) Invalidate() {
	select {
	case m.refresh <- struct{}{}:
	default:
	}
}

// Version is the last loaded snapshot version. Zero means nothing loaded yet.
func (m *Manager) Version() int64 {
	if s := m.snap.Load(); s != nil {
		return s.version
	}
	return 0
}

// Bool resolves one flag, using def when the flag is unknown, expired, or no
// snapshot has loaded yet.
func (m *Manager) Bool(_ context.Context, key string, s Subject, def bool) bool {
	snap := m.snap.Load()
	if snap == nil {
		return def
	}
	f, ok := snap.Lookup(key)
	if !ok {
		return def
	}
	return f.Evaluate(s, m.now(), def)
}

// Resolve returns every flag value for a subject, which is what the bootstrap
// endpoint sends to the client. Rules never leave the server.
func (m *Manager) Resolve(_ context.Context, s Subject) map[string]bool {
	out := make(map[string]bool)
	snap := m.snap.Load()
	if snap == nil {
		return out
	}
	now := m.now()
	for key, f := range snap.flags {
		out[key] = f.Evaluate(s, now, false)
	}
	return out
}

// LastError is the most recent load error, cleared by a successful load.
func (m *Manager) LastError() error {
	m.lastMu.Lock()
	defer m.lastMu.Unlock()
	return m.lastErr
}

func (m *Manager) recordError(err error) {
	m.lastMu.Lock()
	m.lastErr = err
	m.lastMu.Unlock()
}

func (m *Manager) loop(ctx context.Context) {
	ticker := time.NewTicker(m.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		case <-m.refresh:
		}
		if err := m.Refresh(ctx); err != nil {
			m.log.Warn("flags: refresh failed, keeping the previous snapshot", "err", err)
		}
	}
}
