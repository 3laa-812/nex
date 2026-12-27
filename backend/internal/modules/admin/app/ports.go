// Package app provides admin support.
package app

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/admin/domain"
	"github.com/3laa-812/nex/backend/internal/platform/audit"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/flags"
)

// ReportRepository is part of the admin module.
type ReportRepository interface {
	Insert(ctx context.Context, tx db.Tx, r domain.Report) error
	Get(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.Report, error)
	List(ctx context.Context, tx db.Tx, state *string, limit int, cursorCreated *time.Time, cursorID *uuid.UUID) ([]domain.Report, error)
	UpdateState(ctx context.Context, tx db.Tx, id uuid.UUID, state domain.ReportState, handledBy *uuid.UUID, handledAt *time.Time) error
}

// IdentityPort is part of the admin module.
type IdentityPort interface {
	SuspendUser(ctx context.Context, userID uuid.UUID) error
	SuspendUserWithReason(ctx context.Context, actorID, userID uuid.UUID, reason string) error
	ReactivateUser(ctx context.Context, actorID, userID uuid.UUID, reason string) error
	GrantRole(ctx context.Context, actorID, targetUserID uuid.UUID, role, reason string) error
	RevokeRole(ctx context.Context, actorID, targetUserID uuid.UUID, role, reason string) error
}

// RoomPort is part of the admin module.
type RoomPort interface {
	CloseRoom(ctx context.Context, roomID uuid.UUID) error
}

// FlagReader is part of the admin module.
type FlagReader interface {
	List(ctx context.Context) ([]flags.Flag, error)
}

// FlagWriter is part of the admin module.
type FlagWriter interface {
	Upsert(ctx context.Context, f flags.Flag) error
}

// TxRunner is part of the admin module.
type TxRunner interface {
	Run(ctx context.Context, fn func(ctx context.Context, tx db.Tx) error) error
}

// AuditReader is part of the admin module.
type AuditReader interface {
	List(ctx context.Context, tx db.Tx, limit int, cursorCreated *time.Time, cursorID *uuid.UUID) ([]audit.Entry, error)
}
