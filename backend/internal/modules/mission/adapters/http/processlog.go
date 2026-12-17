package http

import (
	"context"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/mission/app"
	"github.com/3laa-812/nex/backend/internal/modules/mission/domain"
	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/auth"
)

// AppendProcessLog implements the port.
func (h *Handler) AppendProcessLog(ctx context.Context, req apigen.AppendProcessLogRequestObject) (apigen.AppendProcessLogResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	entry, err := h.svc.AppendProcessLog(ctx, req.Id, uid, domain.ProcessLogInput{
		ClientID: req.Body.ClientId,
		Kind:     domain.ProcessLogKind(req.Body.Kind),
		Text:     req.Body.Body.Text,
	})
	if err != nil {
		return nil, app.Translate(err)
	}
	return apigen.AppendProcessLog201JSONResponse(toProcessLogEntry(entry)), nil
}

// ListProcessLog implements the port.
func (h *Handler) ListProcessLog(ctx context.Context, req apigen.ListProcessLogRequestObject) (apigen.ListProcessLogResponseObject, error) {
	p, ok := auth.PrincipalFrom(ctx)
	if !ok || p.UserID == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	limit := 20
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	rawCursor := ""
	if req.Params.Cursor != nil {
		rawCursor = *req.Params.Cursor
	}
	page, err := h.svc.ListProcessLog(ctx, req.Id, p.UserID, p.Has("admin"), rawCursor, limit)
	if err != nil {
		return nil, app.Translate(err)
	}
	items := make([]apigen.ProcessLogEntry, 0, len(page.Items))
	for _, e := range page.Items {
		items = append(items, toProcessLogEntry(e))
	}
	return apigen.ListProcessLog200JSONResponse(apigen.ProcessLogList{Items: items, NextCursor: page.NextCursor}), nil
}

func toProcessLogEntry(e domain.ProcessLogEntry) apigen.ProcessLogEntry {
	out := apigen.ProcessLogEntry{
		Id:           e.ID,
		SubmissionId: e.SubmissionID,
		AuthorId:     e.AuthorID,
		ClientId:     e.ClientID,
		Kind:         apigen.ProcessLogEntryKind(e.Kind),
		CreatedAt:    e.CreatedAt,
	}
	out.Body.Text = e.Body.Text
	return out
}
