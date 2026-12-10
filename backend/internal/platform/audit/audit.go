// Package audit writes the append-only audit log (backend design §5, domain
// rules §13). Every admin or privileged action calls Record inside its own
// transaction, so the action and its audit row commit together or not at all.
package audit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/3laa-812/nex/backend/internal/platform/db"
	platformdb "github.com/3laa-812/nex/backend/internal/platform/db/gen"
	"github.com/3laa-812/nex/backend/internal/platform/ids"
)

// ErrInvalidEntry is returned before the database when an entry is malformed.
var ErrInvalidEntry = errors.New("audit: invalid entry")

// Entry is one audited action. ActorID is nil for system actions. TargetType
// and TargetID describe what the action changed and may both be nil for
// actions with no single target.
type Entry struct {
	ID         uuid.UUID
	ActorID    *uuid.UUID
	Action     string
	TargetType string
	TargetID   *uuid.UUID
	Meta       map[string]any
	// CreatedAt defaults to now() when zero. Tests set it to place a row in a
	// known partition.
	CreatedAt time.Time
}

// Validate checks the entry before it reaches the database.
func (e Entry) Validate() error {
	switch {
	case strings.TrimSpace(e.Action) == "":
		return fmt.Errorf("%w: action is required", ErrInvalidEntry)
	case e.TargetID != nil && strings.TrimSpace(e.TargetType) == "":
		return fmt.Errorf("%w: target type is required with a target id", ErrInvalidEntry)
	}
	return nil
}

// Appender inserts audit rows. It is stateless and safe to share.
type Appender struct {
	newID func() uuid.UUID
}

// NewAppender returns an Appender that mints a row id when none is given.
func NewAppender() *Appender { return &Appender{newID: ids.New} }

// Record writes one row inside tx.
func (a *Appender) Record(ctx context.Context, tx db.Tx, e Entry) error {
	if err := e.Validate(); err != nil {
		return err
	}
	if e.ID == uuid.Nil {
		e.ID = a.newID()
	}
	meta := e.Meta
	if meta == nil {
		meta = map[string]any{}
	}
	raw, err := json.Marshal(meta)
	if err != nil {
		return fmt.Errorf("audit: marshal meta for %s: %w", e.Action, err)
	}
	params := platformdb.InsertAuditEntryParams{
		ID:      e.ID,
		ActorID: e.ActorID,
		Action:  e.Action,
		Meta:    raw,
	}
	if e.TargetType != "" {
		params.TargetType = &e.TargetType
	}
	params.TargetID = e.TargetID
	if !e.CreatedAt.IsZero() {
		params.CreatedAt = pgtype.Timestamptz{Time: e.CreatedAt.UTC(), Valid: true}
	}
	if err := platformdb.New(tx).InsertAuditEntry(ctx, params); err != nil {
		return fmt.Errorf("audit: record %s: %w", e.Action, err)
	}
	return nil
}
