// Package http is the notify module's HTTP adapter.
package http

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	notifyapp "github.com/3laa-812/nex/backend/internal/modules/notify/app"
	"github.com/3laa-812/nex/backend/internal/modules/notify/domain"
	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/auth"
)

// Handler implements the notify operations of the generated strict interface.
type Handler struct {
	log *slog.Logger
	svc *notifyapp.Service
}

// New returns a handler over the notify service.
func New(log *slog.Logger, svc *notifyapp.Service) *Handler {
	return &Handler{log: log, svc: svc}
}

func userID(ctx context.Context) (uuid.UUID, bool) {
	p, ok := auth.PrincipalFrom(ctx)
	if !ok {
		return uuid.Nil, false
	}
	return p.UserID, true
}

func unauthorized() error {
	return apperr.Wrap(apperr.KindUnauthorized, "unauthorized", "authentication required", nil)
}

func toNotification(n domain.Notification) apigen.Notification {
	payload := map[string]any{}
	if len(n.Payload) > 0 {
		_ = json.Unmarshal(n.Payload, &payload)
	}
	out := apigen.Notification{
		Id: n.ID, Seq: n.Seq, Type: n.Type, Payload: payload,
		Read: n.ReadAt != nil, CreatedAt: n.CreatedAt.UTC(),
	}
	if n.ReadAt != nil {
		t := n.ReadAt.UTC()
		out.ReadAt = &t
	}
	return out
}

// ListNotifications implements GET /v1/notifications.
func (h *Handler) ListNotifications(ctx context.Context, req apigen.ListNotificationsRequestObject) (apigen.ListNotificationsResponseObject, error) {
	uid, ok := userID(ctx)
	if !ok {
		return nil, unauthorized()
	}
	cursor := ""
	if req.Params.Cursor != nil {
		cursor = *req.Params.Cursor
	}
	limit := 0
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	page, err := h.svc.ListNotifications(ctx, uid, cursor, limit)
	if err != nil {
		return nil, notifyapp.Translate(err)
	}
	out := apigen.NotificationPage{Items: make([]apigen.Notification, 0, len(page.Items))}
	for _, n := range page.Items {
		out.Items = append(out.Items, toNotification(n))
	}
	out.NextCursor = page.NextCursor
	return apigen.ListNotifications200JSONResponse(out), nil
}

// MarkNotificationsRead implements POST /v1/notifications/read.
func (h *Handler) MarkNotificationsRead(ctx context.Context, req apigen.MarkNotificationsReadRequestObject) (apigen.MarkNotificationsReadResponseObject, error) {
	uid, ok := userID(ctx)
	if !ok {
		return nil, unauthorized()
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	updated, err := h.svc.MarkNotificationsRead(ctx, uid, req.Body.UpToSeq)
	if err != nil {
		return nil, notifyapp.Translate(err)
	}
	return apigen.MarkNotificationsRead200JSONResponse{
		Updated: int(updated), UpToSeq: req.Body.UpToSeq,
	}, nil
}

// GetSync implements GET /v1/sync.
func (h *Handler) GetSync(ctx context.Context, req apigen.GetSyncRequestObject) (apigen.GetSyncResponseObject, error) {
	uid, ok := userID(ctx)
	if !ok {
		return nil, unauthorized()
	}
	var since int64
	if req.Params.Since != nil {
		since = *req.Params.Since
	}
	limit := 0
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	page, err := h.svc.SyncSince(ctx, uid, since, limit)
	if err != nil {
		return nil, notifyapp.Translate(err)
	}
	out := apigen.SyncResponse{
		Cursor: page.Cursor, HasMore: page.HasMore,
		Changes: make([]apigen.SyncChange, 0, len(page.Changes)),
	}
	for _, c := range page.Changes {
		out.Changes = append(out.Changes, apigen.SyncChange{
			Seq: c.Seq, Entity: c.Entity, Id: c.EntityID,
			Op: apigen.SyncChangeOp(c.Op), Version: int(c.Version), ChangedAt: c.ChangedAt.UTC(),
		})
	}
	return apigen.GetSync200JSONResponse(out), nil
}

// ApplySyncMutations implements POST /v1/sync/mutations.
func (h *Handler) ApplySyncMutations(ctx context.Context, req apigen.ApplySyncMutationsRequestObject) (apigen.ApplySyncMutationsResponseObject, error) {
	uid, ok := userID(ctx)
	if !ok {
		return nil, unauthorized()
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	if len(req.Body.Mutations) > 200 {
		return nil, apperr.BadRequest("at most 200 mutations per batch")
	}
	in := make([]notifyapp.Mutation, 0, len(req.Body.Mutations))
	for _, m := range req.Body.Mutations {
		mm := notifyapp.Mutation{MutationID: m.MutationId, Kind: m.Kind}
		if m.RoadmapId != nil {
			mm.RoadmapID = *m.RoadmapId
		}
		if m.TopicId != nil {
			mm.TopicID = *m.TopicId
		}
		if m.Status != nil {
			mm.Status = *m.Status
		}
		if m.Note != nil {
			mm.Note = *m.Note
		}
		if m.Body != nil {
			mm.Body = *m.Body
		}
		if m.SubmissionId != nil {
			mm.SubmissionID = *m.SubmissionId
		}
		if m.EntryKind != nil {
			mm.EntryKind = *m.EntryKind
		}
		if m.RunId != nil {
			mm.RunID = *m.RunId
		}
		if m.StepKey != nil {
			mm.StepKey = *m.StepKey
		}
		if m.OptionId != nil {
			mm.OptionID = *m.OptionId
		}
		if m.BaseVersion != nil {
			mm.BaseVersion = *m.BaseVersion
		}
		in = append(in, mm)
	}
	results, err := h.svc.ApplyMutations(ctx, uid, in)
	if err != nil {
		return nil, notifyapp.Translate(err)
	}
	out := apigen.SyncMutationsResult{Results: make([]apigen.SyncMutationResult, 0, len(results))}
	for _, r := range results {
		item := apigen.SyncMutationResult{
			MutationId: r.MutationID, Status: apigen.SyncMutationResultStatus(r.Status),
		}
		if r.Error != "" {
			e := r.Error
			item.Error = &e
		}
		out.Results = append(out.Results, item)
	}
	return apigen.ApplySyncMutations200JSONResponse(out), nil
}

// GetNotificationPreferences implements GET /v1/me/notification-preferences.
func (h *Handler) GetNotificationPreferences(ctx context.Context, _ apigen.GetNotificationPreferencesRequestObject) (apigen.GetNotificationPreferencesResponseObject, error) {
	uid, ok := userID(ctx)
	if !ok {
		return nil, unauthorized()
	}
	items, err := h.svc.GetPreferences(ctx, uid)
	if err != nil {
		return nil, notifyapp.Translate(err)
	}
	return apigen.GetNotificationPreferences200JSONResponse(toPreferences(items)), nil
}

// PutNotificationPreferences implements PUT /v1/me/notification-preferences.
func (h *Handler) PutNotificationPreferences(ctx context.Context, req apigen.PutNotificationPreferencesRequestObject) (apigen.PutNotificationPreferencesResponseObject, error) {
	uid, ok := userID(ctx)
	if !ok {
		return nil, unauthorized()
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	items := make([]domain.Preference, 0, len(req.Body.Items))
	for _, p := range req.Body.Items {
		pref := domain.Preference{
			UserID: uid, Type: p.Type, Channel: string(p.Channel), Enabled: p.Enabled,
		}
		if p.QuietStart != nil {
			pref.QuietStart = *p.QuietStart
		}
		if p.QuietEnd != nil {
			pref.QuietEnd = *p.QuietEnd
		}
		items = append(items, pref)
	}
	out, err := h.svc.PutPreferences(ctx, uid, items)
	if err != nil {
		return nil, notifyapp.Translate(err)
	}
	return apigen.PutNotificationPreferences200JSONResponse(toPreferences(out)), nil
}

func toPreferences(items []domain.Preference) apigen.NotificationPreferences {
	out := apigen.NotificationPreferences{Items: make([]apigen.NotificationPreference, 0, len(items))}
	for _, p := range items {
		item := apigen.NotificationPreference{
			Type: p.Type, Channel: apigen.NotificationPreferenceChannel(p.Channel), Enabled: p.Enabled,
		}
		if p.QuietStart != "" {
			v := p.QuietStart
			item.QuietStart = &v
		}
		if p.QuietEnd != "" {
			v := p.QuietEnd
			item.QuietEnd = &v
		}
		out.Items = append(out.Items, item)
	}
	return out
}

// RegisterDevice implements POST /v1/me/devices.
func (h *Handler) RegisterDevice(ctx context.Context, req apigen.RegisterDeviceRequestObject) (apigen.RegisterDeviceResponseObject, error) {
	uid, ok := userID(ctx)
	if !ok {
		return nil, unauthorized()
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	d, err := h.svc.RegisterDevice(ctx, uid, req.Body.Platform, req.Body.Endpoint, req.Body.P256dh, req.Body.Auth)
	if err != nil {
		return nil, notifyapp.Translate(err)
	}
	return apigen.RegisterDevice201JSONResponse(toDevice(d)), nil
}

// DeleteDevice implements DELETE /v1/me/devices/{id}.
func (h *Handler) DeleteDevice(ctx context.Context, req apigen.DeleteDeviceRequestObject) (apigen.DeleteDeviceResponseObject, error) {
	uid, ok := userID(ctx)
	if !ok {
		return nil, unauthorized()
	}
	if err := h.svc.DeleteDevice(ctx, uid, req.Id); err != nil {
		return nil, notifyapp.Translate(err)
	}
	return apigen.DeleteDevice204Response{}, nil
}

func toDevice(d domain.Device) apigen.Device {
	return apigen.Device{
		Id: d.ID, Platform: apigen.DevicePlatform(d.Platform), Endpoint: d.Endpoint,
		CreatedAt: d.CreatedAt.UTC(), LastSeen: d.LastSeen.UTC(),
	}
}

// silence unused import when generated UUID alias changes.
var _ = openapi_types.UUID{}
