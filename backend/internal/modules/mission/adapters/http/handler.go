// Package http is the mission module HTTP adapter.
package http

import (
	"context"
	"log/slog"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/mission/app"
	"github.com/3laa-812/nex/backend/internal/modules/mission/domain"
	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/auth"
)

// Handler implements the mission HTTP operations.
type Handler struct {
	log *slog.Logger
	svc *app.Service
}

// New returns a handler over the mission service.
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

// ListMissions implements the port.
func (h *Handler) ListMissions(ctx context.Context, req apigen.ListMissionsRequestObject) (apigen.ListMissionsResponseObject, error) {
	limit := 20
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	rawCursor := ""
	if req.Params.Cursor != nil {
		rawCursor = *req.Params.Cursor
	}
	page, err := h.svc.ListMissions(ctx, req.Params.TrackId, req.Params.SkillId, rawCursor, limit)
	if err != nil {
		return nil, app.Translate(err)
	}
	out := make([]apigen.MissionSummary, 0, len(page.Items))
	for _, m := range page.Items {
		out = append(out, apigen.MissionSummary{
			Id:         m.ID,
			Slug:       m.Slug,
			Title:      locText(m.Title),
			Kind:       apigen.MissionSummaryKind(m.Kind),
			Difficulty: m.Difficulty,
			EstHours:   m.EstHours,
			SkillIds:   m.SkillIDs,
		})
	}
	resp := apigen.MissionList{Items: out, NextCursor: page.NextCursor}
	return apigen.ListMissions200JSONResponse(resp), nil
}

// GetMission implements the port.
func (h *Handler) GetMission(ctx context.Context, req apigen.GetMissionRequestObject) (apigen.GetMissionResponseObject, error) {
	m, err := h.svc.GetMission(ctx, req.Id)
	if err != nil {
		return nil, app.Translate(err)
	}
	deliverables := make([]apigen.MissionDeliverable, 0, len(m.Deliverables))
	for _, d := range m.Deliverables {
		deliverables = append(deliverables, apigen.MissionDeliverable{
			Key:      d.Key,
			Type:     apigen.MissionDeliverableType(d.Type),
			Required: d.Required,
		})
	}
	return apigen.GetMission200JSONResponse(apigen.Mission{
		Id:           m.ID,
		Slug:         m.Slug,
		Title:        locText(m.Title),
		Brief:        locText(m.Brief),
		Kind:         apigen.MissionKind(m.Kind),
		TeamMin:      m.TeamMin,
		TeamMax:      m.TeamMax,
		Difficulty:   m.Difficulty,
		EstHours:     m.EstHours,
		SkillIds:     m.SkillIDs,
		RubricId:     m.RubricID,
		Deliverables: deliverables,
	}), nil
}

// EnrollMission implements the port.
func (h *Handler) EnrollMission(ctx context.Context, req apigen.EnrollMissionRequestObject) (apigen.EnrollMissionResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	e, err := h.svc.Enroll(ctx, req.Id, uid)
	if err != nil {
		return nil, app.Translate(err)
	}
	resp := apigen.MissionEnrollment{
		Id:        e.ID,
		MissionId: e.MissionID,
		State:     e.State,
		CreatedAt: e.CreatedAt,
	}
	resp.TeamId = e.TeamID
	return apigen.EnrollMission201JSONResponse(resp), nil
}

// CreateTeam implements the port.
func (h *Handler) CreateTeam(ctx context.Context, req apigen.CreateTeamRequestObject) (apigen.CreateTeamResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	team, err := h.svc.CreateTeam(ctx, req.Id, uid, req.Body.Name)
	if err != nil {
		return nil, app.Translate(err)
	}
	return apigen.CreateTeam201JSONResponse(toTeam(team)), nil
}

// JoinTeam implements the port.
func (h *Handler) JoinTeam(ctx context.Context, req apigen.JoinTeamRequestObject) (apigen.JoinTeamResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	team, err := h.svc.JoinTeam(ctx, req.Id, uid)
	if err != nil {
		return nil, app.Translate(err)
	}
	return apigen.JoinTeam200JSONResponse(toTeam(team)), nil
}

// LeaveTeam implements the port.
func (h *Handler) LeaveTeam(ctx context.Context, req apigen.LeaveTeamRequestObject) (apigen.LeaveTeamResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	team, err := h.svc.LeaveTeam(ctx, req.Id, uid)
	if err != nil {
		return nil, app.Translate(err)
	}
	return apigen.LeaveTeam200JSONResponse(toTeam(team)), nil
}

func toTeam(t domain.Team) apigen.Team {
	return apigen.Team{
		Id:          t.ID,
		MissionId:   t.MissionID,
		Name:        t.Name,
		MemberCount: t.MemberCount,
		MaxMembers:  t.MaxMembers,
		CreatedAt:   t.CreatedAt,
	}
}
