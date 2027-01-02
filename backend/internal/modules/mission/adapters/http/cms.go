package http

import (
	"context"

	"github.com/google/uuid"

	missionpg "github.com/3laa-812/nex/backend/internal/modules/mission/adapters/postgres"
	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/auth"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// CMSStore persists admin CMS mission operations (D-14, D-44).
type CMSStore interface {
	ListCMSMissions(ctx context.Context, tx db.Tx, status *string) ([]missionpg.CMSMissionRow, error)
	CreateCMSMission(ctx context.Context, tx db.Tx, in missionpg.CreateCMSMissionInput) (missionpg.CMSMissionRow, error)
	PublishCMSMission(ctx context.Context, tx db.Tx, id uuid.UUID) (bool, error)
	ArchiveCMSMission(ctx context.Context, tx db.Tx, id uuid.UUID) (bool, error)
}

// SetCMSStore wires the mission CMS adapter.
func (h *Handler) SetCMSStore(tx db.TxRunner, store CMSStore) {
	h.tx = tx
	h.cms = store
}

// ListAdminMissions implements GET /v1/admin/missions (D-14).
func (h *Handler) ListAdminMissions(ctx context.Context, req apigen.ListAdminMissionsRequestObject) (apigen.ListAdminMissionsResponseObject, error) {
	if _, ok := auth.PrincipalFrom(ctx); !ok {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if h.tx == nil || h.cms == nil {
		return nil, apperr.Wrap(apperr.KindUnavailable, "unavailable", "mission cms is not configured", nil)
	}
	var st *string
	if req.Params.Status != nil {
		s := string(*req.Params.Status)
		st = &s
	}
	var rows []missionpg.CMSMissionRow
	if err := h.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		rows, err = h.cms.ListCMSMissions(ctx, tx, st)
		return err
	}); err != nil {
		return nil, err
	}
	items := make([]struct {
		Difficulty *int                                                   `json:"difficulty,omitempty"`
		Id         uuid.UUID                                              `json:"id"` //nolint:revive // must match the generated response struct
		Slug       string                                                 `json:"slug"`
		Status     apigen.ListAdminMissions200JSONResponseBodyItemsStatus `json:"status"`
		Version    int                                                    `json:"version"`
	}, 0, len(rows))
	for _, r := range rows {
		d := r.Difficulty
		items = append(items, struct {
			Difficulty *int                                                   `json:"difficulty,omitempty"`
			Id         uuid.UUID                                              `json:"id"` //nolint:revive // must match the generated response struct
			Slug       string                                                 `json:"slug"`
			Status     apigen.ListAdminMissions200JSONResponseBodyItemsStatus `json:"status"`
			Version    int                                                    `json:"version"`
		}{
			Difficulty: &d,
			Id:         r.ID,
			Slug:       r.Slug,
			Status:     apigen.ListAdminMissions200JSONResponseBodyItemsStatus(r.Status),
			Version:    r.Version,
		})
	}
	return apigen.ListAdminMissions200JSONResponse{Items: items}, nil
}

// CreateAdminMission implements POST /v1/admin/missions (D-14).
func (h *Handler) CreateAdminMission(ctx context.Context, req apigen.CreateAdminMissionRequestObject) (apigen.CreateAdminMissionResponseObject, error) {
	if _, ok := auth.PrincipalFrom(ctx); !ok {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if h.tx == nil || h.cms == nil {
		return nil, apperr.Wrap(apperr.KindUnavailable, "unavailable", "mission cms is not configured", nil)
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("request body is required")
	}
	in := missionpg.CreateCMSMissionInput{
		ID:         uuid.New(),
		Slug:       req.Body.Slug,
		TrackID:    req.Body.TrackId,
		Title:      map[string]string{"ar": req.Body.Title.Ar, "en": req.Body.Title.En},
		Brief:      map[string]string{"ar": req.Body.Brief.Ar, "en": req.Body.Brief.En},
		Kind:       string(req.Body.Kind),
		Difficulty: req.Body.Difficulty,
		EstHours:   req.Body.EstHours,
		SkillIDs:   req.Body.SkillIds,
		RubricID:   req.Body.RubricId,
	}
	var out missionpg.CMSMissionRow
	if err := h.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		out, err = h.cms.CreateCMSMission(ctx, tx, in)
		return err
	}); err != nil {
		return nil, err
	}
	return apigen.CreateAdminMission201JSONResponse{
		Id:      out.ID,
		Slug:    out.Slug,
		Status:  apigen.CreateAdminMission201JSONResponseBodyStatus(out.Status),
		Version: out.Version,
	}, nil
}

// PublishAdminMission implements POST /v1/admin/missions/{id}/publish (D-14, D-44).
func (h *Handler) PublishAdminMission(ctx context.Context, req apigen.PublishAdminMissionRequestObject) (apigen.PublishAdminMissionResponseObject, error) {
	if _, ok := auth.PrincipalFrom(ctx); !ok {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if h.tx == nil || h.cms == nil {
		return nil, apperr.Wrap(apperr.KindUnavailable, "unavailable", "mission cms is not configured", nil)
	}
	var ok bool
	if err := h.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		ok, err = h.cms.PublishCMSMission(ctx, tx, req.Id)
		return err
	}); err != nil {
		return nil, err
	}
	if !ok {
		return nil, apperr.Wrap(apperr.KindNotFound, "not_found", "mission not found", nil)
	}
	return apigen.PublishAdminMission204Response{}, nil
}

// ArchiveAdminMission implements POST /v1/admin/missions/{id}/archive (D-14).
func (h *Handler) ArchiveAdminMission(ctx context.Context, req apigen.ArchiveAdminMissionRequestObject) (apigen.ArchiveAdminMissionResponseObject, error) {
	if _, ok := auth.PrincipalFrom(ctx); !ok {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if h.tx == nil || h.cms == nil {
		return nil, apperr.Wrap(apperr.KindUnavailable, "unavailable", "mission cms is not configured", nil)
	}
	var ok bool
	if err := h.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		ok, err = h.cms.ArchiveCMSMission(ctx, tx, req.Id)
		return err
	}); err != nil {
		return nil, err
	}
	if !ok {
		return nil, apperr.Wrap(apperr.KindNotFound, "not_found", "mission not found", nil)
	}
	return apigen.ArchiveAdminMission204Response{}, nil
}
