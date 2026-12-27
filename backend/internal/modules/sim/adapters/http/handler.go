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
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// Handler implements the sim HTTP operations.
type Handler struct {
	log *slog.Logger
	svc *app.Service
	tx  db.TxRunner
	cms CMSStore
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
		if sim.Situation != "" {
			ss.Situation = ptrStr(sim.Situation)
		}
		if sim.Difficulty > 0 {
			ss.Difficulty = intPtr(sim.Difficulty)
		}
		if sim.DurationMin > 0 {
			ss.DurationMin = intPtr(sim.DurationMin)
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
	if sim.Situation != "" {
		resp.Situation = ptrStr(sim.Situation)
	}
	if sim.Difficulty > 0 {
		resp.Difficulty = intPtr(sim.Difficulty)
	}
	if sim.DurationMin > 0 {
		resp.DurationMin = intPtr(sim.DurationMin)
	}
	if len(sim.SkillIDs) > 0 {
		ids := append([]uuid.UUID{}, sim.SkillIDs...)
		resp.SkillIds = &ids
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
	return apigen.CreateSimulationRun201JSONResponse(runResponse(run)), nil
}

// GetSimulationRun implements the port.
func (h *Handler) GetSimulationRun(ctx context.Context, req apigen.GetSimulationRunRequestObject) (apigen.GetSimulationRunResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	run, err := h.svc.GetRun(ctx, uid, req.Id)
	if err != nil {
		return nil, app.Translate(err)
	}
	steps, err := h.svc.GetRunSteps(ctx, uid, req.Id)
	if err != nil {
		return nil, app.Translate(err)
	}
	outSteps := make([]apigen.SimulationRunStep, 0, len(steps))
	for _, rs := range steps {
		outSteps = append(outSteps, apigen.SimulationRunStep{
			Id:        rs.ID,
			StepId:    rs.StepID,
			StepKey:   rs.StepKey,
			Choice:    strPtr(rs.Choice),
			Result:    resultPtr(rs.Result),
			CreatedAt: rs.CreatedAt,
		})
	}
	return apigen.GetSimulationRun200JSONResponse(apigen.SimulationRunDetail{
		Run:   runResponse(run),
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
	rs, err := h.svc.SubmitStep(ctx, uid, req.Id, req.Body.StepKey, req.Body.Decision.OptionId)
	if err != nil {
		return nil, app.Translate(err)
	}
	return apigen.SubmitSimulationStep200JSONResponse(runStepResponse(rs)), nil
}

// CompleteSimulationRun implements the port.
func (h *Handler) CompleteSimulationRun(ctx context.Context, req apigen.CompleteSimulationRunRequestObject) (apigen.CompleteSimulationRunResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	run, err := h.svc.CompleteRun(ctx, uid, req.Id)
	if err != nil {
		return nil, app.Translate(err)
	}
	return apigen.CompleteSimulationRun200JSONResponse(runResponse(run)), nil
}

// SubmitSimulationReflection implements the port.
func (h *Handler) SubmitSimulationReflection(ctx context.Context, req apigen.SubmitSimulationReflectionRequestObject) (apigen.SubmitSimulationReflectionResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	var note *string
	if req.Body.Note != nil {
		n := *req.Body.Note
		note = &n
	}
	refl, err := h.svc.SubmitReflection(ctx, uid, req.Id, domain.Reflection{
		RunID: req.Id, Enjoyed: req.Body.Enjoyed, Stress: req.Body.Stress,
		RepeatIt: req.Body.RepeatIt, Note: note,
	})
	if err != nil {
		return nil, app.Translate(err)
	}
	return apigen.SubmitSimulationReflection200JSONResponse(apigen.SimulationReflection{
		RunId: refl.RunID, Enjoyed: refl.Enjoyed, Stress: refl.Stress,
		RepeatIt: refl.RepeatIt, Note: refl.Note, CreatedAt: refl.CreatedAt,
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
	return apigen.GetCareerFit200JSONResponse(careerFitResponse(cf)), nil
}

func careerFitResponse(cf domain.CareerFit) apigen.CareerFit {
	out := apigen.CareerFit{Ready: cf.Ready, BasedOnRuns: cf.BasedOnRuns}
	if cf.RunsNeeded > 0 {
		out.RunsNeeded = intPtr(cf.RunsNeeded)
	}
	if cf.Note != "" {
		out.Note = ptrStr(cf.Note)
	}
	if len(cf.Tracks) > 0 {
		tracks := make([]apigen.CareerFitTrack, 0, len(cf.Tracks))
		for _, t := range cf.Tracks {
			tracks = append(tracks, apigen.CareerFitTrack{TrackId: t.TrackID, Score: float32(t.Score)})
		}
		out.Tracks = &tracks
	}
	if len(cf.Situations) > 0 {
		sits := make([]apigen.CareerFitSituation, 0, len(cf.Situations))
		for _, s := range cf.Situations {
			sits = append(sits, apigen.CareerFitSituation{
				Situation: s.Situation, AvgEnjoyed: float32(s.AvgEnjoyed), AvgStress: float32(s.AvgStress),
			})
		}
		out.Situations = &sits
	}
	if len(cf.LikedSituations) > 0 {
		v := append([]string{}, cf.LikedSituations...)
		out.LikedSituations = &v
	}
	if len(cf.StressfulSituations) > 0 {
		v := append([]string{}, cf.StressfulSituations...)
		out.StressfulSituations = &v
	}
	return out
}

func runResponse(run domain.Run) apigen.SimulationRun {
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
	return resp
}

func runStepResponse(rs domain.RunStep) apigen.SimulationRunStep {
	return apigen.SimulationRunStep{
		Id:        rs.ID,
		StepId:    rs.StepID,
		StepKey:   rs.StepKey,
		Choice:    strPtr(rs.Choice),
		Result:    resultPtr(rs.Result),
		CreatedAt: rs.CreatedAt,
	}
}

func resultPtr(m map[string]any) *map[string]any {
	if len(m) == 0 {
		return nil
	}
	return &m
}

func ptrStr(s string) *string { return &s }
func intPtr(i int) *int       { return &i }
func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
