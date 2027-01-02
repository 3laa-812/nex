package http

import (
	"context"

	"github.com/google/uuid"

	simpg "github.com/3laa-812/nex/backend/internal/modules/sim/adapters/postgres"
	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/auth"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// CMSStore persists admin CMS simulation operations (D-14, D-44).
type CMSStore interface {
	ListCMSSimulations(ctx context.Context, tx db.Tx, status *string) ([]simpg.CMSSimulationRow, error)
	CreateCMSSimulation(ctx context.Context, tx db.Tx, in simpg.CreateCMSSimulationInput) (simpg.CMSSimulationRow, error)
	SetCMSSimulationStatus(ctx context.Context, tx db.Tx, id uuid.UUID, status string) (bool, error)
}

// SetCMSStore wires the simulation CMS adapter.
func (h *Handler) SetCMSStore(tx db.TxRunner, store CMSStore) {
	h.tx = tx
	h.cms = store
}

// ListAdminSimulations implements GET /v1/admin/simulations (D-14).
func (h *Handler) ListAdminSimulations(ctx context.Context, req apigen.ListAdminSimulationsRequestObject) (apigen.ListAdminSimulationsResponseObject, error) {
	if _, ok := auth.PrincipalFrom(ctx); !ok {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if h.tx == nil || h.cms == nil {
		return nil, apperr.Wrap(apperr.KindUnavailable, "unavailable", "simulation cms is not configured", nil)
	}
	var st *string
	if req.Params.Status != nil {
		s := string(*req.Params.Status)
		st = &s
	}
	var rows []simpg.CMSSimulationRow
	if err := h.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		rows, err = h.cms.ListCMSSimulations(ctx, tx, st)
		return err
	}); err != nil {
		return nil, err
	}
	items := make([]struct {
		Id      uuid.UUID                                                 `json:"id"` //nolint:revive // must match the generated response struct
		Slug    string                                                    `json:"slug"`
		Status  apigen.ListAdminSimulations200JSONResponseBodyItemsStatus `json:"status"`
		Version int                                                       `json:"version"`
	}, 0, len(rows))
	for _, r := range rows {
		items = append(items, struct {
			Id      uuid.UUID                                                 `json:"id"` //nolint:revive // must match the generated response struct
			Slug    string                                                    `json:"slug"`
			Status  apigen.ListAdminSimulations200JSONResponseBodyItemsStatus `json:"status"`
			Version int                                                       `json:"version"`
		}{
			Id:      r.ID,
			Slug:    r.Slug,
			Status:  apigen.ListAdminSimulations200JSONResponseBodyItemsStatus(r.Status),
			Version: r.Version,
		})
	}
	return apigen.ListAdminSimulations200JSONResponse{Items: items}, nil
}

// CreateAdminSimulation implements POST /v1/admin/simulations (D-14).
func (h *Handler) CreateAdminSimulation(ctx context.Context, req apigen.CreateAdminSimulationRequestObject) (apigen.CreateAdminSimulationResponseObject, error) {
	if _, ok := auth.PrincipalFrom(ctx); !ok {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if h.tx == nil || h.cms == nil {
		return nil, apperr.Wrap(apperr.KindUnavailable, "unavailable", "simulation cms is not configured", nil)
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("request body is required")
	}
	in := simpg.CreateCMSSimulationInput{
		ID:      uuid.New(),
		Slug:    req.Body.Slug,
		TrackID: req.Body.TrackId,
		Title:   map[string]string{"ar": req.Body.Title.Ar, "en": req.Body.Title.En},
		Summary: map[string]string{"ar": req.Body.Summary.Ar, "en": req.Body.Summary.En},
	}
	var out simpg.CMSSimulationRow
	if err := h.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		out, err = h.cms.CreateCMSSimulation(ctx, tx, in)
		return err
	}); err != nil {
		return nil, err
	}
	return apigen.CreateAdminSimulation201JSONResponse{
		Id:      out.ID,
		Slug:    out.Slug,
		Status:  apigen.CreateAdminSimulation201JSONResponseBodyStatus(out.Status),
		Version: out.Version,
	}, nil
}

// PublishAdminSimulation implements POST /v1/admin/simulations/{id}/publish (D-14, D-44).
func (h *Handler) PublishAdminSimulation(ctx context.Context, req apigen.PublishAdminSimulationRequestObject) (apigen.PublishAdminSimulationResponseObject, error) {
	if _, ok := auth.PrincipalFrom(ctx); !ok {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if h.tx == nil || h.cms == nil {
		return nil, apperr.Wrap(apperr.KindUnavailable, "unavailable", "simulation cms is not configured", nil)
	}
	var ok bool
	if err := h.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		ok, err = h.cms.SetCMSSimulationStatus(ctx, tx, req.Id, "published")
		return err
	}); err != nil {
		return nil, err
	}
	if !ok {
		return nil, apperr.Wrap(apperr.KindNotFound, "not_found", "simulation not found", nil)
	}
	return apigen.PublishAdminSimulation204Response{}, nil
}

// ArchiveAdminSimulation implements POST /v1/admin/simulations/{id}/archive (D-14).
func (h *Handler) ArchiveAdminSimulation(ctx context.Context, req apigen.ArchiveAdminSimulationRequestObject) (apigen.ArchiveAdminSimulationResponseObject, error) {
	if _, ok := auth.PrincipalFrom(ctx); !ok {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if h.tx == nil || h.cms == nil {
		return nil, apperr.Wrap(apperr.KindUnavailable, "unavailable", "simulation cms is not configured", nil)
	}
	var ok bool
	if err := h.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		ok, err = h.cms.SetCMSSimulationStatus(ctx, tx, req.Id, "archived")
		return err
	}); err != nil {
		return nil, err
	}
	if !ok {
		return nil, apperr.Wrap(apperr.KindNotFound, "not_found", "simulation not found", nil)
	}
	return apigen.ArchiveAdminSimulation204Response{}, nil
}
