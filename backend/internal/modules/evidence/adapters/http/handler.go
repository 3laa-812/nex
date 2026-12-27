// Package http is the evidence module HTTP adapter.
package http

import (
	"context"
	"log/slog"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/evidence/app"
	"github.com/3laa-812/nex/backend/internal/modules/evidence/domain"
	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/auth"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// Handler implements the evidence HTTP operations.
type Handler struct {
	log       *slog.Logger
	svc       *app.Service
	tx        db.TxRunner
	lifecycle LifecycleStore
}

// New returns a handler over the evidence service.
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

// GetMyEvidence implements the matching API operation.
func (h *Handler) GetMyEvidence(ctx context.Context, _ apigen.GetMyEvidenceRequestObject) (apigen.GetMyEvidenceResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	items, err := h.svc.GetMyEvidence(ctx, uid)
	if err != nil {
		return nil, app.Translate(err)
	}
	out := make([]apigen.Evidence, 0, len(items))
	for _, it := range items {
		vis := apigen.EvidenceVisibilityPublic
		out = append(out, apigen.Evidence{
			Id:           it.ID,
			SkillId:      it.SkillID,
			Kind:         mapEvidenceKind(it.Kind),
			Level:        int(it.Level),
			OccurredAt:   it.OccurredAt,
			ReviewerName: nil,
			SubmissionId: it.SubmissionID,
			SupersedesId: it.SupersedesID,
			Visibility:   &vis,
		})
	}
	return apigen.GetMyEvidence200JSONResponse(apigen.EvidenceList{Items: out}), nil
}

// UpdateProfileVisibility implements the matching API operation.
func (h *Handler) UpdateProfileVisibility(ctx context.Context, req apigen.UpdateProfileVisibilityRequestObject) (apigen.UpdateProfileVisibilityResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	visibility := domain.VisibilityPrivate
	if req.Body != nil && req.Body.Visibility != nil {
		visibility = domain.Visibility(*req.Body.Visibility)
	}
	hidden := []uuid.UUID{}
	if req.Body != nil && req.Body.HiddenSkillIds != nil {
		hidden = *req.Body.HiddenSkillIds
	}
	settings, err := h.svc.PatchProfileVisibility(ctx, uid, visibility, hidden)
	if err != nil {
		return nil, app.Translate(err)
	}
	hs := settings.HiddenSkillIDs
	return apigen.UpdateProfileVisibility200JSONResponse(apigen.ProfileSettings{
		Visibility:     apigen.ProfileSettingsVisibility(settings.Visibility),
		HiddenSkillIds: &hs,
	}), nil
}

// GetPublicProfile implements the matching API operation.
func (h *Handler) GetPublicProfile(ctx context.Context, req apigen.GetPublicProfileRequestObject) (apigen.GetPublicProfileResponseObject, error) {
	profile, err := h.svc.GetPublicProfile(ctx, req.Handle)
	if err != nil {
		return nil, app.Translate(err)
	}
	skills := make([]apigen.PublicSkill, 0, len(profile.Skills))
	for _, sk := range profile.Skills {
		name := sk.Name
		ps := apigen.PublicSkill{
			Id:              sk.ID,
			Name:            &name,
			Confidence:      apigen.PublicSkillConfidence(sk.Confidence),
			ProcessVerified: sk.ProcessVerified,
			EvidenceCount:   sk.EvidenceCount,
			LastEvidenceAt:  sk.LastEvidenceAt,
		}
		skills = append(skills, ps)
	}
	hl := profile.Headline
	var headline *string
	if hl != "" {
		headline = &hl
	}
	return apigen.GetPublicProfile200JSONResponse(apigen.ProofProfile{
		Handle:   profile.Handle,
		Name:     profile.Name,
		Headline: headline,
		Skills:   skills,
	}), nil
}

func mapEvidenceKind(k domain.Kind) apigen.EvidenceKind {
	switch k {
	case domain.KindPracticalTask:
		return apigen.EvidenceKindMission
	case domain.KindLiveDefense:
		return apigen.EvidenceKindSimulation
	case domain.KindMentorReview:
		return apigen.EvidenceKindMentorReview
	case domain.KindCompanyReview:
		return apigen.EvidenceKindCompanyReview
	case domain.KindPeerReview:
		return apigen.EvidenceKindMission
	default:
		return apigen.EvidenceKindMission
	}
}
