package http

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/evidence/domain"
	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/auth"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// LifecycleStore manages evidence archive/withdraw state and career-target links (D-12, D-31, D-41).
type LifecycleStore interface {
	SetLifecycleState(ctx context.Context, tx db.Tx, evidenceID uuid.UUID, state domain.LifecycleState, isPublic bool, at time.Time) error
	LinkToTarget(ctx context.Context, tx db.Tx, link domain.TargetLink) error
	UnlinkFromTarget(ctx context.Context, tx db.Tx, evidenceID, targetID uuid.UUID) error
}

// SetLifecycleStore wires the evidence lifecycle and target-link adapter.
func (h *Handler) SetLifecycleStore(tx db.TxRunner, store LifecycleStore) {
	h.tx = tx
	h.lifecycle = store
}

// UpdateMyEvidenceLifecycle implements PATCH /v1/me/evidence/{id}/lifecycle (D-12, D-41).
func (h *Handler) UpdateMyEvidenceLifecycle(ctx context.Context, req apigen.UpdateMyEvidenceLifecycleRequestObject) (apigen.UpdateMyEvidenceLifecycleResponseObject, error) {
	if _, ok := auth.PrincipalFrom(ctx); !ok {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if h.tx == nil || h.lifecycle == nil {
		return nil, apperr.Wrap(apperr.KindUnavailable, "unavailable", "evidence lifecycle is not configured", nil)
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("request body is required")
	}
	if err := h.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		return h.lifecycle.SetLifecycleState(ctx, tx, req.Id, domain.LifecycleState(req.Body.State), req.Body.IsPublic, time.Now().UTC())
	}); err != nil {
		return nil, err
	}
	return apigen.UpdateMyEvidenceLifecycle204Response{}, nil
}

// LinkEvidenceToTarget implements POST /v1/me/evidence/{id}/targets (D-31).
func (h *Handler) LinkEvidenceToTarget(ctx context.Context, req apigen.LinkEvidenceToTargetRequestObject) (apigen.LinkEvidenceToTargetResponseObject, error) {
	if _, ok := auth.PrincipalFrom(ctx); !ok {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if h.tx == nil || h.lifecycle == nil {
		return nil, apperr.Wrap(apperr.KindUnavailable, "unavailable", "evidence target links are not configured", nil)
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("request body is required")
	}
	relevance := "primary"
	if req.Body.Relevance != nil && *req.Body.Relevance != "" {
		relevance = *req.Body.Relevance
	}
	if err := h.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		return h.lifecycle.LinkToTarget(ctx, tx, domain.TargetLink{
			EvidenceID: req.Id,
			TargetID:   req.Body.TargetId,
			Relevance:  relevance,
			LinkedAt:   time.Now().UTC(),
		})
	}); err != nil {
		return nil, err
	}
	return apigen.LinkEvidenceToTarget204Response{}, nil
}

// UnlinkEvidenceFromTarget implements DELETE /v1/me/evidence/{id}/targets/{targetId} (D-31).
func (h *Handler) UnlinkEvidenceFromTarget(ctx context.Context, req apigen.UnlinkEvidenceFromTargetRequestObject) (apigen.UnlinkEvidenceFromTargetResponseObject, error) {
	if _, ok := auth.PrincipalFrom(ctx); !ok {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if h.tx == nil || h.lifecycle == nil {
		return nil, apperr.Wrap(apperr.KindUnavailable, "unavailable", "evidence target links are not configured", nil)
	}
	if err := h.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		return h.lifecycle.UnlinkFromTarget(ctx, tx, req.Id, req.TargetId)
	}); err != nil {
		return nil, err
	}
	return apigen.UnlinkEvidenceFromTarget204Response{}, nil
}
