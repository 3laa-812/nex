package http

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/learning/domain"
	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/auth"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// TargetsStore persists multi-target career targets and roadmap overlays (D-10, D-29, D-30).
type TargetsStore interface {
	ActivateCareerTarget(ctx context.Context, tx db.Tx, t domain.CareerTarget, maxActive int) error
	DeactivateCareerTarget(ctx context.Context, tx db.Tx, userID, targetID uuid.UUID, at time.Time) (bool, error)
	ListCareerTargets(ctx context.Context, tx db.Tx, userID uuid.UUID, activeOnly bool) ([]domain.CareerTarget, error)
	InsertRoadmapOverlay(ctx context.Context, tx db.Tx, e domain.RoadmapOverlayEntry) error
	ResolveRoadmapOverlay(ctx context.Context, tx db.Tx, userID, overlayID uuid.UUID, status domain.OverlayStatus, at time.Time) (bool, error)
}

// SetTargetsStore wires the persistence adapter for career targets and overlays.
func (h *Handler) SetTargetsStore(tx db.TxRunner, store TargetsStore) {
	h.tx = tx
	h.targets = store
}

// ListMyCareerTargets implements GET /v1/me/career-targets (D-13, D-29, D-30).
func (h *Handler) ListMyCareerTargets(ctx context.Context, req apigen.ListMyCareerTargetsRequestObject) (apigen.ListMyCareerTargetsResponseObject, error) {
	p, ok := auth.PrincipalFrom(ctx)
	if !ok {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if h.tx == nil || h.targets == nil {
		return nil, apperr.Wrap(apperr.KindUnavailable, "unavailable", "career targets are not configured", nil)
	}
	activeOnly := req.Params.ActiveOnly != nil && *req.Params.ActiveOnly
	var rows []domain.CareerTarget
	err := h.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		rows, err = h.targets.ListCareerTargets(ctx, tx, p.UserID, activeOnly)
		return err
	})
	if err != nil {
		return nil, err
	}
	items := make([]struct {
		ActivatedAt   time.Time  `json:"activatedAt"`
		Active        bool       `json:"active"`
		DeactivatedAt *time.Time `json:"deactivatedAt"`
		Id            uuid.UUID  `json:"id"`     //nolint:revive // must match the generated response struct
		RoleId        uuid.UUID  `json:"roleId"` //nolint:revive // must match the generated response struct
	}, 0, len(rows))
	for _, r := range rows {
		items = append(items, struct {
			ActivatedAt   time.Time  `json:"activatedAt"`
			Active        bool       `json:"active"`
			DeactivatedAt *time.Time `json:"deactivatedAt"`
			Id            uuid.UUID  `json:"id"`     //nolint:revive // must match the generated response struct
			RoleId        uuid.UUID  `json:"roleId"` //nolint:revive // must match the generated response struct
		}{
			ActivatedAt:   r.ActivatedAt,
			Active:        r.Active,
			DeactivatedAt: r.DeactivatedAt,
			Id:            r.ID,
			RoleId:        r.RoleID,
		})
	}
	return apigen.ListMyCareerTargets200JSONResponse{Items: items}, nil
}

// ActivateMyCareerTarget implements POST /v1/me/career-targets (D-29, D-30).
func (h *Handler) ActivateMyCareerTarget(ctx context.Context, req apigen.ActivateMyCareerTargetRequestObject) (apigen.ActivateMyCareerTargetResponseObject, error) {
	p, ok := auth.PrincipalFrom(ctx)
	if !ok {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if h.tx == nil || h.targets == nil {
		return nil, apperr.Wrap(apperr.KindUnavailable, "unavailable", "career targets are not configured", nil)
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("request body is required")
	}
	now := time.Now().UTC()
	t := domain.CareerTarget{ID: uuid.New(), UserID: p.UserID, RoleID: req.Body.RoleId, Active: true, ActivatedAt: now}
	err := h.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		return h.targets.ActivateCareerTarget(ctx, tx, t, domain.DefaultMaxActiveCareerTargets)
	})
	if errors.Is(err, domain.ErrCareerTargetLimitReached) {
		return nil, apperr.Wrap(apperr.KindConflict, "career_target_limit_reached", err.Error(), err)
	}
	if err != nil {
		return nil, err
	}
	return apigen.ActivateMyCareerTarget201JSONResponse{
		Id:          t.ID,
		RoleId:      t.RoleID,
		Active:      true,
		ActivatedAt: t.ActivatedAt,
	}, nil
}

// DeactivateMyCareerTarget implements DELETE /v1/me/career-targets/{targetId} (D-13).
func (h *Handler) DeactivateMyCareerTarget(ctx context.Context, req apigen.DeactivateMyCareerTargetRequestObject) (apigen.DeactivateMyCareerTargetResponseObject, error) {
	p, ok := auth.PrincipalFrom(ctx)
	if !ok {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if h.tx == nil || h.targets == nil {
		return nil, apperr.Wrap(apperr.KindUnavailable, "unavailable", "career targets are not configured", nil)
	}
	var updated bool
	err := h.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		updated, err = h.targets.DeactivateCareerTarget(ctx, tx, p.UserID, req.TargetId, time.Now().UTC())
		return err
	})
	if err != nil {
		return nil, err
	}
	if !updated {
		return nil, apperr.Wrap(apperr.KindNotFound, "not_found", "active career target not found", nil)
	}
	return apigen.DeactivateMyCareerTarget204Response{}, nil
}

// AddRoadmapOverlay implements POST /v1/me/roadmaps/{id}/overlays (D-10).
func (h *Handler) AddRoadmapOverlay(ctx context.Context, req apigen.AddRoadmapOverlayRequestObject) (apigen.AddRoadmapOverlayResponseObject, error) {
	p, ok := auth.PrincipalFrom(ctx)
	if !ok {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if h.tx == nil || h.targets == nil {
		return nil, apperr.Wrap(apperr.KindUnavailable, "unavailable", "roadmap overlays are not configured", nil)
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("request body is required")
	}
	now := time.Now().UTC()
	entry := domain.RoadmapOverlayEntry{
		ID:          uuid.New(),
		UserID:      p.UserID,
		RoadmapID:   req.Id,
		Action:      domain.OverlayAction(req.Body.Action),
		TopicID:     req.Body.TopicId,
		CustomTitle: req.Body.CustomTitle,
		Status:      domain.OverlayAccepted,
		CreatedAt:   now,
		ResolvedAt:  &now,
	}
	if err := h.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		return h.targets.InsertRoadmapOverlay(ctx, tx, entry)
	}); err != nil {
		return nil, err
	}
	return apigen.AddRoadmapOverlay201JSONResponse{
		Id:        entry.ID,
		RoadmapId: entry.RoadmapID,
		Action:    apigen.AddRoadmapOverlay201JSONResponseBodyAction(entry.Action),
		Status:    apigen.AddRoadmapOverlay201JSONResponseBodyStatus(entry.Status),
	}, nil
}

// DecideRoadmapOverlay implements POST /v1/me/roadmaps/{id}/overlays/{overlayId}/decision (D-10).
func (h *Handler) DecideRoadmapOverlay(ctx context.Context, req apigen.DecideRoadmapOverlayRequestObject) (apigen.DecideRoadmapOverlayResponseObject, error) {
	p, ok := auth.PrincipalFrom(ctx)
	if !ok {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if h.tx == nil || h.targets == nil {
		return nil, apperr.Wrap(apperr.KindUnavailable, "unavailable", "roadmap overlays are not configured", nil)
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("request body is required")
	}
	status := domain.OverlayRejected
	if req.Body.Accept {
		status = domain.OverlayAccepted
	}
	var updated bool
	err := h.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		updated, err = h.targets.ResolveRoadmapOverlay(ctx, tx, p.UserID, req.OverlayId, status, time.Now().UTC())
		return err
	})
	if err != nil {
		return nil, err
	}
	if !updated {
		return nil, apperr.Wrap(apperr.KindNotFound, "not_found", "pending overlay suggestion not found", nil)
	}
	return apigen.DecideRoadmapOverlay204Response{}, nil
}
