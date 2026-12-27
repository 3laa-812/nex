// Package http provides admin support.
package http

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	adminapp "github.com/3laa-812/nex/backend/internal/modules/admin/app"
	admindomain "github.com/3laa-812/nex/backend/internal/modules/admin/domain"
	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/auth"
	"github.com/3laa-812/nex/backend/internal/platform/flags"
	"github.com/3laa-812/nex/backend/internal/platform/httpx"
)

// Handler is part of the admin module.
type Handler struct {
	log *slog.Logger
	svc *adminapp.Service
}

// New is part of the admin module.
func New(log *slog.Logger, svc *adminapp.Service) *Handler {
	return &Handler{log: log, svc: svc}
}

func callerID(ctx context.Context) uuid.UUID {
	p, ok := auth.PrincipalFrom(ctx)
	if !ok {
		return uuid.Nil
	}
	return p.UserID
}

func toReport(r admindomain.Report) apigen.Report {
	out := apigen.Report{
		Id:         r.ID,
		TargetType: apigen.ReportTargetType(r.TargetType),
		TargetId:   r.TargetID,
		State:      apigen.ReportState(r.State),
		ReporterId: &r.ReporterID,
		CreatedAt:  r.CreatedAt.UTC(),
	}
	if r.HandledBy != nil {
		hb := *r.HandledBy
		out.HandledBy = &hb
	}
	if r.HandledAt != nil {
		ha := r.HandledAt.UTC()
		out.HandledAt = &ha
	}
	return out
}

func toFlag(f flags.Flag) apigen.Flag {
	out := apigen.Flag{
		Key:        f.Key,
		Kind:       apigen.FlagKind(f.Kind),
		Enabled:    f.Enabled,
		RolloutBps: f.RolloutBPS,
		Owner:      f.Owner,
		Version:    f.Version,
		UpdatedAt:  f.UpdatedAt.UTC(),
	}
	if f.ExpiresAt != nil {
		t := f.ExpiresAt.UTC()
		out.ExpiresAt = &t
	}
	raw, _ := json.Marshal(f.Rules)
	var rules []apigen.FlagRule
	_ = json.Unmarshal(raw, &rules)
	out.Rules = &rules
	return out
}

// CreateReport implements the admin operation.
func (h *Handler) CreateReport(ctx context.Context, req apigen.CreateReportRequestObject) (apigen.CreateReportResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if req.Body == nil {
		return nil, apperr.Wrap(apperr.KindValidation, "validation_failed", "request body is required", nil)
	}
	body := *req.Body
	targetType := string(body.TargetType)
	reason := ""
	if body.Reason != "" {
		reason = body.Reason
	}
	reason = strings.TrimSpace(reason)
	if reason == "" || len([]rune(reason)) > 200 {
		return nil, apperr.Wrap(apperr.KindValidation, "validation_failed", "reason is required and at most 200 characters", nil)
	}
	details := (*string)(nil)
	if body.Details != nil {
		d := strings.TrimSpace(*body.Details)
		if len([]rune(d)) > 2000 {
			return nil, apperr.Wrap(apperr.KindValidation, "validation_failed", "details is at most 2000 characters", nil)
		}
		details = &d
	}
	rep, err := h.svc.CreateReport(ctx, uid, targetType, body.TargetId, reason, details)
	if err != nil {
		return nil, adminapp.Translate(err)
	}
	return apigen.CreateReport201JSONResponse(toReport(rep)), nil
}

// GetAdminAnalytics implements the admin operation.
func (h *Handler) GetAdminAnalytics(ctx context.Context, _ apigen.GetAdminAnalyticsRequestObject) (apigen.GetAdminAnalyticsResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	a, err := h.svc.Analytics(ctx)
	if err != nil {
		return nil, adminapp.Translate(err)
	}
	return apigen.GetAdminAnalytics200JSONResponse{
		GeneratedAt:               a.GeneratedAt.UTC(),
		ActiveStudents:            a.ActiveStudents,
		ActiveMentors:             a.ActiveMentors,
		PendingMentorApplications: a.PendingMentorApplications,
		MissionEnrollments:        a.MissionEnrollments,
		MissionCompletions:        a.MissionCompletions,
		SubmissionsTotal:          a.SubmissionsTotal,
		SubmissionsVerified:       a.SubmissionsVerified,
		BookingsTotal:             a.BookingsTotal,
		BookingsCompleted:         a.BookingsCompleted,
		BookingsCancelled:         a.BookingsCancelled,
		VerificationPending:       a.VerificationPending,
		ReviewsCompleted:          a.ReviewsCompleted,
		AvgReviewHours:            float32(a.AvgReviewHours),
		OpenRooms:                 a.OpenRooms,
		MessagesLast24h:           a.MessagesLast24H,
		OpenReports:               a.OpenReports,
	}, nil
}

// ListAdminReports implements the admin operation.
func (h *Handler) ListAdminReports(ctx context.Context, req apigen.ListAdminReportsRequestObject) (apigen.ListAdminReportsResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	limit := httpx.NormalizeLimit(0)
	if req.Params.Limit != nil {
		limit = httpx.NormalizeLimit(*req.Params.Limit)
	}
	var state *string
	if req.Params.State != nil {
		s := string(*req.Params.State)
		state = &s
	}
	var cursorCreated *time.Time
	var cursorID *uuid.UUID
	if req.Params.Cursor != nil && *req.Params.Cursor != "" {
		type cur struct {
			CreatedAt time.Time `json:"createdAt"`
			ID        uuid.UUID `json:"id"`
		}
		var c cur
		if err := httpx.DecodeCursor(*req.Params.Cursor, &c); err != nil {
			return nil, err
		}
		cursorCreated = &c.CreatedAt
		cursorID = &c.ID
	}
	items, err := h.svc.ListReports(ctx, state, limit, cursorCreated, cursorID)
	if err != nil {
		return nil, adminapp.Translate(err)
	}
	out := make([]apigen.Report, 0, len(items))
	for _, r := range items {
		out = append(out, toReport(r))
	}
	var next *string
	if len(items) == limit && len(items) > 0 {
		last := items[len(items)-1]
		c, _ := httpx.EncodeCursor(map[string]any{"createdAt": last.CreatedAt.UTC(), "id": last.ID})
		next = &c
	}
	return apigen.ListAdminReports200JSONResponse(apigen.ReportPage{Items: out, NextCursor: next}), nil
}

// ResolveAdminReport implements the admin operation.
func (h *Handler) ResolveAdminReport(ctx context.Context, req apigen.ResolveAdminReportRequestObject) (apigen.ResolveAdminReportResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if req.Body == nil {
		return nil, apperr.Wrap(apperr.KindValidation, "validation_failed", "request body is required", nil)
	}
	action := admindomain.ResolveAction(req.Body.Action)
	if !admindomain.ResolveActionValid(string(req.Body.Action)) {
		return nil, apperr.Wrap(apperr.KindValidation, "validation_failed", "invalid action", nil)
	}
	var note *string
	if req.Body.Note != nil {
		n := *req.Body.Note
		note = &n
	}
	rep, err := h.svc.ResolveReport(ctx, req.Id, uid, action, note)
	if err != nil {
		return nil, adminapp.Translate(err)
	}
	return apigen.ResolveAdminReport200JSONResponse(toReport(rep)), nil
}

// ListAdminFlags implements the admin operation.
func (h *Handler) ListAdminFlags(ctx context.Context, _ apigen.ListAdminFlagsRequestObject) (apigen.ListAdminFlagsResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	items, err := h.svc.ListFlags(ctx)
	if err != nil {
		return nil, adminapp.Translate(err)
	}
	out := make([]apigen.Flag, 0, len(items))
	for _, f := range items {
		out = append(out, toFlag(f))
	}
	return apigen.ListAdminFlags200JSONResponse(apigen.FlagList{Items: out}), nil
}

// UpdateAdminFlag implements the admin operation.
func (h *Handler) UpdateAdminFlag(ctx context.Context, req apigen.UpdateAdminFlagRequestObject) (apigen.UpdateAdminFlagResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	// load existing flag to merge
	list, err := h.svc.ListFlags(ctx)
	if err != nil {
		return nil, adminapp.Translate(err)
	}
	var existing flags.Flag
	found := false
	for _, f := range list {
		if f.Key == req.Key {
			existing = f
			found = true
		}
	}
	if !found {
		existing = flags.Flag{Key: req.Key, Kind: "ops", Owner: "admin", Enabled: false, RolloutBPS: 10000}
	}
	if req.Body != nil {
		b := *req.Body
		if b.Kind != nil {
			existing.Kind = string(*b.Kind)
		}
		if b.Enabled != nil {
			existing.Enabled = *b.Enabled
		}
		if b.RolloutBps != nil {
			existing.RolloutBPS = *b.RolloutBps
		}
		if b.Rules != nil {
			// convert apigen.FlagRule to flags.Rule via JSON
			raw, _ := json.Marshal(b.Rules)
			var rules []flags.Rule
			_ = json.Unmarshal(raw, &rules)
			existing.Rules = rules
		}
		if b.Owner != nil {
			existing.Owner = *b.Owner
		}
		if b.ExpiresAt != nil {
			t := b.ExpiresAt.UTC()
			existing.ExpiresAt = &t
		}
	}
	out, err := h.svc.UpdateFlag(ctx, uid, req.Key, existing)
	if err != nil {
		return nil, adminapp.Translate(err)
	}
	return apigen.UpdateAdminFlag200JSONResponse(toFlag(out)), nil
}

// ListAdminAuditLog implements the admin operation.
func (h *Handler) ListAdminAuditLog(ctx context.Context, req apigen.ListAdminAuditLogRequestObject) (apigen.ListAdminAuditLogResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	limit := httpx.NormalizeLimit(0)
	if req.Params.Limit != nil {
		limit = httpx.NormalizeLimit(*req.Params.Limit)
	}
	var cursorCreated *time.Time
	var cursorID *uuid.UUID
	if req.Params.Cursor != nil && *req.Params.Cursor != "" {
		type cur struct {
			CreatedAt time.Time `json:"createdAt"`
			ID        uuid.UUID `json:"id"`
		}
		var c cur
		if err := httpx.DecodeCursor(*req.Params.Cursor, &c); err != nil {
			return nil, err
		}
		cursorCreated = &c.CreatedAt
		cursorID = &c.ID
	}
	items, err := h.svc.ListAudit(ctx, limit, cursorCreated, cursorID)
	if err != nil {
		return nil, adminapp.Translate(err)
	}
	out := make([]apigen.AuditEntry, 0, len(items))
	for _, e := range items {
		ae := apigen.AuditEntry{
			Id:        e.ID,
			Action:    e.Action,
			CreatedAt: e.CreatedAt.UTC(),
		}
		if e.ActorID != nil {
			a := *e.ActorID
			ae.ActorId = &a
		}
		if e.TargetType != "" {
			tt := e.TargetType
			ae.TargetType = &tt
		}
		if e.TargetID != nil {
			t := *e.TargetID
			ae.TargetId = &t
		}
		if e.Meta != nil {
			m := e.Meta
			ae.Meta = &m
		}
		out = append(out, ae)
	}
	var next *string
	if len(items) == limit && len(items) > 0 {
		last := items[len(items)-1]
		c, _ := httpx.EncodeCursor(map[string]any{"createdAt": last.CreatedAt.UTC(), "id": last.ID})
		next = &c
	}
	return apigen.ListAdminAuditLog200JSONResponse(apigen.AuditEntryPage{Items: out, NextCursor: next}), nil
}

// AdminGrantRole implements POST /v1/admin/users/{userId}/roles (D-02, D-03).
func (h *Handler) AdminGrantRole(ctx context.Context, req apigen.AdminGrantRoleRequestObject) (apigen.AdminGrantRoleResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if req.Body == nil {
		return nil, apperr.Wrap(apperr.KindValidation, "validation_failed", "request body is required", nil)
	}
	if err := h.svc.GrantRole(ctx, uid, req.UserId, string(req.Body.Role), req.Body.Reason); err != nil {
		return nil, err
	}
	return apigen.AdminGrantRole204Response{}, nil
}

// AdminRevokeRole implements DELETE /v1/admin/users/{userId}/roles/{role} (D-02, D-03).
func (h *Handler) AdminRevokeRole(ctx context.Context, req apigen.AdminRevokeRoleRequestObject) (apigen.AdminRevokeRoleResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if err := h.svc.RevokeRole(ctx, uid, req.UserId, string(req.Role), req.Params.Reason); err != nil {
		return nil, err
	}
	return apigen.AdminRevokeRole204Response{}, nil
}

// AdminSuspendUser implements POST /v1/admin/users/{userId}/suspend (D-06).
func (h *Handler) AdminSuspendUser(ctx context.Context, req apigen.AdminSuspendUserRequestObject) (apigen.AdminSuspendUserResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if req.Body == nil {
		return nil, apperr.Wrap(apperr.KindValidation, "validation_failed", "request body is required", nil)
	}
	if err := h.svc.SuspendUserWithReason(ctx, uid, req.UserId, req.Body.Reason); err != nil {
		return nil, err
	}
	return apigen.AdminSuspendUser204Response{}, nil
}

// AdminReactivateUser implements POST /v1/admin/users/{userId}/reactivate (D-06).
func (h *Handler) AdminReactivateUser(ctx context.Context, req apigen.AdminReactivateUserRequestObject) (apigen.AdminReactivateUserResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if req.Body == nil {
		return nil, apperr.Wrap(apperr.KindValidation, "validation_failed", "request body is required", nil)
	}
	if err := h.svc.ReactivateUser(ctx, uid, req.UserId, req.Body.Reason); err != nil {
		return nil, err
	}
	return apigen.AdminReactivateUser204Response{}, nil
}
