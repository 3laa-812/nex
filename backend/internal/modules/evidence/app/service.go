// Package app is the evidence use cases.
package app

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/evidence/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// Repository stores and reads ledger rows inside the caller's transaction.
// The postgres adapter implements it.
type Repository interface {
	InsertItem(ctx context.Context, tx db.Tx, item domain.Item) (domain.Item, error)
}

// PeerReader answers peer-review eligibility questions from the evidence
// ledger. The postgres adapter implements it.
type PeerReader interface {
	EligiblePeers(ctx context.Context, tx db.Tx, skillIDs []uuid.UUID, limit int) ([]uuid.UUID, error)
}

// EventAppender appends a domain event inside the caller's transaction.
type EventAppender interface {
	Append(ctx context.Context, tx db.Tx, e Event) error
}

// Event is the subset of the platform envelope the evidence module fills in.
type Event struct {
	ID          uuid.UUID
	Type        string
	Version     int
	OccurredAt  time.Time
	Aggregate   string
	AggregateID uuid.UUID
	AggVersion  int
	Data        []byte
	TraceID     string
}

// Clock is the time source.
type Clock interface {
	Now() time.Time
}

// IDGenerator mints UUIDv7 identifiers.
type IDGenerator interface {
	New() uuid.UUID
}

// Options wires a Service.
type Options struct {
	Tx         db.TxRunner
	Repo       Repository
	Peers      PeerReader
	Confidence ConfidenceRepository
	Identity   IdentityReader
	Skills     SkillReader
	Events     EventAppender
	Clock      Clock
	IDs        IDGenerator
}

// Service implements the evidence use cases.
type Service struct {
	opts Options
}

// NewService creates a Service.
func NewService(opts Options) *Service {
	return &Service{opts: opts}
}

func (s *Service) now() time.Time {
	if s.opts.Clock != nil {
		return s.opts.Clock.Now().UTC()
	}
	return time.Now().UTC()
}

func (s *Service) newID() uuid.UUID {
	if s.opts.IDs != nil {
		return s.opts.IDs.New()
	}
	return uuid.New()
}

// EligiblePeers returns users with a verified evidence item at level 2 or
// more in any of the given skills (any skill when none are given). It is the
// verify module's peer-review eligibility port.
func (s *Service) EligiblePeers(ctx context.Context, tx db.Tx, skillIDs []uuid.UUID, limit int) ([]uuid.UUID, error) {
	if s.opts.Peers == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "internal_error", "evidence peers are not configured", nil)
	}
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	return s.opts.Peers.EligiblePeers(ctx, tx, skillIDs, limit)
}

// Translate maps domain errors to transport errors.
func Translate(err error) error {
	if err == nil {
		return nil
	}
	var ae *apperr.Error
	if errors.As(err, &ae) {
		return err
	}
	switch {
	case errors.Is(err, domain.ErrKindInvalid), errors.Is(err, domain.ErrLevelInvalid):
		return apperr.BadRequest("invalid evidence")
	case errors.Is(err, domain.ErrStudentFailed), errors.Is(err, domain.ErrSkillFailed),
		errors.Is(err, domain.ErrContentFailed):
		return apperr.Wrap(apperr.KindValidation, "bad_request", "the evidence record is incomplete", err)
	default:
		return apperr.Wrap(apperr.KindInternal, "internal_error", "the evidence record failed", err)
	}
}
