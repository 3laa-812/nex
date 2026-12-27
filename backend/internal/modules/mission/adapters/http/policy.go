package http

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/mission/domain"
	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/auth"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// PolicyStore persists admin-configured per-mission attempt limits and deadlines (D-39, D-40).
type PolicyStore interface {
	SetAttemptPolicy(ctx context.Context, tx db.Tx, missionID uuid.UUID, p domain.AttemptPolicy) error
}

// SetPolicyStore wires the mission attempt policy adapter.
func (h *Handler) SetPolicyStore(tx db.TxRunner, store PolicyStore) {
	h.tx = tx
	h.policy = store
}

// AdminSetMissionPolicy implements PUT /v1/admin/missions/{id}/policy (D-39, D-40).
func (h *Handler) AdminSetMissionPolicy(ctx context.Context, req apigen.AdminSetMissionPolicyRequestObject) (apigen.AdminSetMissionPolicyResponseObject, error) {
	if _, ok := auth.PrincipalFrom(ctx); !ok {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if h.tx == nil || h.policy == nil {
		return nil, apperr.Wrap(apperr.KindUnavailable, "unavailable", "mission policy store is not configured", nil)
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("request body is required")
	}
	p := domain.AttemptPolicy{
		MaxAttempts: req.Body.MaxAttempts,
		DeadlineAt:  req.Body.DeadlineAt,
	}
	err := h.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		return h.policy.SetAttemptPolicy(ctx, tx, req.Id, p)
	})
	if errors.Is(err, domain.ErrInvalidAttemptLimit) {
		return nil, apperr.BadRequest(err.Error())
	}
	if err != nil {
		return nil, err
	}
	return apigen.AdminSetMissionPolicy204Response{}, nil
}
