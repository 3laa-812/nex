// Package app holds the notify use cases.
package app

import (
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// Config holds tunable notify settings.
type Config struct {
	// Retention is how long the sync log stays servable. Default 30 days.
	Retention time.Duration
	// PushDelay is the delay before a push when a socket is active. Default 10s.
	PushDelay time.Duration
	// AppURL is the public web origin used in email links.
	AppURL string
}

// Deps wires the service. Required: Tx, Store.
type Deps struct {
	Tx        db.TxRunner
	Store     Store
	Enqueuer  Enqueuer
	Learning  LearningPort
	Mission   MissionPort
	Sim       SimPort
	Directory Directory
	Publisher NotificationPublisher
	Socket    SocketChecker
	Push      PushSender
	Email     EmailSender
	Clock     func() time.Time
	IDs       func() uuid.UUID
	Config    Config
	Log       *slog.Logger
}

// Service implements the notify use cases.
type Service struct {
	tx        db.TxRunner
	store     Store
	enqueuer  Enqueuer
	learning  LearningPort
	mission   MissionPort
	sim       SimPort
	directory Directory
	publisher NotificationPublisher
	socket    SocketChecker
	push      PushSender
	email     EmailSender
	now       func() time.Time
	newID     func() uuid.UUID
	cfg       Config
	log       *slog.Logger
}

// New returns a Service. A missing Tx or Store panics: it is a wiring bug.
func New(d Deps) *Service {
	if d.Tx == nil || d.Store == nil {
		panic("notify: Tx and Store are required")
	}
	now := d.Clock
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	newID := d.IDs
	if newID == nil {
		newID = uuid.New
	}
	cfg := d.Config
	if cfg.Retention <= 0 {
		cfg.Retention = 30 * 24 * time.Hour
	}
	if cfg.PushDelay <= 0 {
		cfg.PushDelay = 10 * time.Second
	}
	if cfg.AppURL == "" {
		cfg.AppURL = "http://localhost:3000"
	}
	log := d.Log
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &Service{
		tx: d.Tx, store: d.Store, enqueuer: d.Enqueuer,
		learning: d.Learning, mission: d.Mission, sim: d.Sim,
		directory: d.Directory, publisher: d.Publisher, socket: d.Socket,
		push: d.Push, email: d.Email, now: now, newID: newID,
		cfg: cfg, log: log,
	}
}

// SetEnqueuer wires the delivery job enqueuer after construction.
func (s *Service) SetEnqueuer(e Enqueuer) { s.enqueuer = e }

// SetDeliveryChannels wires the best-effort delivery adapters.
func (s *Service) SetDeliveryChannels(p NotificationPublisher, sc SocketChecker, push PushSender, email EmailSender) {
	s.publisher = p
	s.socket = sc
	s.push = push
	s.email = email
}

// PushDelay returns the delay used between a socket delivery and a push.
func (s *Service) PushDelay() time.Duration { return s.cfg.PushDelay }
