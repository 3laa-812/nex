package http

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/verify/domain"
	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/auth"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// GovernanceStore persists reviewer reassignment, COI override, and adjudication records (D-33, D-34, D-36).
type GovernanceStore interface {
	RecordReassignment(ctx context.Context, tx db.Tx, id uuid.UUID, rec domain.ReassignmentRecord) error
	RecordCOIOverride(ctx context.Context, tx db.Tx, id, submissionID, reviewerID, adminID uuid.UUID, reason string, at time.Time) error
	RecordAdjudication(ctx context.Context, tx db.Tx, id uuid.UUID, adj domain.Adjudication) error
}

// SetGovernanceStore wires the verify governance ledger adapter.
func (h *Handler) SetGovernanceStore(tx db.TxRunner, store GovernanceStore) {
	h.tx = tx
	h.gov = store
}

// AdminReassignReviewer implements POST /v1/admin/submissions/{id}/reassign (D-33).
func (h *Handler) AdminReassignReviewer(ctx context.Context, req apigen.AdminReassignReviewerRequestObject) (apigen.AdminReassignReviewerResponseObject, error) {
	p, ok := auth.PrincipalFrom(ctx)
	if !ok {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if h.tx == nil || h.gov == nil {
		return nil, apperr.Wrap(apperr.KindUnavailable, "unavailable", "verify governance is not configured", nil)
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("request body is required")
	}
	if err := domain.ValidateReassignment(req.Body.Reason); err != nil {
		return nil, apperr.BadRequest(err.Error())
	}
	rec := domain.ReassignmentRecord{
		SubmissionID:   req.Id,
		FromReviewerID: req.Body.FromReviewerId,
		ToReviewerID:   req.Body.ToReviewerId,
		AdminID:        p.UserID,
		Reason:         strings.TrimSpace(req.Body.Reason),
		CreatedAt:      time.Now().UTC(),
	}
	if err := h.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		return h.gov.RecordReassignment(ctx, tx, uuid.New(), rec)
	}); err != nil {
		return nil, err
	}
	return apigen.AdminReassignReviewer204Response{}, nil
}

// AdminOverrideCOI implements POST /v1/admin/submissions/{id}/coi-override (D-34).
func (h *Handler) AdminOverrideCOI(ctx context.Context, req apigen.AdminOverrideCOIRequestObject) (apigen.AdminOverrideCOIResponseObject, error) {
	p, ok := auth.PrincipalFrom(ctx)
	if !ok {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if h.tx == nil || h.gov == nil {
		return nil, apperr.Wrap(apperr.KindUnavailable, "unavailable", "verify governance is not configured", nil)
	}
	if req.Body == nil || strings.TrimSpace(req.Body.Reason) == "" {
		return nil, apperr.BadRequest("reason is required")
	}
	if err := h.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		return h.gov.RecordCOIOverride(ctx, tx, uuid.New(), req.Id, req.Body.ReviewerId, p.UserID, strings.TrimSpace(req.Body.Reason), time.Now().UTC())
	}); err != nil {
		return nil, err
	}
	return apigen.AdminOverrideCOI204Response{}, nil
}

// AdminAdjudicateSubmission implements POST /v1/admin/submissions/{id}/adjudicate (D-36).
func (h *Handler) AdminAdjudicateSubmission(ctx context.Context, req apigen.AdminAdjudicateSubmissionRequestObject) (apigen.AdminAdjudicateSubmissionResponseObject, error) {
	p, ok := auth.PrincipalFrom(ctx)
	if !ok {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if h.tx == nil || h.gov == nil {
		return nil, apperr.Wrap(apperr.KindUnavailable, "unavailable", "verify governance is not configured", nil)
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("request body is required")
	}
	first := ""
	if req.Body.FirstVerdict != nil {
		first = string(*req.Body.FirstVerdict)
	}
	second := ""
	if req.Body.SecondVerdict != nil {
		second = string(*req.Body.SecondVerdict)
	}
	adj, err := domain.BuildAdjudication(req.Id, p.UserID, string(req.Body.FinalVerdict), first, second, req.Body.Reason, time.Now().UTC())
	if err != nil {
		return nil, apperr.BadRequest(err.Error())
	}
	if err := h.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		return h.gov.RecordAdjudication(ctx, tx, uuid.New(), adj)
	}); err != nil {
		return nil, err
	}
	return apigen.AdminAdjudicateSubmission204Response{}, nil
}
