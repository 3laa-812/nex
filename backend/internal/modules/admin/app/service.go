// Package app provides admin support.
package app

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/admin/domain"
	"github.com/3laa-812/nex/backend/internal/platform/audit"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/flags"
	"github.com/3laa-812/nex/backend/internal/platform/ids"
)

// Deps is part of the admin module.
type Deps struct {
	Tx          TxRunner
	Reports     ReportRepository
	Identity    IdentityPort
	Rooms       RoomPort
	Flags       FlagReader
	FlagWriter  FlagWriter
	FlagManager *flags.Manager
	Audit       *audit.Appender
	AuditReader AuditReader
	Analytics   AnalyticsPort
	Clock       interface{ Now() time.Time }
	IDs         interface{ New() uuid.UUID }
}

// Service is part of the admin module.
type Service struct {
	tx          TxRunner
	reports     ReportRepository
	identity    IdentityPort
	rooms       RoomPort
	flags       FlagReader
	flagWriter  FlagWriter
	flagManager *flags.Manager
	audit       *audit.Appender
	auditReader AuditReader
	analytics   AnalyticsPort
	clock       interface{ Now() time.Time }
	ids         interface{ New() uuid.UUID }
}

// NewService is part of the admin module.
func NewService(d Deps) *Service {
	if d.Clock == nil {
		d.Clock = clockSystem{}
	}
	if d.IDs == nil {
		d.IDs = ids.V7{}
	}
	if d.Audit == nil {
		d.Audit = audit.NewAppender()
	}
	return &Service{
		tx:          d.Tx,
		reports:     d.Reports,
		identity:    d.Identity,
		rooms:       d.Rooms,
		flags:       d.Flags,
		flagWriter:  d.FlagWriter,
		flagManager: d.FlagManager,
		audit:       d.Audit,
		auditReader: d.AuditReader,
		analytics:   d.Analytics,
		clock:       d.Clock,
		ids:         d.IDs,
	}
}

type clockSystem struct{}

// Now implements the admin operation.
func (clockSystem) Now() time.Time { return time.Now().UTC() }

// CreateReport implements the admin operation.
func (s *Service) CreateReport(ctx context.Context, reporterID uuid.UUID, targetType string, targetID uuid.UUID, reason string, details *string) (domain.Report, error) {
	if !domain.ReportTargetValid(targetType) {
		return domain.Report{}, fmt.Errorf("invalid target type")
	}
	rep := domain.Report{
		ID:         s.ids.New(),
		ReporterID: reporterID,
		TargetType: domain.ReportTargetType(targetType),
		TargetID:   targetID,
		Reason:     reason,
		Details:    details,
		State:      domain.ReportOpen,
		CreatedAt:  s.clock.Now().UTC(),
	}
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		if err := s.reports.Insert(ctx, tx, rep); err != nil {
			return err
		}
		actor := reporterID
		return s.audit.Record(ctx, tx, audit.Entry{
			ActorID:    &actor,
			Action:     "report.created",
			TargetType: "report",
			TargetID:   &rep.ID,
			Meta:       map[string]any{"targetType": targetType, "targetId": targetID, "reason": reason},
			CreatedAt:  rep.CreatedAt,
		})
	})
	if err != nil {
		return domain.Report{}, err
	}
	return rep, nil
}

// ListReports implements the admin operation.
func (s *Service) ListReports(ctx context.Context, state *string, limit int, cursorCreated *time.Time, cursorID *uuid.UUID) ([]domain.Report, error) {
	var tx db.Tx
	// List without transaction is okay; but repo needs tx. Use a no-op? We'll require tx from runner?
	_ = tx
	// We don't have a tx here; create one via runner? Simpler: run in read tx.
	var out []domain.Report
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		res, err := s.reports.List(ctx, tx, state, limit, cursorCreated, cursorID)
		if err != nil {
			return err
		}
		out = res
		return nil
	})
	return out, err
}

// GetReport implements the admin operation.
func (s *Service) GetReport(ctx context.Context, id uuid.UUID) (domain.Report, error) {
	var out domain.Report
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		r, err := s.reports.Get(ctx, tx, id)
		if err != nil {
			return err
		}
		out = r
		return nil
	})
	return out, err
}

// ResolveReport implements the admin operation.
func (s *Service) ResolveReport(ctx context.Context, id, actorID uuid.UUID, action domain.ResolveAction, note *string) (domain.Report, error) {
	var out domain.Report
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		rep, err := s.reports.Get(ctx, tx, id)
		if err != nil {
			return err
		}
		now := s.clock.Now().UTC()
		switch action {
		case domain.ActionReview:
			rep.State = domain.ReportReviewing
		case domain.ActionDismiss:
			rep.State = domain.ReportDismissed
		case domain.ActionSuspendUser:
			if s.identity != nil {
				if err := s.identity.SuspendUser(ctx, rep.TargetID); err != nil {
					return err
				}
			}
			rep.State = domain.ReportActioned
		case domain.ActionCloseRoom:
			if s.rooms != nil {
				if err := s.rooms.CloseRoom(ctx, rep.TargetID); err != nil {
					return err
				}
			}
			rep.State = domain.ReportActioned
		}
		if err := s.reports.UpdateState(ctx, tx, id, rep.State, &actorID, &now); err != nil {
			return err
		}
		rep.HandledBy = &actorID
		rep.HandledAt = &now
		meta := map[string]any{"action": string(action)}
		if note != nil {
			meta["note"] = *note
		}
		if err := s.audit.Record(ctx, tx, audit.Entry{
			ActorID:    &actorID,
			Action:     "report.resolved",
			TargetType: "report",
			TargetID:   &id,
			Meta:       meta,
			CreatedAt:  now,
		}); err != nil {
			return err
		}
		out = rep
		return nil
	})
	return out, err
}

// ListFlags implements the admin operation.
func (s *Service) ListFlags(ctx context.Context) ([]flags.Flag, error) {
	if s.flags == nil {
		return nil, nil
	}
	return s.flags.List(ctx)
}

// UpdateFlag implements the admin operation.
func (s *Service) UpdateFlag(ctx context.Context, actorID uuid.UUID, key string, f flags.Flag) (flags.Flag, error) {
	var out flags.Flag
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		// read existing
		existing, err := findFlag(ctx, s.flags, key)
		if err != nil {
			// Allow creating a new flag through PUT.
			existing = flags.Flag{Key: key, Kind: "ops", Owner: "admin", Enabled: false, RolloutBPS: 10000}
		}
		// merge
		if f.Kind != "" {
			existing.Kind = f.Kind
		}
		existing.Enabled = f.Enabled
		// rollout default? use provided
		existing.RolloutBPS = f.RolloutBPS
		if f.Rules != nil {
			existing.Rules = f.Rules
		}
		if f.Owner != "" {
			existing.Owner = f.Owner
		}
		if f.ExpiresAt != nil {
			existing.ExpiresAt = f.ExpiresAt
		}
		if err := s.flagWriter.Upsert(ctx, existing); err != nil {
			return err
		}
		if s.flagManager != nil {
			// Refresh synchronously so admin writes take effect immediately.
			if err := s.flagManager.Refresh(ctx); err != nil {
				s.flagManager.Invalidate()
			}
		}
		if err := s.audit.Record(ctx, tx, audit.Entry{
			ActorID:    &actorID,
			Action:     "flag.updated",
			TargetType: "flag",
			TargetID:   nil,
			Meta:       map[string]any{"key": key},
			CreatedAt:  s.clock.Now().UTC(),
		}); err != nil {
			return err
		}
		out = existing
		return nil
	})
	// refresh flag from loader to get version/updated_at
	if err == nil && s.flags != nil {
		list, err2 := s.flags.List(ctx)
		if err2 == nil {
			for _, fl := range list {
				if fl.Key == key {
					out = fl
				}
			}
		}
	}
	return out, err
}

func findFlag(ctx context.Context, loader FlagReader, key string) (flags.Flag, error) {
	list, err := loader.List(ctx)
	if err != nil {
		return flags.Flag{}, err
	}
	for _, f := range list {
		if f.Key == key {
			return f, nil
		}
	}
	return flags.Flag{}, domain.ErrFlagNotFound
}

// ListAudit implements the admin operation.
func (s *Service) ListAudit(ctx context.Context, limit int, cursorCreated *time.Time, cursorID *uuid.UUID) ([]audit.Entry, error) {
	var out []audit.Entry
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		if s.auditReader == nil {
			return nil
		}
		res, err := s.auditReader.List(ctx, tx, limit, cursorCreated, cursorID)
		if err != nil {
			return err
		}
		out = res
		return nil
	})
	return out, err
}

// GrantRole grants an admin or reviewer role through identity governance (D-02, D-03).
func (s *Service) GrantRole(ctx context.Context, actorID, targetUserID uuid.UUID, role, reason string) error {
	if s.identity == nil {
		return fmt.Errorf("identity port is not configured")
	}
	return s.identity.GrantRole(ctx, actorID, targetUserID, role, reason)
}

// RevokeRole revokes an admin or reviewer role through identity governance (D-02, D-03).
func (s *Service) RevokeRole(ctx context.Context, actorID, targetUserID uuid.UUID, role, reason string) error {
	if s.identity == nil {
		return fmt.Errorf("identity port is not configured")
	}
	return s.identity.RevokeRole(ctx, actorID, targetUserID, role, reason)
}

// SuspendUserWithReason suspends a user with mandatory reason (D-06).
func (s *Service) SuspendUserWithReason(ctx context.Context, actorID, userID uuid.UUID, reason string) error {
	if s.identity == nil {
		return fmt.Errorf("identity port is not configured")
	}
	return s.identity.SuspendUserWithReason(ctx, actorID, userID, reason)
}

// ReactivateUser reactivates a suspended user with mandatory reason (D-06).
func (s *Service) ReactivateUser(ctx context.Context, actorID, userID uuid.UUID, reason string) error {
	if s.identity == nil {
		return fmt.Errorf("identity port is not configured")
	}
	return s.identity.ReactivateUser(ctx, actorID, userID, reason)
}
