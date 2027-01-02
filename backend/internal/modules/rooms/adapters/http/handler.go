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
	code := ""
	if req.Body != nil && req.Body.InviteCode != nil {
		code = strings.TrimSpace(*req.Body.InviteCode)
	}
	res, err := h.svc.JoinRoom(ctx, uid, req.Id, code)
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

// CloseRoom implements the rooms API operation.
func (h *Handler) CloseRoom(ctx context.Context, req apigen.CloseRoomRequestObject) (apigen.CloseRoomResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	room, err := h.svc.CloseRoom(ctx, uid, req.Id)
	if err != nil {
		return nil, app.MapError(err)
	}
	return apigen.CloseRoom200JSONResponse(toRoom(room)), nil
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

// MuteRoomMember implements the rooms API operation.
func (h *Handler) MuteRoomMember(ctx context.Context, req apigen.MuteRoomMemberRequestObject) (apigen.MuteRoomMemberResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if req.Body == nil {
		return nil, apperr.Wrap(apperr.KindValidation, "validation_failed", "request body is required", nil)
	}
	if err := h.svc.SetMemberMuted(ctx, uid, req.Id, req.UserId, req.Body.Muted); err != nil {
		return nil, app.MapError(err)
	}
	return apigen.MuteRoomMember204Response{}, nil
}

// RemoveRoomMember implements the rooms API operation.
func (h *Handler) RemoveRoomMember(ctx context.Context, req apigen.RemoveRoomMemberRequestObject) (apigen.RemoveRoomMemberResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if err := h.svc.RemoveMember(ctx, uid, req.Id, req.UserId); err != nil {
		return nil, app.MapError(err)
	}
	return apigen.RemoveRoomMember204Response{}, nil
}

// CreateReport accepts a moderation report. It is a stub until M13 stores
// reports in the admin queue; the response shape matches the final contract.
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
	if !domain.ReportTargetValid(targetType) {
		return nil, apperr.Wrap(apperr.KindValidation, "validation_failed", "unknown report target type", nil)
	}
	reason := strings.TrimSpace(body.Reason)
	if reason == "" || len([]rune(reason)) > 200 {
		return nil, apperr.Wrap(apperr.KindValidation, "validation_failed", "reason is required and at most 200 characters", nil)
	}
	details := ""
	if body.Details != nil {
		details = strings.TrimSpace(*body.Details)
		if len([]rune(details)) > 2000 {
			return nil, apperr.Wrap(apperr.KindValidation, "validation_failed", "details is at most 2000 characters", nil)
		}
	}
	id := uuid.New()
	now := time.Now().UTC()
	h.log.InfoContext(ctx, "rooms: report stub accepted",
		"reportId", id, "reporterId", uid, "targetType", targetType, "targetId", body.TargetId, "reason", reason)
	return apigen.CreateReport201JSONResponse(apigen.Report{
		Id:         id,
		TargetType: apigen.ReportTargetType(targetType),
		TargetId:   body.TargetId,
		State:      apigen.ReportState("open"),
		CreatedAt:  now,
	}), nil
}

func toSession(s domain.Session) apigen.RoomSession {
	out := apigen.RoomSession{
		Id:          s.ID,
		RoomId:      s.RoomID,
		StartsAt:    s.StartsAt,
		DurationMin: s.DurationMin,
		State:       apigen.RoomSessionState(s.State),
	}
	if s.StartedAt != nil {
		t := *s.StartedAt
		out.StartedAt = &t
	}
	if s.EndedAt != nil {
		t := *s.EndedAt
		out.EndedAt = &t
	}
	return out
}

func toSessionGoal(g domain.SessionGoal) apigen.RoomSessionGoal {
	out := apigen.RoomSessionGoal{
		SessionId: g.SessionID,
		UserId:    g.UserID,
		Goal:      g.Goal,
	}
	if g.Achieved != nil {
		v := *g.Achieved
		out.Achieved = &v
	}
	return out
}

// ScheduleRoomSession implements the rooms API operation.
func (h *Handler) ScheduleRoomSession(ctx context.Context, req apigen.ScheduleRoomSessionRequestObject) (apigen.ScheduleRoomSessionResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	sess, err := h.svc.ScheduleSession(ctx, uid, req.Id, req.Body.StartsAt, req.Body.DurationMin)
	if err != nil {
		return nil, app.MapError(err)
	}
	return apigen.ScheduleRoomSession201JSONResponse(toSession(sess)), nil
}

// StartRoomSession implements the rooms API operation.
func (h *Handler) StartRoomSession(ctx context.Context, req apigen.StartRoomSessionRequestObject) (apigen.StartRoomSessionResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	sess, err := h.svc.StartSession(ctx, uid, req.Id)
	if err != nil {
		return nil, app.MapError(err)
	}
	return apigen.StartRoomSession200JSONResponse(toSession(sess)), nil
}

// EndRoomSession implements the rooms API operation.
func (h *Handler) EndRoomSession(ctx context.Context, req apigen.EndRoomSessionRequestObject) (apigen.EndRoomSessionResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	sess, err := h.svc.EndSession(ctx, uid, req.Id)
	if err != nil {
		return nil, app.MapError(err)
	}
	return apigen.EndRoomSession200JSONResponse(toSession(sess)), nil
}

// PutRoomSessionGoal implements the rooms API operation.
func (h *Handler) PutRoomSessionGoal(ctx context.Context, req apigen.PutRoomSessionGoalRequestObject) (apigen.PutRoomSessionGoalResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	goal, err := h.svc.PutSessionGoal(ctx, uid, req.Id, req.Body.Goal)
	if err != nil {
		return nil, app.MapError(err)
	}
	return apigen.PutRoomSessionGoal200JSONResponse(toSessionGoal(goal)), nil
}

// RoomSessionCheckin implements the rooms API operation.
func (h *Handler) RoomSessionCheckin(ctx context.Context, req apigen.RoomSessionCheckinRequestObject) (apigen.RoomSessionCheckinResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	goal, err := h.svc.SessionCheckin(ctx, uid, req.Id, req.Body.Achieved)
	if err != nil {
		return nil, app.MapError(err)
	}
	return apigen.RoomSessionCheckin200JSONResponse(toSessionGoal(goal)), nil
}

// ListMyRooms implements GET /v1/me/rooms.
func (h *Handler) ListMyRooms(ctx context.Context, _ apigen.ListMyRoomsRequestObject) (apigen.ListMyRoomsResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	rooms, err := h.svc.ListMyRooms(ctx, uid)
	if err != nil {
		return nil, app.MapError(err)
	}
	out := apigen.RoomListResponse{Items: make([]apigen.Room, 0, len(rooms))}
	for _, r := range rooms {
		out.Items = append(out.Items, toRoom(r))
	}
	return apigen.ListMyRooms200JSONResponse(out), nil
}

// ListRoomMembers implements GET /v1/rooms/{id}/members.
func (h *Handler) ListRoomMembers(ctx context.Context, req apigen.ListRoomMembersRequestObject) (apigen.ListRoomMembersResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	members, err := h.svc.ListMembers(ctx, uid, req.Id, isAdmin(ctx))
	if err != nil {
		return nil, app.MapError(err)
	}
	out := apigen.RoomMemberList{Items: make([]apigen.RoomMember, 0, len(members))}
	for _, m := range members {
		item := apigen.RoomMember{
			UserId: m.UserID, DisplayName: m.DisplayName, Role: string(m.Role), JoinedAt: m.JoinedAt,
		}
		if m.ShowMuted {
			muted := m.Muted
			item.Muted = &muted
		}
		out.Items = append(out.Items, item)
	}
	return apigen.ListRoomMembers200JSONResponse(out), nil
}

// GetCurrentRoomSession implements GET /v1/rooms/{id}/session.
func (h *Handler) GetCurrentRoomSession(ctx context.Context, req apigen.GetCurrentRoomSessionRequestObject) (apigen.GetCurrentRoomSessionResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	current, err := h.svc.CurrentSession(ctx, uid, req.Id)
	if err != nil {
		return nil, app.MapError(err)
	}
	out := apigen.CurrentRoomSession{
		ServerNow: current.Now,
		Goals:     make([]apigen.RoomSessionGoal, 0, len(current.Goals)),
	}
	if current.Session != nil {
		session := toSession(*current.Session)
		out.Session = &session
	}
	for _, g := range current.Goals {
		out.Goals = append(out.Goals, toSessionGoal(g))
	}
	return apigen.GetCurrentRoomSession200JSONResponse(out), nil
}
