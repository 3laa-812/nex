package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/identity/app"
	"github.com/3laa-812/nex/backend/internal/platform/audit"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// Auditor adapts platform audit.Appender to app.Auditor.
type Auditor struct {
	inner *audit.Appender
}

// NewAuditor returns an Auditor.
func NewAuditor() *Auditor { return &Auditor{inner: audit.NewAppender()} }

// Record implements app.Auditor.
func (a *Auditor) Record(ctx context.Context, tx db.Tx, e app.AuditEntry) error {
	actor := e.ActorID
	var actorPtr *uuid.UUID
	if actor != uuid.Nil {
		v := actor
		actorPtr = &v
	}
	var targetPtr *uuid.UUID
	if e.TargetID != uuid.Nil {
		v := e.TargetID
		targetPtr = &v
	}
	return a.inner.Record(ctx, tx, audit.Entry{
		ActorID:    actorPtr,
		Action:     e.Action,
		TargetType: e.TargetType,
		TargetID:   targetPtr,
		Meta:       e.Meta,
	})
}
