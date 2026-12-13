// Package http is the sim module HTTP adapter.
package http

import (
	"context"
	"log/slog"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/sim/app"
	"github.com/3laa-812/nex/backend/internal/modules/sim/domain"
	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/auth"
)

// Handler implements the sim HTTP operations.
type Handler struct {
	log *slog.Logger
	svc *app.Service
}

// New returns a handler over the sim service.
func New(log *slog.Logger, svc *app.Service) *Handler {
	return &Handler{log: log, svc: svc}
}

func callerID(ctx context.Context) uuid.UUID {
	p, ok := auth.PrincipalFrom(ctx)
	if !ok {
		return uuid.Nil
	}
	return p.UserID
}

func locText(t domain.LocalizedText) string {
	if v, ok := t["en"]; ok {
		return v
	}
	for _, v := range t {
		return v
	}
	return ""
}

// ListSimulations implements the port.
func (h *Handler) ListSimulations(ctx context.Context, _ apigen.ListSimulationsRequestObject) (apigen.ListSimulationsResponseObject, error) {
	items, err := h.svc.ListSimulations(ctx)
	if err != nil {
		return nil, app.Translate(err)
	}
	out := make([]apigen.SimulationSummary, 0, len(items))
	for _, sim := range items {
		ss := apigen.SimulationSummary{
			Id:    sim.ID,
			Slug:  sim.Slug,
			Title: locText(sim.Title),
		}
		if sim.TrackID != nil {
			ss.TrackId = sim.TrackID
		}
		out = append(out, ss)
	}
	return apigen.ListSimulations200JSONResponse(apigen.SimulationList{Items: out}), nil
}

// GetSimulation implements the port.
func (h *Handler) GetSimulation(ctx context.Context, req apigen.GetSimulationRequestObject) (apigen.GetSimulationResponseObject, error) {
	sim, err := h.svc.GetSimulation(ctx, req.Id)
	if err != nil {
		return nil, app.Translate(err)
	}
	steps := make([]apigen.SimulationStep, 0, len(sim.Steps))
	for _, st := range sim.Steps {
		opts := make([]apigen.SimulationOption, 0, len(st.Options))
		for _, o := range st.Options {
			opts = append(opts, apigen.SimulationOption{Id: o.ID, Label: locText(o.Label)})
		}
		steps = append(steps, apigen.SimulationStep{
			Id:       st.ID,
			Position: st.Position,
			Prompt:   locText(st.Prompt),
			Options:  opts,
		})
	}
	resp := apigen.Simulation{
		Id:      sim.ID,
		Slug:    sim.Slug,
		Title:   locText(sim.Title),
		Summary: ptrStr(locText(sim.Summary)),
		Steps:   steps,
	}
	if sim.TrackID != nil {
		resp.TrackId = sim.TrackID
	}
	return apigen.GetSimulation200JSONResponse(resp), nil
}

// CreateSimulationRun implements the port.
func (h *Handler) CreateSimulationRun(ctx context.Context, req apigen.CreateSimulationRunRequestObject) (apigen.CreateSimulationRunResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	run, err := h.svc.CreateRun(ctx, uid, req.Body.SimulationId)
	if err != nil {
		return nil, app.Translate(err)
	}
	resp := apigen.SimulationRun{
		Id:           run.ID,
		SimulationId: run.SimulationID,
		Status:       string(run.Status),
		Score:        intPtr(run.Score),
		StartedAt:    run.StartedAt,
	}
	if run.CompletedAt != nil {
		resp.CompletedAt = run.CompletedAt
	}
	return apigen.CreateSimulationRun201JSONResponse(resp), nil
}

// GetSimulationRun implements the port.
func (h *Handler) GetSimulationRun(ctx context.Context, req apigen.GetSimulationRunRequestObject) (apigen.GetSimulationRunResponseObject, error) {
	run, err := h.svc.GetRun(ctx, req.Id)
	if err != nil {
		return nil, app.Translate(err)
	}
	steps, err := h.svc.GetRunSteps(ctx, req.Id)
	if err != nil {
		return nil, app.Translate(err)
	}
	outSteps := make([]apigen.SimulationRunStep, 0, len(steps))
	for _, rs := range steps {
		outSteps = append(outSteps, apigen.SimulationRunStep{
			Id:           rs.ID,
			StepId:       rs.StepID,
			ClientStepId: rs.ClientStepID,
			Choice:       strPtr(rs.Choice),
			CreatedAt:    rs.CreatedAt,
		})
	}
	respRun := apigen.SimulationRun{
		Id:           run.ID,
		SimulationId: run.SimulationID,
		Status:       string(run.Status),
		Score:        intPtr(run.Score),
		StartedAt:    run.StartedAt,
	}
	if run.CompletedAt != nil {
		respRun.CompletedAt = run.CompletedAt
	}
	return apigen.GetSimulationRun200JSONResponse(apigen.SimulationRunDetail{
		Run:   respRun,
		Steps: outSteps,
	}), nil
}

// SubmitSimulationStep implements the port.
func (h *Handler) SubmitSimulationStep(ctx context.Context, req apigen.SubmitSimulationStepRequestObject) (apigen.SubmitSimulationStepResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	clientStepID := req.Body.ClientStepId
	choice := ""
	if req.Body.Choice != nil {
		choice = *req.Body.Choice
	}
	rs, err := h.svc.SubmitStep(ctx, req.Id, clientStepID, choice)
	if err != nil {
		return nil, app.Translate(err)
	}
	return apigen.SubmitSimulationStep200JSONResponse(apigen.SimulationRunStep{
		Id:           rs.ID,
		StepId:       rs.StepID,
		ClientStepId: rs.ClientStepID,
		Choice:       strPtr(rs.Choice),
		CreatedAt:    rs.CreatedAt,
	}), nil
}

// GetCareerFit implements the port.
func (h *Handler) GetCareerFit(ctx context.Context, _ apigen.GetCareerFitRequestObject) (apigen.GetCareerFitResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	cf, err := h.svc.CareerFit(ctx, uid)
	if err != nil {
		return nil, app.Translate(err)
	}
	items := make([]apigen.CareerFitItem, 0, len(cf.Items))
	for _, it := range cf.Items {
		items = append(items, apigen.CareerFitItem{
			SkillId: it.SkillID,
			Score:   float32(it.Score),
		})
	}
	return apigen.GetCareerFit200JSONResponse(apigen.CareerFit{Items: items}), nil
}

func ptrStr(s string) *string { return &s }
func intPtr(i int) *int       { return &i }
func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
