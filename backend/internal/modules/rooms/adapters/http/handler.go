// Package http is the rooms module HTTP adapter.
package http

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/rooms/app"
	"github.com/3laa-812/nex/backend/internal/modules/rooms/domain"
	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/auth"
	"github.com/3laa-812/nex/backend/internal/platform/httpx"
)

// Handler implements the rooms HTTP operations.
type Handler struct {
	log *slog.Logger
	svc *app.Service
}

// New returns a handler over the rooms service.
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

func isAdmin(ctx context.Context) bool {
	p, ok := auth.PrincipalFrom(ctx)
	if !ok {
		return false
	}
	return p.Has("admin")
}

type roomCursor struct {
	CreatedAt time.Time `json:"createdAt"`
	ID        uuid.UUID `json:"id"`
}

func toRoom(r domain.Room) apigen.Room {
	out := apigen.Room{
		Id:          r.ID,
		OwnerId:     r.OwnerID,
		Kind:        apigen.RoomKind(r.Kind),
		Title:       r.Title,
		Visibility:  apigen.RoomVisibility(r.Visibility),
		InviteCode:  r.InviteCode,
		Capacity:    r.Capacity,
		MemberCount: r.MemberCount,
		Status:      apigen.RoomStatus(r.Status),
		Version:     r.Version,
		CreatedAt:   r.CreatedAt,
	}
	if len(r.Subject) > 0 && string(r.Subject) != "{}" && string(r.Subject) != "null" {
		var subject apigen.RoomSubject
		if json.Unmarshal(r.Subject, &subject) == nil {
			out.Subject = &subject
		}
	}
	if len(r.Schedule) > 0 && string(r.Schedule) != "[]" && string(r.Schedule) != "null" {
		var schedule []map[string]any
		if json.Unmarshal(r.Schedule, &schedule) == nil {
			out.Schedule = &schedule
		}
	}
	return out
}

// ListRooms implements the rooms API operation.
func (h *Handler) ListRooms(ctx context.Context, req apigen.ListRoomsRequestObject) (apigen.ListRoomsResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	kind := ""
	if req.Params.Kind != nil {
		kind = string(*req.Params.Kind)
	}
	if kind != "" && !domain.RoomKind(kind).Valid() {
		return nil, apperr.BadRequest("unknown room kind")
	}
	subject := ""
	if req.Params.Subject != nil {
		subject = strings.TrimSpace(*req.Params.Subject)
	}
	limit := 20
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	var cursorTime time.Time
	var cursorID uuid.UUID
	cursorSet := false
	if req.Params.Cursor != nil && *req.Params.Cursor != "" {
		var c roomCursor
		if err := httpx.DecodeCursor(*req.Params.Cursor, &c); err != nil {
			return nil, apperr.BadRequest("bad cursor")
		}
		cursorTime = c.CreatedAt
		cursorID = c.ID
		cursorSet = true
	}
	items, nextID, nextTime, err := h.svc.ListRooms(ctx, kind, subject, cursorTime, cursorID, cursorSet, limit)
	if err != nil {
		return nil, app.MapError(err)
	}
	out := make([]apigen.Room, 0, len(items))
	for _, r := range items {
		out = append(out, toRoom(r))
	}
	resp := apigen.RoomListResponse{Items: out}
	if nextID != nil && nextTime != nil {
		c, err := httpx.EncodeCursor(roomCursor{CreatedAt: *nextTime, ID: *nextID})
		if err == nil {
			resp.NextCursor = &c
		}
	}
	return apigen.ListRooms200JSONResponse(resp), nil
}

// CreateRoom implements the rooms API operation.
func (h *Handler) CreateRoom(ctx context.Context, req apigen.CreateRoomRequestObject) (apigen.CreateRoomResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	var subject json.RawMessage
	if req.Body.Subject != nil {
		raw, err := json.Marshal(req.Body.Subject)
		if err != nil {
			return nil, apperr.BadRequest("bad subject")
		}
		subject = raw
	}
	visibility := domain.VisibilityPublic
	if req.Body.Visibility != nil {
		visibility = domain.Visibility(*req.Body.Visibility)
	}
	in := domain.CreateInput{
		Kind:       domain.RoomKind(req.Body.Kind),
		Title:      req.Body.Title,
		Capacity:   req.Body.Capacity,
		Visibility: visibility,
		Subject:    subject,
	}
	room, err := h.svc.CreateRoom(ctx, uid, in)
	if err != nil {
		return nil, app.MapError(err)
	}
	return apigen.CreateRoom201JSONResponse(toRoom(room)), nil
}

// GetRoom implements the rooms API operation.
func (h *Handler) GetRoom(ctx context.Context, req apigen.GetRoomRequestObject) (apigen.GetRoomResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	room, err := h.svc.GetRoom(ctx, uid, req.Id, isAdmin(ctx))
	if err != nil {
		return nil, app.MapError(err)
	}
	return apigen.GetRoom200JSONResponse(toRoom(room)), nil
}

// JoinRoom implements the rooms API operation.
func (h *Handler) JoinRoom(ctx context.Context, req apigen.JoinRoomRequestObject) (apigen.JoinRoomResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	res, err := h.svc.JoinRoom(ctx, uid, req.Id)
	if err != nil {
		return nil, app.MapError(err)
	}
	resp := apigen.JoinRoomResponse{WsTicket: res.WSTicket, LastSeq: res.LastSeq}
	if !res.ExpiresAt.IsZero() {
		t := res.ExpiresAt
		resp.ExpiresAt = &t
	}
	return apigen.JoinRoom200JSONResponse(resp), nil
}

func toMessage(m domain.Message) apigen.RoomMessage {
	return apigen.RoomMessage{
		Id:        m.ID,
		RoomId:    m.RoomID,
		Seq:       m.Seq,
		AuthorId:  m.AuthorID,
		Kind:      apigen.RoomMessageKind(m.Kind),
		Body:      m.Body,
		ClientId:  m.ClientID,
		CreatedAt: m.CreatedAt,
	}
}

// ListRoomMessages implements the rooms API operation.
func (h *Handler) ListRoomMessages(ctx context.Context, req apigen.ListRoomMessagesRequestObject) (apigen.ListRoomMessagesResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	var afterSeq int64
	if req.Params.AfterSeq != nil {
		afterSeq = *req.Params.AfterSeq
	}
	limit := 50
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	items, err := h.svc.ListMessages(ctx, uid, req.Id, afterSeq, limit)
	if err != nil {
		return nil, app.MapError(err)
	}
	out := make([]apigen.RoomMessage, 0, len(items))
	for _, m := range items {
		out = append(out, toMessage(m))
	}
	return apigen.ListRoomMessages200JSONResponse(apigen.RoomMessageListResponse{Items: out}), nil
}

// LeaveRoom implements the rooms API operation.
func (h *Handler) LeaveRoom(ctx context.Context, req apigen.LeaveRoomRequestObject) (apigen.LeaveRoomResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if err := h.svc.LeaveRoom(ctx, uid, req.Id); err != nil {
		return nil, app.MapError(err)
	}
	return apigen.LeaveRoom204Response{}, nil
}
